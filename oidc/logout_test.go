package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// signLogout 签署测试数据回退通道注销令牌
func (f *issuerFixture) signLogout(claims map[string]any, typ string) string {
	f.t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "current", "typ": typ})
	payload, _ := json.Marshal(claims)
	message := strings.Join([]string{base64.RawURLEncoding.EncodeToString(header), base64.RawURLEncoding.EncodeToString(payload)}, ".")
	hash := sha256.Sum256([]byte(message))
	sig, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, hash[:])
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Join([]string{message, base64.RawURLEncoding.EncodeToString(sig)}, ".")
}

// TestFrontchannelRequiresMatchingBrowserSession 验证前通道需要匹配的浏览器会话
func TestFrontchannelRequiresMatchingBrowserSession(t *testing.T) {
	f := newIssuerFixture(t)
	registry := f.client.NewMemorySessionRegistry()
	raw := f.baseClaims()
	raw["sid"] = "front-session"
	claims, err := f.client.VerifyIDTokenWithoutNonce(context.Background(), f.sign(raw), "access-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err = registry.Register(context.Background(), "cookie", claims, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	other := *claims
	other.SessionID = "other-session"
	if err = registry.Register(context.Background(), "other-cookie", &other, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	handler := f.client.FrontchannelLogoutHandler(registry, func(r *http.Request) string {
		cookie, err := r.Cookie("session")
		if err != nil {
			return ""
		}
		return cookie.Value
	})

	// 使用选定的浏览器身份发送前端通道请求
	send := func(cookie, issuer, sid string) int {
		r := httptest.NewRequest("GET", fmt.Sprintf("http://localhost/front?%s", url.Values{"iss": {issuer}, "sid": {sid}, "static": {"keep"}}.Encode()), nil)
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "session", Value: cookie})
		}
		w := httptest.NewRecorder()
		w.Header().Set("X-Frame-Options", "DENY")
		handler.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Frame-Options") != "" ||
			!strings.Contains(w.Header().Get("Content-Security-Policy"), fmt.Sprintf("frame-ancestors %s", f.server.URL)) {
			t.Fatal("receiver cannot be safely framed by OP")
		}
		return w.Code
	}

	if send("", f.server.URL, "front-session") != 200 || !registryActive(t, registry, "cookie") {
		t.Fatal("unsigned request without cookie terminated a session")
	}
	if send("cookie", "https://wrong.example.com", "front-session") != 200 || !registryActive(t, registry, "cookie") {
		t.Fatal("wrong issuer terminated session")
	}
	if send("cookie", f.server.URL, "other-session") != 200 || !registryActive(t, registry, "cookie") {
		t.Fatal("another device sid terminated session")
	}

	if send("cookie", f.server.URL, "front-session") != 200 || registryActive(t, registry, "cookie") || !registryActive(t, registry, "other-cookie") {
		t.Fatal("incorrect matching-cookie logout scope")
	}
	if send("cookie", f.server.URL, "front-session") != 200 {
		t.Fatal("front-channel replay not idempotent")
	}
	if err = registry.Register(context.Background(), "late-cookie", claims, time.Now().Add(time.Hour)); err == nil {
		t.Fatal("ended session resurrected")
	}
}

// logoutClaims 返回有效的基线注销令牌声明
func (f *issuerFixture) logoutClaims() map[string]any {
	return map[string]any{"iss": f.server.URL, "aud": "server-client", "sub": "user-uid", "sid": "rp-session", "iat": time.Now().Unix(),
		"exp": time.Now().Add(2 * time.Minute).Unix(), "jti": "logout-1",
		"events": map[string]any{"http://schemas.openid.net/event/backchannel-logout": map[string]any{}}}
}

