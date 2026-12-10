package minibackend

import (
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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
)

// fixtureTransport 在不访问私有 SDK 状态的情况下，保持注入的传输层是可变的
type fixtureTransport struct{ next http.RoundTripper }

// RoundTrip 将请求转发到当前配置的隔离签发方传输层
func (f *fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f.next.RoundTrip(r)
}

// issuerFixture 拥有独立的签名签发方及其公共 SDK 客户端
type issuerFixture struct {
	t                *testing.T
	server           *httptest.Server
	key              *rsa.PrivateKey
	client           *oidc.Client
	transport        *fixtureTransport
	nonce, challenge string
	tokenCalls       atomic.Int32
	native           http.Handler
}

// newIssuerFixture 创建一个独立的签发方，并通过公共配置注入其传输层
func newIssuerFixture(t *testing.T) *issuerFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)

	if err != nil {
		t.Fatal(err)
	}

	f := &issuerFixture{t: t, key: key, transport: &fixtureTransport{next: http.DefaultTransport}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	f.client = f.newClient("")
	return f
}

// newClient 创建一个具有独立配置身份验证功能的全新协议客户端
func (f *issuerFixture) newClient(secret string) *oidc.Client {
	f.t.Helper()
	client, err := oidc.New(oidc.Config{
		Issuer: f.server.URL, ClientID: "server-client", ClientSecret: secret,
		AccountOrigin: "https://accounts.example", AllowLocalHTTP: true,
		HTTPClient: &http.Client{Transport: f.transport},
	})

	if err != nil {
		f.t.Fatal(err)
	}

	return client
}

// serveHTTP 为真实的应用软件开发请求提供发现功能、签名密钥以及身份操作功能
func (f *issuerFixture) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		base := f.server.URL
		f.encode(w, oidc.Discovery{
			Issuer: base, AuthorizationEndpoint: fmt.Sprintf("%s/authorize", base), TokenEndpoint: fmt.Sprintf("%s/oauth/token", base),
			UserInfoEndpoint: fmt.Sprintf("%s/userinfo", base), JWKSURI: fmt.Sprintf("%s/keys", base), RevocationEndpoint: fmt.Sprintf("%s/revoke", base),
			EndSessionEndpoint: fmt.Sprintf("%s/end_session", base),
		})

	case "/keys":
		f.encode(w, map[string]any{"keys": []any{f.publicKey("current")}})
	case "/oauth/token":
		f.serveTokens(w, r)
	case "/userinfo":
		if r.Header.Get("Authorization") != "Bearer access-secret" {
			f.t.Error("missing bearer")
		}
		f.encode(w, map[string]any{"sub": "user-uid", "name": "Example"})
	case "/revoke":
		w.WriteHeader(200)

	default:
		if strings.HasPrefix(r.URL.Path, "/native/v1/") && f.native != nil {
			f.native.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	}
}

// serveTokens 在颁发签名凭据之前，验证公共客户端和 PKCE 绑定
func (f *issuerFixture) serveTokens(w http.ResponseWriter, r *http.Request) {
	f.tokenCalls.Add(1)

	if err := r.ParseForm(); err != nil {
		f.t.Error(err)
	}

	if r.Header.Get("Authorization") != "" || r.Form.Get("client_id") != "server-client" {
		f.t.Error("invalid public client authentication")
	}

	if r.Form.Get("grant_type") == "authorization_code" {
		hash := sha256.Sum256([]byte(r.Form.Get("code_verifier")))

		if base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge || r.Form.Get("redirect_uri") != "http://localhost:4000/callback" {
			f.t.Error("PKCE or callback mismatch")
		}
	}

	f.encode(w, oidc.TokenSet{
		AccessToken: "access-secret", RefreshToken: "rotated-refresh-secret", TokenType: "Bearer", ExpiresIn: 600,
		IDToken: f.sign("current", f.baseClaims()),
	})
}

// publicKey 在提供的标识符下宣传该测试数据的 RSA 验证密钥
func (f *issuerFixture) publicKey(id string) map[string]any {
	return map[string]any{
		"kty": "RSA", "kid": id, "alg": "RS256", "use": "sig",
		"n": base64.RawURLEncoding.EncodeToString(f.key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(f.key.E)).Bytes()),
	}
}

// encode 生成签发方响应并报告任何测试数据编码失败的情况
func (f *issuerFixture) encode(w http.ResponseWriter, value any) {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		f.t.Error(err)
	}
}

// baseClaims 返回当前账号身份和访问令牌哈希
func (f *issuerFixture) baseClaims() map[string]any {
	hash := sha256.Sum256([]byte("access-secret"))
	return map[string]any{
		"iss": f.server.URL, "sub": "user-uid", "aud": "server-client", "exp": time.Now().Add(5 * time.Minute).Unix(),
		"iat": time.Now().Unix(), "nonce": f.nonce, "at_hash": base64.RawURLEncoding.EncodeToString(hash[:16]),
	}
}

// sign 使用测试数据的 RSA 私钥签署提供的声明
func (f *issuerFixture) sign(id string, claims map[string]any) string {
	f.t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": id, "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	message := strings.Join([]string{base64.RawURLEncoding.EncodeToString(header), base64.RawURLEncoding.EncodeToString(payload)}, ".")
	hash := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, hash[:])

	if err != nil {
		f.t.Fatal(err)
	}

	return strings.Join([]string{message, base64.RawURLEncoding.EncodeToString(signature)}, ".")
}
