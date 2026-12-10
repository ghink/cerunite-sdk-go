package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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

type miniFixture struct {
	*issuerFixture
	state                    string
	result                   string
	initialStatus            string
	handle                   string
	lifetime                 int
	cancelFail               bool
	resultCalls, cancelCalls atomic.Int32
}

// newMiniFixture 创建独立的微程序身份签发方
func newMiniFixture(t *testing.T) *miniFixture {
	f := &miniFixture{issuerFixture: newIssuerFixture(t), result: "pending", initialStatus: "pending", handle: strings.Repeat("h", 43), lifetime: 600}
	var err error
	f.client, err = New(Config{Issuer: f.server.URL, ClientID: "server-client", AccountOrigin: "https://accounts.example", AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}

	f.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("native request must be JSON, cookie-free and without client secrets")
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid JSON")
			return
		}
		if body["client_id"] != "server-client" {
			t.Error("wrong client binding")
		}

		// 编码原生测试数据响应
		write := func(value any) {
			if err := json.NewEncoder(w).Encode(value); err != nil {
				t.Error(err)
			}
		}

		switch r.URL.Path {
		case "/native/v1/login":
			if body["platform_code"] != "fresh-platform-code" || body["connection_id"] != "connection" || body["redirect_uri"] != f.redirect {
				t.Error("wrong platform or redirect binding")
			}
			if len(body) != 8 {
				t.Error("unexpected native credentials")
			}

			f.nonce, _ = body["nonce"].(string)
			f.challenge, _ = body["code_challenge"].(string)
			f.state, _ = body["state"].(string)
			if !miniToken(f.nonce) || !miniToken(f.challenge) || !miniToken(f.state) || f.nonce == f.state || f.nonce == f.challenge {
				t.Error("missing independent strong transaction values")
			}
			write(map[string]any{"status": f.initialStatus, "request_handle": f.handle, "expires_in": f.lifetime})

		case "/native/v1/result", "/native/v1/cancel":
			verifier, _ := body["code_verifier"].(string)
			hash := sha256.Sum256([]byte(verifier))
			if len(body) != 3 || body["request_handle"] != strings.Repeat("h", 43) || !miniToken(verifier) ||
				base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge {
				t.Error("native proof mismatch")
			}

			if r.URL.Path == "/native/v1/cancel" {
				f.cancelCalls.Add(1)
				if f.cancelFail {
					w.WriteHeader(503)
					write(map[string]string{"error": "temporarily_unavailable"})
					return
				}
				write(map[string]string{"status": "denied"})
				return
			}

			f.resultCalls.Add(1)
			state, redirect, expiry := f.state, f.redirect, 60
			status := f.result
			switch status {
			case "bad_state":
				state = strings.Repeat("x", 43)
				status = "complete"
			case "bad_redirect":
				redirect = "https://other.example/callback"
				status = "complete"
			case "bad_expiry":
				expiry = 600
				status = "complete"
			case "http_error":
				w.WriteHeader(503)
				write(map[string]string{"error": "temporarily_unavailable", "error_description": "DO_NOT_ECHO"})
				return
			}

			write(map[string]any{"status": status, "state": state, "redirect_uri": redirect, "expires_in": expiry, "code": "one-use-code"})
		default:
			http.NotFound(w, r)
		}
	})
	return f
}

// begin 启动测试数据应用的登录流程
func (f *miniFixture) begin() *MiniLogin {
	f.t.Helper()
	flow, err := f.client.BeginMiniLogin(context.Background(), MiniLoginOptions{ConnectionID: "connection", PlatformCode: "fresh-platform-code",
		RedirectURI: f.redirect})
	if err != nil {
		f.t.Fatal(err)
	}
	return flow
}

