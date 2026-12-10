package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type issuerFixture struct {
	t                    *testing.T
	server               *httptest.Server
	key                  *rsa.PrivateKey
	client               *Client
	nonce, challenge     string
	redirect             string
	authorisationQuery   string
	tokenCalls, keyCalls atomic.Int32
	native               http.Handler
}

// newIssuerFixture 使用签名密钥创建一个独立的 OIDC 签发方
func newIssuerFixture(t *testing.T) *issuerFixture {
	t.Helper()
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	f := &issuerFixture{t: t, key: key, redirect: "http://localhost:4000/callback"}

	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 成功编码的签发方回复
		encode := func(value any) {
			if e := json.NewEncoder(w).Encode(value); e != nil {
				t.Error(e)
			}
		}

		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			base := f.server.URL
			encode(Discovery{
				Issuer:                base,
				AuthorizationEndpoint: fmt.Sprint(base, "/authorize", f.authorisationQuery),
				TokenEndpoint:         fmt.Sprintf("%s/oauth/token", base),
				UserInfoEndpoint:      fmt.Sprintf("%s/userinfo", base),
				JWKSURI:               fmt.Sprintf("%s/keys", base),
				RevocationEndpoint:    fmt.Sprintf("%s/revoke", base),
				EndSessionEndpoint:    fmt.Sprintf("%s/end_session", base),
			})
		case "/keys":
			f.keyCalls.Add(1)
			encode(map[string]any{"keys": []any{map[string]any{"kty": "RSA", "kid": "current", "alg": "RS256", "use": "sig",
				"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}}})

		case "/oauth/token":
			f.tokenCalls.Add(1)
			if e := r.ParseForm(); e != nil {
				t.Error(e)
			}
			id, secret, ok := r.BasicAuth()
			id, _ = url.QueryUnescape(id)
			secret, _ = url.QueryUnescape(secret)
			if f.client.config.ClientSecret == "" {
				if ok || r.Form.Get("client_id") != "server-client" {
					t.Error("invalid public client authentication")
				}
			} else if !ok || id != "server-client" || secret != "special:secret+&" {
				t.Error("invalid confidential client authentication")
			}

			if r.Form.Get("grant_type") == "authorization_code" {
				hash := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
				if base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge || r.Form.Get("redirect_uri") != f.redirect {
					t.Error("PKCE or callback mismatch")
				}
			}
			encode(TokenSet{AccessToken: "access-secret", RefreshToken: "rotated-refresh-secret", IDToken: f.sign(f.baseClaims()), TokenType: "Bearer", ExpiresIn: 600})

		case "/userinfo":
			if r.Header.Get("Authorization") != "Bearer access-secret" {
				t.Error("missing bearer")
			}
			encode(map[string]any{"sub": "user-uid", "name": "Example"})
		case "/revoke":
			w.WriteHeader(200)

		default:
			if strings.HasPrefix(r.URL.Path, "/native/v1/") && f.native != nil {
				f.native.ServeHTTP(w, r)
				return
			}
			http.NotFound(w, r)
		}
	}))

	t.Cleanup(f.server.Close)
	f.client, e = New(Config{Issuer: f.server.URL, ClientID: "server-client", ClientSecret: "special:secret+&", AllowLocalHTTP: true})
	if e != nil {
		t.Fatal(e)
	}
	return f
}

// baseClaims 返回测试数据有效的基线 ID 令牌声明
func (f *issuerFixture) baseClaims() map[string]any {
	hash := sha256.Sum256([]byte("access-secret"))
	return map[string]any{"iss": f.server.URL, "sub": "user-uid", "aud": "server-client", "exp": time.Now().Add(5 * time.Minute).Unix(),
		"iat": time.Now().Unix(), "nonce": f.nonce, "at_hash": base64.RawURLEncoding.EncodeToString(hash[:16])}
}

// sign 签署测试数据令牌声明
func (f *issuerFixture) sign(claims map[string]any) string {
	f.t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "current", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	message := strings.Join([]string{base64.RawURLEncoding.EncodeToString(header), base64.RawURLEncoding.EncodeToString(payload)}, ".")
	hash := sha256.Sum256([]byte(message))
	signature, e := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, hash[:])
	if e != nil {
		f.t.Fatal(e)
	}
	return strings.Join([]string{message, base64.RawURLEncoding.EncodeToString(signature)}, ".")
}

