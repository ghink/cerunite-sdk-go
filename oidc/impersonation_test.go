package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

type impersonationFixture struct {
	t              *testing.T
	server         *httptest.Server
	client         *Client
	mu             sync.Mutex
	challenge      string
	responseChange func(map[string]any)
	profileChange  func(map[string]any)
	revokeFail     bool
	tokenFail      bool
	tokenCalls     atomic.Int32
	profileCalls   atomic.Int32
	revokeCalls    atomic.Int32
}

// newImpersonationFixture 创建一个独立的模拟签发方和操作者账号
func newImpersonationFixture(t *testing.T, confidential bool) *impersonationFixture {
	t.Helper()
	f := &impersonationFixture{t: t}

	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if len(r.Cookies()) != 0 || r.URL.RawQuery != "" {
			t.Error("credential request used cookies or query parameters")
		}

		w.Header().Set("Content-Type", "application/json")
		// 编码支持数据响应
		write := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}

		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			base := f.server.URL
			write(Discovery{Issuer: base, AuthorizationEndpoint: fmt.Sprintf("%s/authorize", base), TokenEndpoint: fmt.Sprintf("%s/oauth/token", base),
				UserInfoEndpoint: fmt.Sprintf("%s/userinfo", base), JWKSURI: fmt.Sprintf("%s/keys", base), RevocationEndpoint: fmt.Sprintf("%s/revoke", base)})

		case "/oauth/token":
			f.tokenCalls.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			id, secret, basic := r.BasicAuth()
			id, _ = url.QueryUnescape(id)
			secret, _ = url.QueryUnescape(secret)
			if confidential {
				if !basic || id != "support+client" || secret != "conf:secret+&" || r.Form.Has("client_id") {
					t.Error("confidential authentication mismatch")
				}
			} else if basic || r.Form.Get("client_id") != "support+client" {
				t.Error("public authentication mismatch")
			}

			// 检查令牌交换参数和原始的 PKCE 绑定
			for key, expected := range map[string]string{"grant_type": "urn:ietf:params:oauth:grant-type:token-exchange",
				"subject_token_type": "urn:cerunite:token-type:impersonation_token", "requested_token_type": "urn:ietf:params:oauth:token-type:access_token"} {
				if r.PostForm.Get(key) != expected {
					t.Error("wrong exchange protocol")
				}
			}
			if !opaque32(r.Form.Get("subject_token")) {
				t.Error("invalid ticket")
			}
			hash := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge {
				t.Error("lost original PKCE proof")
			}

			if f.tokenFail {
				w.WriteHeader(400)
				write(map[string]string{"error": "invalid_grant", "error_description": "do not expose secret-ticket"})
				return
			}
			response := map[string]any{"access_token": "impersonation-access-secret", "token_type": "Bearer",
				"issued_token_type": "urn:ietf:params:oauth:token-type:access_token", "expires_in": 300, "scope": "profile openid"}
			if f.responseChange != nil {
				f.responseChange(response)
			}
			write(response)

		case "/userinfo":
			f.profileCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer impersonation-access-secret" {
				t.Error("wrong access token")
			}
			response := map[string]any{"sub": "target-uid", "act": map[string]any{"sub": "actor-uid"}, "name": "Example"}
			if f.profileChange != nil {
				f.profileChange(response)
			}
			write(response)

		case "/revoke":
			f.revokeCalls.Add(1)
			_ = r.ParseForm()
			if r.Form.Get("token") != "impersonation-access-secret" {
				t.Error("did not revoke exact access token")
			}
			if f.revokeFail {
				w.WriteHeader(503)
				write(map[string]string{"error": "server_error"})
				return
			}
			w.WriteHeader(200)

		default:
			t.Error("unexpected endpoint")
			w.WriteHeader(404)
		}
	}))

	t.Cleanup(f.server.Close)
	jar, _ := cookiejar.New(nil)
	base, _ := url.Parse(f.server.URL)
	jar.SetCookies(base, []*http.Cookie{{Name: "unused-cookie", Value: "must-not-send"}})
	config := Config{Issuer: f.server.URL, ClientID: "support+client", AllowLocalHTTP: true, HTTPClient: &http.Client{Jar: jar}}
	if confidential {
		config.ClientSecret = "conf:secret+&"
	}
	var err error
	f.client, err = New(config)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// begin 启动测试数据应用的登录流程
func (f *impersonationFixture) begin() (*ImpersonationRequest, string) {
	f.t.Helper()
	binding, _ := NewBrowserBinding()
	request, err := f.client.BeginImpersonation(context.Background(), ImpersonationOptions{Subject: "target-uid", Actor: "actor-uid",
		Scopes: []string{"openid", "profile"}, BrowserBinding: binding})
	if err != nil {
		f.t.Fatal(err)
	}
	f.mu.Lock()
	f.challenge = request.CodeChallenge
	f.mu.Unlock()
	return request, binding
}