// TestMiniLoginPendingCompleteAndReplay 验证迷你登录是否已完成，并进行重放
func TestMiniLoginPendingCompleteAndReplay(t *testing.T) {
	f := newMiniFixture(t)
	f.redirect = fmt.Sprintf("%s?tenant=blue", f.redirect)
	flow := f.begin()
	info := flow.Info()
	if info.Status != "pending" || time.Until(info.ExpiresAt) > 10*time.Minute || time.Until(info.ExpiresAt) < 9*time.Minute {
		t.Fatal("wrong interaction metadata")
	}
	info.Status = "changed"
	if flow.Info().Status != "pending" {
		t.Fatal("mutable flow metadata")
	}

	if result, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrDevicePending) || result != nil {
		t.Fatal("pending did not preserve flow", err)
	}

	f.result = "complete"
	flow.info.NextPollAt = time.Time{}
	result, err := flow.Poll(context.Background())
	if err != nil || result == nil || result.Claims.Subject != "user-uid" {
		t.Fatal("mini login failed", err)
	}
	if f.tokenCalls.Load() != 1 || f.resultCalls.Load() != 2 || flow.verifier != "" || flow.nonce != "" {
		t.Fatal("transaction not consumed")
	}

	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) || f.tokenCalls.Load() != 1 {
		t.Fatal("mini login replay")
	}
	if err := flow.Cancel(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) || f.cancelCalls.Load() != 0 {
		t.Fatal("completed flow cancelled")
	}
}

// TestMiniLoginRejectsBindingAndNonceSubstitution 验证小型登录是否拒绝绑定和 nonce 替换
func TestMiniLoginRejectsBindingAndNonceSubstitution(t *testing.T) {
	for _, mode := range []string{"bad_state", "bad_redirect", "bad_expiry", "unknown", "denied", "bad_nonce"} {
		t.Run(mode, func(t *testing.T) {
			f := newMiniFixture(t)
			flow := f.begin()
			f.result = mode
			if mode == "bad_nonce" {
				f.result = "complete"
				f.nonce = "substituted-nonce"
			}

			if result, err := flow.Poll(context.Background()); err == nil || result != nil {
				t.Fatal("substituted mini login accepted")
			}
			expectedCalls := int32(0)
			if mode == "bad_nonce" {
				expectedCalls = 1
			}
			if f.tokenCalls.Load() != expectedCalls {
				t.Fatal("unexpected token exchange")
			}
			if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) {
				t.Fatal("terminal result reused")
			}
		})
	}
}

// TestMiniLoginCancellationRetryForgetAndExpiry 验证迷你登录取消、重试和过期功能
func TestMiniLoginCancellationRetryForgetAndExpiry(t *testing.T) {
	f := newMiniFixture(t)
	flow := f.begin()
	f.cancelFail = true
	if err := flow.Cancel(context.Background()); err == nil || strings.Contains(err.Error(), "DO_NOT_ECHO") || flow.closed {
		t.Fatal("failed cancellation consumed flow")
	}
	f.cancelFail = false
	if err := flow.Cancel(context.Background()); err != nil || !flow.closed || f.cancelCalls.Load() != 2 {
		t.Fatal("cancellation failed", err)
	}

	flow = f.begin()
	f.result = "http_error"
	if _, err := flow.Poll(context.Background()); err == nil || flow.closed || strings.Contains(err.Error(), "DO_NOT_ECHO") {
		t.Fatal("request failure mishandled")
	}
	before := f.cancelCalls.Load()
	flow.Forget()
	flow.Forget()
	if !flow.closed || flow.verifier != "" || f.cancelCalls.Load() != before {
		t.Fatal("local forgetting called issuer")
	}

	flow = f.begin()
	flow.info.ExpiresAt = time.Now().Add(-time.Second)
	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) {
		t.Fatal("expired flow accepted")
	}
	flow.Forget()
	if flow.verifier != "" {
		t.Fatal("expired secrets retained after forget")
	}
}

// TestMiniLoginConcurrentClaim 验证并发的迷你登录声明
func TestMiniLoginConcurrentClaim(t *testing.T) {
	f := newMiniFixture(t)
	flow := f.begin()
	f.result = "complete"
	var wg sync.WaitGroup
	var successful atomic.Int32
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := flow.Poll(context.Background())
			if err == nil && result != nil {
				successful.Add(1)
			}
		}()
	}
	wg.Wait()
	if successful.Load() != 1 || f.resultCalls.Load() != 1 || f.tokenCalls.Load() != 1 {
		t.Fatal("concurrent one-use transaction replay")
	}
}

