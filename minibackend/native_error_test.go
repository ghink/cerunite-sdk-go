package minibackend

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestBusinessRequestWaitsForSession 验证并发请求是否等待可用的会话权限
func TestBusinessRequestWaitsForSession(t *testing.T) {
	_, backend, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	session := backend.sessions[businessTokenHash(token)]
	session.mu.lock()

	r := httptest.NewRequest(http.MethodPost, "http://localhost:4005/status", strings.NewReader("{}"))
	r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Cerunite-Mini", "1")
	w := httptest.NewRecorder()
	done := make(chan int, 1)
	go func() {
		backend.ServeHTTP(w, r)
		done <- w.Code
	}()
	select {
	case code := <-done:
		session.mu.unlock()
		t.Fatalf("request stopped waiting with status %d", code)
	case <-time.After(40 * time.Millisecond):
		session.mu.unlock()
	}

	if code := <-done; code != http.StatusOK {
		t.Fatalf("request did not continue when session lock became available: %d", code)
	}
}

// rejectNative 使用经过清理的协议失败测试数据来替代签发方操作
func rejectNative(fixture *miniFixture, status int, key string) {
	fixture.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": status, "error_key": key, "msg": "DO_NOT_ECHO"})
	})
}

// TestBusinessNativeFailuresRemainActionable 在每个原生业务操作中，都暴露了安全的失败类别
func TestBusinessNativeFailuresRemainActionable(t *testing.T) {
	for _, path := range []string{"/login", "/status", "/interaction", "/cancel"} {
		t.Run(path, func(t *testing.T) {
			fixture, backend, request := businessFixture(t)
			token := request("/session", "", "{}", 200)["session_token"].(string)

			if path != "/login" {
				request("/login", token, `{"code":"fresh-platform-code"}`, 200)
			}

			// 在原生依赖不可用时，保留该事务
			original := fixture.native
			rejectNative(fixture, 503, "service_unavailable")
			body := "{}"

			if path == "/login" {
				body = `{"code":"fresh-platform-code"}`
			}

			if path == "/interaction" {
				body = `{"action":"inspect"}`
			}

			result := request(path, token, body, 503)

			if result["error_key"] != "service_unavailable" {
				t.Fatal("business response discarded recovery category")
			}

			session := backend.sessions[businessTokenHash(token)]

			if path != "/login" && (session.flow == nil || session.flow.Closed()) {
				t.Fatal("temporary failure consumed native proof")
			}

			fixture.native = original

			if err := backend.Close(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestBusinessRejectedFlowCanRestart 在原生有效期确认后保留活跃准入
func TestBusinessRejectedFlowCanRestart(t *testing.T) {
	for _, path := range []string{"/status", "/interaction", "/cancel"} {
		t.Run(path, func(t *testing.T) {
			fixture, backend, request := businessFixture(t)
			token := request("/session", "", "{}", 200)["session_token"].(string)
			request("/login", token, `{"code":"fresh-platform-code"}`, 200)
			previous := backend.sessions[businessTokenHash(token)].flow
			original := fixture.native
			rejectNative(fixture, 400, "native_login_expired")
			body := "{}"

			if path == "/interaction" {
				body = `{"action":"inspect"}`
			}

			result := request(path, token, body, 400)

			if result["error_key"] != "native_login_expired" || !previous.Closed() {
				t.Fatal("confirmed expiry retained proof")
			}

			fixture.native = original
			request("/login", token, `{"code":"fresh-platform-code"}`, 200)

			if backend.sessions[businessTokenHash(token)].flow == previous {
				t.Fatal("restart reused ended proof")
			}

			if err := backend.Close(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestExpiredNativeAuthorityCompletesCleanup 将已确认的签发方到期视为完全取消
func TestExpiredNativeAuthorityCompletesCleanup(t *testing.T) {
	for _, operation := range []string{"logout", "cleanup"} {
		t.Run(operation, func(t *testing.T) {
			fixture, backend, request := businessFixture(t)
			token := request("/session", "", "{}", 200)["session_token"].(string)
			request("/login", token, `{"code":"fresh-platform-code"}`, 200)
			rejectNative(fixture, 400, "native_login_expired")

			if operation == "logout" {
				request("/logout", token, "{}", 200)
			} else {
				backend.now = func() time.Time { return time.Now().Add(11 * time.Minute) }

				if err := backend.Cleanup(context.Background()); err != nil {
					t.Fatal("confirmed expiry required cleanup retry", err)
				}
			}

			if len(backend.sessions) != 0 {
				t.Fatal("ended native authority retained session capacity")
			}
		})
	}
}

// TestLocallyExpiredFlowCanRestart 在原生凭证过期后，保持一个未过期的业务会话
func TestLocallyExpiredFlowCanRestart(t *testing.T) {
	_, backend, request := businessFixture(t)
	backend.config.AnonymousTTL = 20 * time.Minute
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	session := backend.sessions[businessTokenHash(token)]
	previous := session.flow
	afterExpiry := previous.Info().ExpiresAt
	backend.now = func() time.Time { return afterExpiry }

	result := request("/status", token, "{}", 200)
	if result["status"] != "anonymous" || !previous.Closed() || session.flow != nil {
		t.Fatal("expired native flow retained proof or blocked the business session")
	}
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	if session.flow == nil || session.flow == previous {
		t.Fatal("replacement did not create new native proof")
	}
}

// TestAdmissionPreservesBusyAndPendingCleanup 防止过期凭证导致正在进行的操作中断或签发方凭证失效
func TestAdmissionPreservesBusyAndPendingCleanup(t *testing.T) {
	fixture, backend, request := businessFixture(t)
	backend.config.MaxSessions = 1
	backend.config.AnonymousTTL = time.Minute
	token := request("/session", "", "{}", 200)["session_token"].(string)
	session := backend.sessions[businessTokenHash(token)]
	session.mu.lock()
	backend.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	request("/session", "", "{}", 503)
	session.mu.unlock()
	token = request("/session", "", "{}", 200)["session_token"].(string)
	backend.now = time.Now
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	backend.now = func() time.Time { return time.Now().Add(4 * time.Minute) }
	fixture.cancelFail = true
	request("/session", "", "{}", 503)

	if err := backend.Cleanup(context.Background()); err == nil || len(backend.sessions) != 1 {
		t.Fatal("uncertain cancellation discarded pending proof")
	}

	fixture.cancelFail = false

	if err := backend.Cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}

	request("/session", "", "{}", 200)
}
