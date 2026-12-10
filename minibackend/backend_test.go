package minibackend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// businessFixture 创建独立的业务会话后端和客户端
func businessFixture(t *testing.T) (*miniFixture, *Backend, func(string, string, string, int) map[string]any) {
	t.Helper()
	f := newMiniFixture(t)
	b, err := New(
		Config{Client: f.client, ConnectionID: "connection", RedirectURI: "http://localhost:4000/callback", Origin: "http://localhost:4005", AllowLocalHTTP: true},
	)

	if err != nil {
		t.Fatal(err)
	}

	// 在每次会话操作之后，检查应用程序的响应边界
	request := func(path, token, body string, want int) map[string]any {
		t.Helper()
		r := httptest.NewRequest("POST", fmt.Sprintf("http://localhost:4005%s", path), strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Cerunite-Mini", "1")

		if token != "" {
			r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
		}

		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)

		if w.Code != want {
			t.Fatalf("business endpoint %s returned HTTP %d, want %d", path, w.Code, want)
		}

		if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" || w.Header().Get("Location") != "" {
			t.Fatal("business API cached, redirected or set cookies")
		}

		var out map[string]any

		if json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal("invalid business response")
		}

		for _, secret := range []string{"access-secret", "rotated-refresh-secret", "code_verifier", "request_handle", "DO_NOT_ECHO"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("business response leaked issuer credential")
			}
		}

		return out
	}
	return f, b, request
}

// TestMiniBusinessBackendLifecycle 验证小型业务后端生命周期
func TestMiniBusinessBackendLifecycle(t *testing.T) {
	f, b, request := businessFixture(t)
	raw := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", raw, `{"code":"fresh-platform-code","client_id":"attacker"}`, 400)
	request("/login", raw, `{"code":"fresh-platform-code"}`, 200)
	request("/login", raw, `{"code":"fresh-platform-code"}`, 409)
	request("/status", raw, "{}", 200)
	f.cancelFail = true
	request("/cancel", raw, "{}", 503)
	f.cancelFail = false
	request("/cancel", raw, "{}", 200)
	request("/login", raw, `{"code":"fresh-platform-code"}`, 200)
	f.result = "complete"
	signed := request("/status", raw, "{}", 200)
	rotated := signed["session_token"].(string)

	if rotated == raw || signed["user"].(map[string]any)["uid"] != "user-uid" {
		t.Fatal("business session did not rotate after verified login")
	}

	request("/me", raw, "{}", 401)
	request("/me", rotated, "{}", 200)
	request("/status", rotated, "{}", 200)
	b.mu.Lock()
	s := b.sessions[businessTokenHash(rotated)]
	b.mu.Unlock()
	s.mu.lock()
	s.accessDeadline = time.Now()
	s.mu.unlock()
	request("/me", rotated, "{}", 200)

	if f.tokenCalls.Load() != 2 {
		t.Fatal("backend did not refresh through SDK")
	}

	request("/logout", rotated, "{}", 200)
	request("/me", rotated, "{}", 401)
	request("/status", rotated, "{}", 401)
}

// TestMiniBusinessBackendRequestAndSessionIsolation 验证小型业务后端请求和会话隔离
func TestMiniBusinessBackendRequestAndSessionIsolation(t *testing.T) {
	_, b, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	other := request("/session", "", "{}", 200)["session_token"].(string)
	request("/me", other, "{}", 401)
	request("/status", token, `{"request_handle":"foreign"}`, 400)
	request("/status", token, "{} {}", 400)
	request("/unknown", token, "{}", 404)

	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") },
		func(r *http.Request) { r.Header.Set("Cookie", fmt.Sprintf("business=%s", token)) },
		func(r *http.Request) { r.Host = "evil.test" },
		func(r *http.Request) { r.URL.RawQuery = fmt.Sprintf("token=%s", token) },
		func(r *http.Request) { r.Header.Del("X-Cerunite-Mini") },
		func(r *http.Request) { r.Method = "GET" },
	} {
		r := httptest.NewRequest("POST", "http://localhost:4005/status", strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Cerunite-Mini", "1")
		r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
		change(r)
		w := httptest.NewRecorder()
		b.ServeHTTP(w, r)

		if w.Code != 403 {
			t.Fatal("business API accepted browser/URL credential or untrusted Host")
		}
	}

	request("/status", strings.Repeat("x", 43), "{}", 401)
	b.mu.Lock()
	s := b.sessions[businessTokenHash(token)]
	b.mu.Unlock()
	s.mu.lock()
	request("/status", token, "{}", 409)
	s.mu.unlock()
	// 另一个会话无法检查或取消此会话的流程
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	request("/cancel", other, "{}", 200)

	if s.flow == nil {
		t.Fatal("foreign business session cancelled flow")
	}
}

// businessRoundTrip 为应用测试提供受控的签发方响应
type businessRoundTrip func(*http.Request) (*http.Response, error)