// begin 启动测试数据应用的登录流程
func (f *issuerFixture) begin(binding string) string {
	f.t.Helper()
	destination, e := f.client.BeginLogin(context.Background(), LoginOptions{RedirectURI: "http://localhost:4000/callback",
		BrowserBinding: binding, Scopes: []string{"openid", "offline_access"}})
	if e != nil {
		f.t.Fatal(e)
	}
	u, _ := url.Parse(destination)
	q := u.Query()
	f.nonce, f.challenge = q.Get("nonce"), q.Get("code_challenge")
	if q.Get("code_challenge_method") != "S256" || len(q.Get("state")) != 43 || len(f.nonce) != 43 || len(f.challenge) != 43 {
		f.t.Fatal("invalid login transaction")
	}
	return fmt.Sprintf("http://localhost:4000/callback?%s", url.Values{"state": {q.Get("state")}, "code": {"one-use-code"}}.Encode())
}

// TestServerLoginRefreshAndSubjectBinding 验证服务器登录刷新和主体绑定
func TestServerLoginRefreshAndSubjectBinding(t *testing.T) {
	f := newIssuerFixture(t)
	binding := strings.Repeat("random-session-binding", 2)
	callback := f.begin(binding)
	result, e := f.client.CompleteLogin(context.Background(), callback, binding)
	if e != nil || result.Claims.Subject != "user-uid" {
		t.Fatal(result, e)
	}

	if f.tokenCalls.Load() != 1 {
		t.Fatal("wrong token request count")
	}
	if _, e = f.client.CompleteLogin(context.Background(), callback, binding); e == nil || f.tokenCalls.Load() != 1 {
		t.Fatal("login callback replayed")
	}

	if _, e = f.client.UserInfo(context.Background(), result.Tokens.AccessToken, "other-uid"); e == nil {
		t.Fatal("UserInfo subject substitution accepted")
	}
	if _, e = f.client.UserInfo(context.Background(), result.Tokens.AccessToken, result.Claims.Subject); e != nil {
		t.Fatal(e)
	}

	if _, e = f.client.Refresh(context.Background(), result.Tokens.RefreshToken, "other-uid"); e == nil {
		t.Fatal("refresh changed user")
	}
	if tokens, e := f.client.Refresh(context.Background(), result.Tokens.RefreshToken, result.Claims.Subject); e != nil ||
		tokens.Tokens.RefreshToken != "rotated-refresh-secret" {
		t.Fatal("refresh failed", e)
	}

	if e = f.client.Revoke(context.Background(), result.Tokens.RefreshToken); e != nil {
		t.Fatal(e)
	}
}

// TestLoginBrowserBindingAndDuplicateParameters 验证浏览器绑定和重复参数
func TestLoginBrowserBindingAndDuplicateParameters(t *testing.T) {
	f := newIssuerFixture(t)
	binding := strings.Repeat("random-binding", 4)
	callback := f.begin(binding)
	if _, e := f.client.CompleteLogin(context.Background(), callback, strings.Repeat("attacker-binding", 4)); e == nil || f.tokenCalls.Load() != 0 {
		t.Fatal("cross-browser login accepted")
	}
	callback = f.begin(binding)
	if _, e := f.client.CompleteLogin(context.Background(), fmt.Sprintf("%s&code=other", callback), binding); e == nil || f.tokenCalls.Load() != 0 {
		t.Fatal("duplicate code accepted")
	}
	if _, e := f.client.CompleteLogin(context.Background(), strings.Replace(callback, "localhost:4000", "evil.example", 1), binding); e == nil {
		t.Fatal("callback origin substitution accepted")
	}
}

// TestTrustedIDAudiences 在登录和会话注册时验证共享接收方
func TestTrustedIDAudiences(t *testing.T) {
	f := newIssuerFixture(t)
	config := f.client.config
	config.TrustedAudiences = []string{"companion"}
	client, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	config.TrustedAudiences[0] = "changed"
	raw := f.baseClaims()
	raw["aud"], raw["azp"], raw["sid"] = []string{"companion", config.ClientID}, config.ClientID, "session"
	claims, err := client.VerifyIDTokenWithoutNonce(context.Background(), f.sign(raw), "access-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.NewMemorySessionRegistry().Register(context.Background(), "business", claims, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := f.client.NewMemorySessionRegistry().Register(context.Background(), "business", claims, time.Now().Add(time.Hour)); err == nil {
		t.Fatal("session accepted an untrusted additional audience")
	}
}