// TestMiniInteractionRequiresExplicitCreationAction 验证小型交互需要明确的创建操作
func TestMiniInteractionRequiresExplicitCreationAction(t *testing.T) {
	f := newMiniFixture(t)
	flow := f.begin()
	old := f.native
	var actions []string

	f.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/native/v1/interaction" {
			old.ServeHTTP(w, r)
			return
		}

		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["request_handle"] != flow.handle || body["code_verifier"] != flow.verifier || body["client_id"] != "server-client" {
			t.Error("missing private proof")
		}
		actions = append(actions, body["action"])
		if body["action"] == "confirm_create" {
			json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
			return
		}

		json.NewEncoder(w).Encode(map[string]any{
			"status": "pending", "step": "confirm_create", "identifier": "new@example.test",
			"confirmation_token": strings.Repeat("t", 43),
			"client": map[string]any{
				"client_id": "server-client",
				"branding": map[string]any{
					"display_name":      "Example",
					"display_name_i18n": map[string]string{"en": "Localised example"},
					"logo_url":          "https://example.test/logo.png", "dark_logo_url": "https://example.test/dark.png",
					"terms_url": "https://example.test/terms", "privacy_url": "https://example.test/privacy",
				},
			},
		})
	})

	// 在交互到达签发方之前，检测无效的输入
	for _, input := range []MiniInteractionInput{
		{Action: "send_code", Identifier: strings.Repeat("a", 255)},
		{Action: "verify_code", ChallengeID: "short", Code: "123456"},
		{Action: "verify_mfa", Code: strings.Repeat("1", 33)},
		{Action: "confirm_create", ConfirmationToken: "short"},
		{Action: "inspect", Identifier: "unexpected"},
	} {
		if _, err := flow.Interaction(context.Background(), input); !errors.Is(err, sdkerrors.ErrInvalidMiniInteractionInput) {
			t.Fatal("invalid interaction input was not rejected", err)
		}
	}
	if len(actions) != 0 {
		t.Fatal("invalid interaction input reached the issuer")
	}

	// 在明确选择之前，保持应用的品牌特性
	view, err := flow.Interaction(context.Background(), MiniInteractionInput{Action: "verify_code", ChallengeID: strings.Repeat("c", 43), Code: "123456"})
	if err != nil || view.Step != "confirm_create" || len(actions) != 1 || f.tokenCalls.Load() != 0 {
		t.Fatal("verification implicitly confirmed", err)
	}
	branding := view.Client.Branding
	if branding == nil || branding.DisplayName != "Example" || branding.DisplayNameI18n["en"] != "Localised example" ||
		branding.LogoURL != "https://example.test/logo.png" || branding.DarkLogoURL != "https://example.test/dark.png" ||
		branding.TermsURL != "https://example.test/terms" || branding.PrivacyURL != "https://example.test/privacy" {
		t.Fatal("native interaction lost application branding")
	}

	if _, err = flow.Interaction(context.Background(), MiniInteractionInput{Action: "confirm_create", ConfirmationToken: view.ConfirmationToken}); err != nil {
		t.Fatal(err)
	}
	if len(actions) != 2 || actions[1] != "confirm_create" {
		t.Fatal(actions)
	}
}