// RoundTrip 提供配置的隔离 HTTP 传输响应
func (f businessRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestMiniBusinessBackendRevocationRetryAndExpiredCleanup 验证小型业务后端撤销、重试和过期清理功能
func TestMiniBusinessBackendRevocationRetryAndExpiredCleanup(t *testing.T) {
	f, b, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	f.result = "complete"
	token = request("/status", token, "{}", 200)["session_token"].(string)
	original := f.transport.next

	if original == nil {
		original = http.DefaultTransport
	}

	f.transport.next = businessRoundTrip(func(r *http.Request) (*http.Response, error) { return nil, errors.New("DO_NOT_ECHO") })
	request("/logout", token, "{}", 502)
	request("/me", token, "{}", 401)

	if b.Cleanup(context.Background()) == nil {
		t.Fatal("failed cleanup was reported successful")
	}
	f.transport.next = businessRoundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"37"}},
			Body: io.NopCloser(strings.NewReader(`{"error":"temporarily_unavailable"}`))}, nil
	})
	err := b.Cleanup(context.Background())
	var limited *sdkerrors.RateLimitError
	if !errors.Is(err, sdkerrors.ErrMiniBackendCleanupRequiresRetry) || !errors.As(err, &limited) || limited.RetryAfter != 37*time.Second {
		t.Fatal("cleanup lost its retry category or issuer delay", err)
	}

	b.mu.Lock()
	count := len(b.sessions)
	b.mu.Unlock()

	if count != 1 {
		t.Fatal("failed revocation lost its retry credential")
	}
	// 在撤销过期的匿名流程之前进行重试撤销操作
	f.transport.next = original
	request("/logout", token, "{}", 200)
	token = request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	b.mu.Lock()
	s := b.sessions[businessTokenHash(token)]
	b.mu.Unlock()
	s.mu.lock()
	s.expires = time.Now().Add(-time.Second)
	s.mu.unlock()
	request("/status", token, "{}", 401)

	if b.Cleanup(context.Background()) != nil {
		t.Fatal("expired anonymous cleanup failed")
	}

	b.mu.Lock()
	count = len(b.sessions)
	b.mu.Unlock()

	if count != 0 {
		t.Fatal("expired business session was retained")
	}
}

// TestMiniBusinessBackendBounds 验证小型业务后端边界
func TestMiniBusinessBackendBounds(t *testing.T) {
	f, b, request := businessFixture(t)
	b.config.MaxSessions = 1
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/session", "", "{}", 503)
	request("/logout", token, "{}", 200)

	for i := 0; i < 18; i++ {
		tkn := request("/session", "", "{}", 200)["session_token"].(string)
		request("/logout", tkn, "{}", 200)
	}

	request("/session", "", "{}", 429)
	f.client = f.newClient("must-stay-server-side")

	if _, err := New(
		Config{Client: f.client, ConnectionID: "connection", RedirectURI: "http://localhost:4000/callback", Origin: "http://localhost:4005", AllowLocalHTTP: true},
	); err == nil {
		t.Fatal("confidential mini binding accepted")
	}
}

// TestMiniBusinessBackendCloseAndRefreshUncertainty 验证小型业务后端关闭和刷新操作的不确定性
func TestMiniBusinessBackendCloseAndRefreshUncertainty(t *testing.T) {
	f, b, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	f.result = "complete"
	token = request("/status", token, "{}", 200)["session_token"].(string)
	b.mu.Lock()
	s := b.sessions[businessTokenHash(token)]
	b.mu.Unlock()
	s.mu.lock()
	s.accessDeadline = time.Now()
	s.mu.unlock()
	// 在不确定交换和关闭失败的情况下，保留清理凭据
	original := f.transport.next

	if original == nil {
		original = http.DefaultTransport
	}

	f.transport.next = businessRoundTrip(func(r *http.Request) (*http.Response, error) { return nil, errors.New("DO_NOT_ECHO") })
	request("/me", token, "{}", 502)
	request("/me", token, "{}", 401)

	if b.Close(context.Background()) == nil {
		t.Fatal("failed shutdown revocation was hidden")
	}

	request("/session", "", "{}", 503)
	f.transport.next = original

	if b.Close(context.Background()) != nil {
		t.Fatal("shutdown revocation retry failed")
	}

	b.mu.Lock()
	left := len(b.sessions)
	b.mu.Unlock()

	if left != 0 {
		t.Fatal("closed backend retained revoked credentials")
	}
}

// TestMiniBusinessBackendSubjectSubstitutionClosesAccess 验证微型业务后端主体替换，关闭访问权限
func TestMiniBusinessBackendSubjectSubstitutionClosesAccess(t *testing.T) {
	f, b, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	f.result = "complete"
	token = request("/status", token, "{}", 200)["session_token"].(string)
	original := f.transport.next

	if original == nil {
		original = http.DefaultTransport
	}

	f.transport.next = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/userinfo" {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"sub":"substituted-user"}`))}, nil
		}

		return original.RoundTrip(r)
	})
	request("/me", token, "{}", 401)
	request("/status", token, "{}", 401)
	f.transport.next = original

	if b.Close(context.Background()) != nil {
		t.Fatal("substituted session could not be revoked")
	}
}