// TestLogoutTokenPurposeAndClaims 验证注销令牌的目的和声明
func TestLogoutTokenPurposeAndClaims(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	token := f.signLogout(f.logoutClaims(), "logout+jwt")
	event, err := f.client.VerifyLogoutToken(ctx, token)
	if err != nil || event.Subject != "user-uid" || event.SessionID != "rp-session" {
		t.Fatal(event, err)
	}

	// 在双向操作中，将注销令牌与身份令牌分开处理
	if _, err = f.client.VerifyIDTokenWithoutNonce(ctx, token, ""); err == nil {
		t.Fatal("logout accepted as ID token")
	}
	if _, err = f.client.VerifyLogoutToken(ctx, f.signLogout(f.logoutClaims(), "JWT")); err == nil {
		t.Fatal("ID-token purpose accepted for logout")
	}

	// 拒绝带有不匹配或不完整声明的注销令牌
	cases := map[string]func(map[string]any){
		"issuer":             func(c map[string]any) { c["iss"] = "https://other.example" },
		"audience":           func(c map[string]any) { c["aud"] = "other-client" },
		"nonce null":         func(c map[string]any) { c["nonce"] = nil },
		"nonce empty":        func(c map[string]any) { c["nonce"] = "" },
		"no subject or sid":  func(c map[string]any) { delete(c, "sub"); delete(c, "sid") },
		"missing expiration": func(c map[string]any) { delete(c, "exp") },
		"expired":            func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() },
		"long validity":      func(c map[string]any) { c["exp"] = time.Now().Add(time.Hour).Unix() },
		"future":             func(c map[string]any) { c["iat"] = time.Now().Add(time.Hour).Unix() },
		"old":                func(c map[string]any) { c["iat"] = time.Now().Add(-time.Hour).Unix() },

		"wrong event": func(c map[string]any) { c["events"] = map[string]any{"other": map[string]any{}} },
		"event null": func(c map[string]any) {
			c["events"] = map[string]any{"http://schemas.openid.net/event/backchannel-logout": nil}
		},
		"event array": func(c map[string]any) {
			c["events"] = map[string]any{"http://schemas.openid.net/event/backchannel-logout": []string{}}
		},
		"jti missing": func(c map[string]any) { delete(c, "jti") },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			claims := f.logoutClaims()
			mutate(claims)
			if _, err := f.client.VerifyLogoutToken(ctx, f.signLogout(claims, "logout+jwt")); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}

// TestBackchannelReceiverAndAtomicSessionRegistry 验证回传通道接收器和原子会话注册器
func TestBackchannelReceiverAndAtomicSessionRegistry(t *testing.T) {
	f := newIssuerFixture(t)
	registry := f.client.NewMemorySessionRegistry()
	ctx := context.Background()
	raw := f.baseClaims()
	raw["sid"] = "rp-session"
	claims, err := f.client.VerifyIDTokenWithoutNonce(ctx, f.sign(raw), "access-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err = registry.Register(context.Background(), "cookie-1", claims, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	other := *claims
	other.SessionID = "another-device"
	if err = registry.Register(context.Background(), "cookie-2", &other, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	handler := f.client.BackchannelLogoutHandler(registry.ApplyLogout)
	token := f.signLogout(f.logoutClaims(), "logout+jwt")
	// 向接收方发送一个回传通道消息
	request := func(body string) int {
		r := httptest.NewRequest("POST", "/backchannel-logout", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable logout")
		}
		return w.Code
	}

	form := url.Values{"logout_token": {token}, "extension": {"ignored"}}.Encode()
	if status := request(form); status != 200 {
		t.Fatal("logout rejected", status)
	}
	if registryActive(t, registry, "cookie-1") || !registryActive(t, registry, "cookie-2") {
		t.Fatal("incorrect logout scope")
	}
	if status := request(form); status != 200 {
		t.Fatal("replay was not idempotent", status)
	}
	if err = registry.Register(context.Background(), "delayed-callback", claims, time.Now().Add(time.Hour)); err == nil {
		t.Fatal("logout resurrected by delayed callback")
	}

	if status := request(fmt.Sprintf("%s&logout_token=another", form)); status != 400 {
		t.Fatal("ambiguous token accepted", status)
	}
	if status := request(fmt.Sprintf("logout_token=%s", strings.Repeat("x", 65537))); status != 400 {
		t.Fatal("oversize token accepted", status)
	}

	failing := f.client.BackchannelLogoutHandler(func(context.Context, *LogoutEvent) error { return errors.New("private database details") })
	r := httptest.NewRequest("POST", "/", strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	failing.ServeHTTP(w, r)
	if w.Code != 503 || strings.Contains(w.Body.String(), "private") {
		t.Fatal("store failure not retryable/redacted")
	}

	// 检查并发终止和注册是否总是会结束会话
	event, _ := f.client.VerifyLogoutToken(ctx, token)
	for i := 0; i < 50; i++ {
		store := f.client.NewMemorySessionRegistry()
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = store.Register(context.Background(), "race", claims, time.Now().Add(time.Hour))
		}()
		go func() { defer wg.Done(); _ = store.ApplyLogout(ctx, event) }()
		wg.Wait()
		if registryActive(t, store, "race") {
			t.Fatal("concurrent callback resurrected session")
		}
	}
}

// registryActive 检查实时注册表的结果，同时不隐藏存储失败的情况
func registryActive(t *testing.T, registry SessionRegistry, id string) bool {
	t.Helper()
	active, err := registry.Active(context.Background(), id)
	if err != nil {
		t.Fatal("session lookup failed", err)
	}
	return active
}