// complete 完成测试数据的模拟操作
func (f *impersonationFixture) complete(request *ImpersonationRequest, binding string) (*ImpersonationSession, error) {
	ticket, _ := randomValue()
	return f.client.CompleteImpersonation(context.Background(), request.State, ticket, binding)
}

// TestImpersonationSDK 验证对身份的支持、凭据的隐私保护以及撤销机制
func TestImpersonationSDK(t *testing.T) {
	for _, confidential := range []bool{false, true} {
		t.Run(map[bool]string{false: "public", true: "confidential"}[confidential], func(t *testing.T) {
			f := newImpersonationFixture(t, confidential)
			request, binding := f.begin()
			request.Scopes[0] = "phone"

			started := time.Now()
			session, err := f.complete(request, binding)
			if err != nil {
				t.Fatal(err)
			}
			if f.tokenCalls.Load() != 1 || f.profileCalls.Load() != 1 {
				t.Fatal("must validate identity before returning session")
			}

			// 公开经过验证的身份元数据，但不共享作用域或凭据
			info := session.Info()
			if info.Actor != "actor-uid" || info.Subject != "target-uid" || info.ExpiresAt.After(time.Now().Add(300*time.Second)) || info.ExpiresAt.Before(started) {
				t.Fatal("invalid support metadata")
			}
			info.Scopes[0] = "phone"
			if session.Info().Scopes[0] != "openid" {
				t.Fatal("metadata mutation changed session")
			}
			encoded, _ := json.Marshal(session)
			if strings.Contains(string(encoded), "secret") {
				t.Fatal("session serialises credentials")
			}

			if _, err = f.complete(request, binding); err == nil || f.tokenCalls.Load() != 1 {
				t.Fatal("completed state replayed")
			}
			if _, err = session.UserInfo(context.Background()); err != nil {
				t.Fatal(err)
			}
			if f.profileCalls.Load() != 2 {
				t.Fatal("cached identity substituted for current validation")
			}

			// 撤销该凭据一次，并阻止进一步的访问操作
			if err = session.Close(context.Background()); err != nil {
				t.Fatal(err)
			}
			if err = session.Close(context.Background()); err != nil || f.revokeCalls.Load() != 1 {
				t.Fatal("close was not idempotent")
			}
			if _, err = session.UserInfo(context.Background()); err == nil {
				t.Fatal("closed session still usable")
			}
		})
	}
}

// TestImpersonationResponseBoundaries 验证冒充的响应边界
func TestImpersonationResponseBoundaries(t *testing.T) {
	for _, name := range []string{"missing actor", "wrong actor", "wrong subject", "nested actor", "extra actor claim", "refresh token",
		"null refresh token", "ID token", "wrong issued type", "long expiry", "fractional expiry", "missing scope", "extra scope", "duplicate scope",
		"header injection"} {
		t.Run(name, func(t *testing.T) {
			f := newImpersonationFixture(t, false)
			request, binding := f.begin()
			f.mu.Lock()

			// 损坏的 UserInfo 身份声明或令牌响应字段
			f.profileChange = func(p map[string]any) {
				switch name {
				case "missing actor":
					delete(p, "act")
				case "wrong actor":
					p["act"] = map[string]any{"sub": "another-admin"}
				case "wrong subject":
					p["sub"] = "another-user"
				case "nested actor":
					p["act"] = map[string]any{"sub": "actor-uid", "act": map[string]any{"sub": "another"}}
				case "extra actor claim":
					p["act"] = map[string]any{"sub": "actor-uid", "iss": "other"}
				}
			}

			f.responseChange = func(p map[string]any) {
				switch name {
				case "refresh token":
					p["refresh_token"] = "unexpected"
				case "null refresh token":
					p["refresh_token"] = nil
				case "ID token":
					p["id_token"] = "unexpected"
				case "wrong issued type":
					p["issued_token_type"] = "id_token"

				case "long expiry":
					p["expires_in"] = 301
				case "fractional expiry":
					p["expires_in"] = 1.5
				case "missing scope":
					delete(p, "scope")
				case "extra scope":
					p["scope"] = "openid profile email"
				case "duplicate scope":
					p["scope"] = "openid openid"
				case "header injection":
					p["access_token"] = "unsafe\r\nheader"
				}
			}

			f.mu.Unlock()
			if _, err := f.complete(request, binding); err == nil {
				t.Fatal("invalid support response accepted")
			}
			if _, err := f.complete(request, binding); err == nil || f.tokenCalls.Load() != 1 {
				t.Fatal("failed exchange transaction reused")
			}
		})
	}
}