// TestMiniLoginRefusesSecretsRedirectsAndCookies 验证小型登录操作，拒绝秘密参数、重定向以及 cookie 的使用
func TestMiniLoginRefusesSecretsRedirectsAndCookies(t *testing.T) {
	f := newMiniFixture(t)
	f.client.config.ClientSecret = "not-allowed"
	if _, err := f.client.BeginMiniLogin(context.Background(), MiniLoginOptions{}); err == nil {
		t.Fatal("confidential mini client accepted")
	}

	for _, origin := range []string{"https://accounts.example/", "https://accounts.example/mini", "https://accounts.example?x=y",
		"https://accounts.example?", "https://accounts.example#", "http://accounts.example"} {
		if _, err := New(Config{Issuer: "https://issuer.example", ClientID: "client", AccountOrigin: origin}); err == nil {
			t.Fatal("invalid account origin accepted")
		}
	}

	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls.Add(1) }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			t.Error("cookie jar sent native credentials")
		}
		w.Header().Set("Location", target.URL)
		w.WriteHeader(307)
	}))
	defer server.Close()

	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(server.URL)
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "must-not-send"}})
	client, err := New(Config{Issuer: server.URL, ClientID: "client", AccountOrigin: "https://accounts.example", AllowLocalHTTP: true,
		HTTPClient: &http.Client{Jar: jar}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.BeginMiniLogin(context.Background(), MiniLoginOptions{ConnectionID: "connection", PlatformCode: "code",
		RedirectURI: "http://localhost/callback"}); err == nil || targetCalls.Load() != 0 {
		t.Fatal("native credentials followed redirect")
	}
}

// TestMiniLoginValidatesOptionsBeforeSendingCode 验证微型登录，在发送代码之前验证选项
func TestMiniLoginValidatesOptionsBeforeSendingCode(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(500) }))
	defer server.Close()
	client, err := New(Config{Issuer: server.URL, ClientID: "client", AccountOrigin: "https://accounts.example", AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}

	for _, mutate := range []func(*MiniLoginOptions){
		func(o *MiniLoginOptions) { o.ConnectionID = "" },
		func(o *MiniLoginOptions) { o.ConnectionID = strings.Repeat("a", 129) },
		func(o *MiniLoginOptions) { o.PlatformCode = "" },
		func(o *MiniLoginOptions) { o.PlatformCode = "code\nother" },
		func(o *MiniLoginOptions) { o.PlatformCode = strings.Repeat("a", 2049) },
		func(o *MiniLoginOptions) { o.RedirectURI = "http://remote.example/callback" },
		func(o *MiniLoginOptions) { o.RedirectURI = "https://business.example/callback?code=other" },
		func(o *MiniLoginOptions) { o.Scopes = []string{"profile"} },
		func(o *MiniLoginOptions) { o.Scopes = []string{"openid", "admin"} },
	} {
		options := MiniLoginOptions{ConnectionID: "connection", PlatformCode: "code", RedirectURI: "https://business.example/callback"}
		mutate(&options)
		if _, err := client.BeginMiniLogin(context.Background(), options); err == nil {
			t.Fatal("invalid mini options accepted")
		}
	}

	if calls.Load() != 0 {
		t.Fatal("platform code sent before local validation")
	}
}

// TestMiniLoginValidatesInitialReplyAndSupportsReady 验证迷你登录，验证初始回复，并支持准备状态
func TestMiniLoginValidatesInitialReplyAndSupportsReady(t *testing.T) {
	f := newMiniFixture(t)
	for _, mutate := range []func(){
		func() { f.initialStatus = "complete" },
		func() { f.handle = "short" },
		func() { f.handle = strings.Repeat("!", 43) },
		func() { f.lifetime = 901 },
		func() { f.lifetime = 0 },
	} {
		f.initialStatus, f.handle, f.lifetime = "pending", strings.Repeat("h", 43), 600
		mutate()
		if _, err := f.client.BeginMiniLogin(context.Background(), MiniLoginOptions{ConnectionID: "connection", PlatformCode: "fresh-platform-code",
			RedirectURI: "http://localhost:4000/callback"}); err == nil {
			t.Fatal("invalid initial native reply accepted")
		}
	}

	f.initialStatus, f.handle, f.lifetime = "ready", strings.Repeat("h", 43), 720
	flow := f.begin()
	if info := flow.Info(); info.Status != "ready" || time.Until(info.ExpiresAt) <= 11*time.Minute {
		t.Fatal("ready flow lost")
	}
	f.result = "complete"
	if result, err := flow.Poll(context.Background()); err != nil || result == nil {
		t.Fatal("ready flow failed", err)
	}
}