// TestIDTokenAdversarialClaims 验证伪造或篡改声明的 ID 令牌会被拒绝
func TestIDTokenAdversarialClaims(t *testing.T) {
	f := newIssuerFixture(t)
	f.nonce = "expected-nonce"

	// 拒绝不正确的身份、受众和凭证声明
	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"issuer", func(c map[string]any) { c["iss"] = "https://evil.example" }},
		{"audience", func(c map[string]any) { c["aud"] = "other-client" }},
		{"multi-audience without azp", func(c map[string]any) { c["aud"] = []string{"server-client", "other"} }},
		{"untrusted additional audience", func(c map[string]any) {
			c["aud"], c["azp"] = []string{"server-client", "other"}, "server-client"
		}},
		{"wrong azp", func(c map[string]any) { c["azp"] = "other" }},

		{"expired", func(c map[string]any) {
			c["iat"] = time.Now().Add(-10 * time.Minute).Unix()
			c["exp"] = time.Now().Add(-2 * time.Minute).Unix()
		}},
		{"future issued", func(c map[string]any) { c["iat"] = time.Now().Add(2 * time.Minute).Unix() }},
		{"future nbf", func(c map[string]any) { c["nbf"] = time.Now().Add(2 * time.Minute).Unix() }},
		{"missing sub", func(c map[string]any) { delete(c, "sub") }},
		{"nonce", func(c map[string]any) { c["nonce"] = "wrong" }},
		{"at hash", func(c map[string]any) { c["at_hash"] = "wrong" }},
	} {

		t.Run(tc.name, func(t *testing.T) {
			claims := f.baseClaims()
			tc.mutate(claims)
			if _, e := f.client.VerifyIDToken(context.Background(), f.sign(claims), f.nonce, "access-secret"); e == nil {
				t.Fatal("invalid ID token accepted")
			}
		})
	}

	// 在修改已签名的内容之前，先验证基准令牌
	valid := f.sign(f.baseClaims())
	if _, e := f.client.VerifyIDToken(context.Background(), valid, f.nonce, "access-secret"); e != nil {
		t.Fatal(e)
	}
	parts := strings.Split(valid, ".")
	parts[1] = base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"attacker"}`))
	if _, e := f.client.VerifyIDToken(context.Background(), strings.Join(parts, "."), f.nonce, "access-secret"); e == nil {
		t.Fatal("bad signature accepted")
	}

	header, _ := json.Marshal(map[string]string{"alg": "none", "kid": "current"})
	parts[0] = base64.RawURLEncoding.EncodeToString(header)
	if _, e := f.client.VerifyIDToken(context.Background(), strings.Join(parts, "."), f.nonce, "access-secret"); e == nil {
		t.Fatal("unsigned ID token accepted")
	}
	if f.keyCalls.Load() != 1 {
		t.Fatal("JWKS cache not reused")
	}
}

// TestDiscoveryAndHTTPRedirectDoNotLeakCredentials 验证发现和 HTTP 重定向不会泄露凭据
func TestDiscoveryAndHTTPRedirectDoNotLeakCredentials(t *testing.T) {
	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls.Add(1); w.Write([]byte(`{}`)) }))
	defer target.Close()

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/openid-configuration" {
			json.NewEncoder(w).Encode(Discovery{Issuer: server.URL, AuthorizationEndpoint: fmt.Sprintf("%s/authorize", server.URL),
				TokenEndpoint: fmt.Sprintf("%s/token", target.URL), UserInfoEndpoint: fmt.Sprintf("%s/userinfo", server.URL), JWKSURI: fmt.Sprintf("%s/keys", server.URL)})
			return
		}
		http.Redirect(w, r, target.URL, 302)
	}))
	defer server.Close()

	client, e := New(Config{Issuer: server.URL, ClientID: "client", ClientSecret: "secret", AllowLocalHTTP: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = client.Discover(context.Background()); e == nil || targetCalls.Load() != 0 {
		t.Fatal("cross-origin discovery endpoint accepted")
	}

	request, _ := http.NewRequest("GET", fmt.Sprintf("%s/redirect", server.URL), nil)
	if _, e = client.requestJSON(request, nil); e == nil || targetCalls.Load() != 0 {
		t.Fatal("HTTP redirect followed")
	}
	if _, e = New(Config{Issuer: "http://public.example", ClientID: "client", AllowLocalHTTP: true}); e == nil {
		t.Fatal("development mode accepted public HTTP")
	}
}

// TestTransactionsConsumeAtomicallyAndExpire 验证事务是否原子性消耗且到期
func TestTransactionsConsumeAtomicallyAndExpire(t *testing.T) {
	store := NewMemoryTransactionStore()
	store.Put(context.Background(), "one", Transaction{ExpiresAt: time.Now().Add(time.Minute)})
	var successes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := store.Consume(context.Background(), "one"); e == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatal("transaction reused concurrently")
	}

	store.Put(context.Background(), "expired", Transaction{ExpiresAt: time.Now().Add(-time.Second)})
	if _, e := store.Consume(context.Background(), "expired"); e == nil {
		t.Fatal("expired transaction accepted")
	}
}

// TestRootBrowserCallbacks 在交换已注册的重定向请求时，验证接收到的 HTTP 根信息是否匹配
func TestRootBrowserCallbacks(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	binding := strings.Repeat("browser-session", 4)
	f.redirect = "https://app.example.test?tenant=blue"
	location, err := f.client.BeginLogin(ctx, LoginOptions{RedirectURI: f.redirect, BrowserBinding: binding})
	if err != nil {
		t.Fatal(err)
	}
	authorisation, err := url.Parse(location)
	if err != nil {
		t.Fatal(err)
	}
	q := authorisation.Query()
	f.nonce, f.challenge = q.Get("nonce"), q.Get("code_challenge")
	callback := fmt.Sprintf("https://app.example.test/?tenant=blue&code=one-use-code&state=%s", url.QueryEscape(q.Get("state")))
	if _, err := f.client.CompleteLogin(ctx, callback, binding); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/", "/other", "/%2F"} {
		destination, err := f.client.BeginLogout(ctx, "fixture-hint", f.redirect, binding)
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(destination)
		if err != nil {
			t.Fatal(err)
		}
		callback := fmt.Sprintf("https://app.example.test%s?tenant=blue&state=%s", path, url.QueryEscape(u.Query().Get("state")))
		if err := f.client.CompleteLogout(ctx, callback, binding); (err == nil) != (path == "/") {
			t.Fatal("unexpected root callback decision", path, err)
		}
	}
}

// TestLogoutStateIsBoundAndCannotBecomeLogin 验证注销状态已绑定且无法变为登录状态
func TestLogoutStateIsBoundAndCannotBecomeLogin(t *testing.T) {
	f := newIssuerFixture(t)
	binding := strings.Repeat("browser-session", 4)
	const registered = "http://localhost:4000/signed-out?tenant=blue"
	destination, e := f.client.BeginLogout(context.Background(), "id-token-hint", registered, binding)
	if e != nil {
		t.Fatal(e)
	}
	u, _ := url.Parse(destination)

	callback := fmt.Sprintf("%s&state=%s", registered, url.QueryEscape(u.Query().Get("state")))
	if e = f.client.CompleteLogout(context.Background(), callback, binding); e != nil {
		t.Fatal(e)
	}
	if e = f.client.CompleteLogout(context.Background(), callback, binding); e == nil {
		t.Fatal("logout state replayed")
	}

	destination, e = f.client.BeginLogout(context.Background(), "id-token-hint", "http://localhost:4000/signed-out", binding)
	if e != nil {
		t.Fatal(e)
	}
	u, _ = url.Parse(destination)
	callback = fmt.Sprintf("http://localhost:4000/signed-out?code=must-not-exchange&state=%s", url.QueryEscape(u.Query().Get("state")))
	if _, e = f.client.CompleteLogin(context.Background(), callback, binding); e == nil || f.tokenCalls.Load() != 0 {
		t.Fatal("logout state accepted as login")
	}
}

// TestUnknownKeyIDsDoNotTriggerRequestFlood 验证未知密钥，i DS 不会触发请求洪水
func TestUnknownKeyIDsDoNotTriggerRequestFlood(t *testing.T) {
	f := newIssuerFixture(t)
	f.nonce = "nonce"
	valid := f.sign(f.baseClaims())
	if _, e := f.client.VerifyIDToken(context.Background(), valid, f.nonce, "access-secret"); e != nil {
		t.Fatal(e)
	}
	parts := strings.Split(valid, ".")
	for i := 0; i < 30; i++ {
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": fmt.Sprintf("unknown-%s", strings.Repeat("a", i))})
		parts[0] = base64.RawURLEncoding.EncodeToString(header)
		if _, e := f.client.VerifyIDToken(context.Background(), strings.Join(parts, "."), f.nonce, "access-secret"); e == nil {
			t.Fatal("unknown kid accepted")
		}
	}
	if f.keyCalls.Load() != 1 {
		t.Fatal("unknown kid caused outbound flood", f.keyCalls.Load())
	}
}