// TestImpersonationLifecycle 验证冒充生命周期
func TestImpersonationLifecycle(t *testing.T) {
	// 尝试两次完成相同的支持交流
	t.Run("concurrent consumption", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		var wg sync.WaitGroup
		var successes atomic.Int32
		for range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if s, e := f.complete(r, b); e == nil {
					successes.Add(1)
					s.Forget()
				}
			}()
		}

		wg.Wait()
		if successes.Load() != 1 || f.tokenCalls.Load() != 1 {
			t.Fatal("transaction not single use")
		}
	})

	t.Run("binding and purpose", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		if _, e := f.complete(r, fmt.Sprintf("%sx", b)); e == nil || f.tokenCalls.Load() != 0 {
			t.Fatal("different browser accepted")
		}
		if _, e := f.complete(r, b); e == nil {
			t.Fatal("bad binding did not consume transaction")
		}
		r, b = f.begin()
		if _, e := f.client.CompleteLogin(context.Background(), fmt.Sprintf("https://app.example.test/callback?state=%s&code=x", r.State), b); e == nil {
			t.Fatal("support flow used as login")
		}
		if s, e := f.complete(r, b); e != nil {
			t.Fatal(e)
		} else {
			s.Forget()
		}
	})

	// 保留凭据以重试远程撤销操作
	t.Run("revocation failure retry", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		s, e := f.complete(r, b)
		if e != nil {
			t.Fatal(e)
		}
		f.mu.Lock()
		f.revokeFail = true
		f.mu.Unlock()
		if e = s.Close(context.Background()); e == nil {
			t.Fatal("remote failure reported success")
		}
		if _, e = s.UserInfo(context.Background()); e == nil {
			t.Fatal("ending session reused")
		}

		f.mu.Lock()
		f.revokeFail = false
		f.mu.Unlock()
		if e = s.Close(context.Background()); e != nil || f.revokeCalls.Load() != 2 {
			t.Fatal("close retry lost credentials", e)
		}
	})

	t.Run("subsequent identity changes fail closed", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		s, e := f.complete(r, b)
		if e != nil {
			t.Fatal(e)
		}
		f.mu.Lock()
		f.profileChange = func(p map[string]any) { delete(p, "act") }
		f.mu.Unlock()
		if _, e = s.UserInfo(context.Background()); e == nil {
			t.Fatal("actor removed")
		}

		f.mu.Lock()
		f.profileChange = nil
		f.mu.Unlock()
		if _, e = s.UserInfo(context.Background()); e == nil {
			t.Fatal("failed session resumed")
		}
		_ = s.Close(context.Background())
	})

	t.Run("forget is local", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		s, e := f.complete(r, b)
		if e != nil {
			t.Fatal(e)
		}
		s.Forget()
		if e = s.Close(context.Background()); e == nil {
			t.Fatal("forgotten access reported remotely revoked")
		}
		if f.revokeCalls.Load() != 0 {
			t.Fatal("forget claimed remote revoke")
		}
	})

	t.Run("OAuth error redaction", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		f.mu.Lock()
		f.tokenFail = true
		f.mu.Unlock()
		if _, e := f.complete(r, b); e == nil || strings.Contains(e.Error(), "secret-ticket") {
			t.Fatal("unsafe OAuth error")
		}
	})
}

// TestImpersonationInitialCleanupRetry 仅在验证失败后保留撤销能力
func TestImpersonationInitialCleanupRetry(t *testing.T) {
	f := newImpersonationFixture(t, false)
	request, binding := f.begin()
	f.mu.Lock()
	f.profileChange = func(profile map[string]any) { delete(profile, "act") }
	f.revokeFail = true
	f.mu.Unlock()

	session, err := f.complete(request, binding)
	var recovery *ImpersonationCleanupError
	var rejected *OAuthError
	if session != nil || !errors.As(err, &recovery) || !errors.Is(err, sdkerrors.ErrInvalidImpersonationResponse) ||
		!errors.As(err, &rejected) || rejected.Status != 503 || f.revokeCalls.Load() != 1 ||
		strings.Contains(fmt.Sprintf("%#v", recovery), "impersonation-access-secret") {
		t.Fatal("failed verification and revocation did not retain safe cleanup", err)
	}

	f.mu.Lock()
	f.revokeFail = false
	f.mu.Unlock()
	if err := recovery.Revoke(context.Background()); err != nil || f.revokeCalls.Load() != 2 || f.tokenCalls.Load() != 1 {
		t.Fatal("cleanup did not retry revocation of the original credential", err)
	}
	if err := recovery.Revoke(context.Background()); err != nil || f.revokeCalls.Load() != 2 {
		t.Fatal("completed cleanup did not retain its outcome", err)
	}
}

// TestImpersonationStoreBinding 验证身份存储绑定
func TestImpersonationStoreBinding(t *testing.T) {
	for _, kind := range []string{"issuer", "client", "purpose", "expiry", "future expiry", "verifier", "scope", "actor"} {
		t.Run(kind, func(t *testing.T) {
			f := newImpersonationFixture(t, false)
			r, b := f.begin()
			store := f.client.store.(*MemoryTransactionStore)
			store.mu.Lock()
			key := f.client.transactionKey("impersonation", r.State)
			tx := store.entries[key]

			switch kind {
			case "issuer":
				tx.Issuer = "https://other.example.test"
			case "client":
				tx.ClientID = "other"
			case "purpose":
				tx.Purpose = "login"
			case "expiry":
				tx.ExpiresAt = time.Now().Add(-time.Second)
			case "future expiry":
				tx.ExpiresAt = time.Now().Add(time.Hour)
			case "verifier":
				tx.Verifier = "bad"
			case "scope":
				tx.Scopes = []string{"openid", "offline_access"}
			case "actor":
				tx.Actor = tx.Subject
			}

			store.entries[key] = tx
			store.mu.Unlock()
			if _, e := f.complete(r, b); e == nil || f.tokenCalls.Load() != 0 {
				t.Fatal("tampered transaction sent credentials")
			}
		})
	}
}

// TestImpersonationRedirectIsolation 验证冒充行为、重定向隔离
func TestImpersonationRedirectIsolation(t *testing.T) {
	var leaked atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Add(1)
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(200)
	}))
	defer target.Close()

	f := newImpersonationFixture(t, false)
	r, b := f.begin()
	transport := f.client.http.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}

	f.client.http.Transport = impersonationRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/oauth/token" {
			return &http.Response{StatusCode: 307, Header: http.Header{"Location": []string{target.URL}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
		}
		return transport.RoundTrip(req)
	})
	if _, e := f.complete(r, b); e == nil || leaked.Load() != 0 {
		t.Fatal("exchange followed redirect")
	}
}

// TestImpersonationInflightChecks 验证冒充行为是否正在进行中
func TestImpersonationInflightChecks(t *testing.T) {

	// 在个人资料请求期间终止支持会话
	t.Run("deadline during request", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		s, e := f.complete(r, b)
		if e != nil {
			t.Fatal(e)
		}

		f.mu.Lock()
		f.profileChange = func(_ map[string]any) { time.Sleep(30 * time.Millisecond) }
		f.mu.Unlock()
		s.mu.Lock()
		s.info.ExpiresAt = time.Now().Add(10 * time.Millisecond)
		s.mu.Unlock()
		if _, e = s.UserInfo(context.Background()); e == nil {
			t.Fatal("expired in-flight profile escaped")
		}
	})

	// 在保留个人资料响应的情况下开始撤销操作
	t.Run("close during request", func(t *testing.T) {
		f := newImpersonationFixture(t, false)
		r, b := f.begin()
		s, e := f.complete(r, b)
		if e != nil {
			t.Fatal(e)
		}

		entered, release := make(chan struct{}), make(chan struct{})
		f.mu.Lock()
		f.profileChange = func(_ map[string]any) { close(entered); <-release }
		f.mu.Unlock()
		profileDone := make(chan error, 1)
		go func() { _, err := s.UserInfo(context.Background()); profileDone <- err }()
		<-entered

		closeDone := make(chan error, 1)
		go func() { closeDone <- s.Close(context.Background()) }()
		deadline := time.Now().Add(time.Second)
		for !s.ending.Load() && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		closing := s.ending.Load()
		close(release)
		if !closing {
			t.Fatal("close did not prevent in-flight profile use")
		}

		if e := <-profileDone; e == nil {
			t.Fatal("profile escaped after close started")
		}
		if e := <-closeDone; e != nil {
			t.Fatal(e)
		}
	})
}

// TestForgetPendingImpersonation 验证未处理的伪装状态
func TestForgetPendingImpersonation(t *testing.T) {
	f := newImpersonationFixture(t, false)
	r, b := f.begin()
	if e := f.client.ForgetImpersonation(context.Background(), r.State); e != nil {
		t.Fatal(e)
	}
	if e := f.client.ForgetImpersonation(context.Background(), r.State); e != nil {
		t.Fatal(e)
	}
	if _, e := f.complete(r, b); e == nil || f.tokenCalls.Load() != 0 {
		t.Fatal("forgotten pending flow reused")
	}
}

type impersonationRoundTrip func(*http.Request) (*http.Response, error)

// RoundTrip 提供配置的隔离 HTTP 传输响应
func (f impersonationRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
