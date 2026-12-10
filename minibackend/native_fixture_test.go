package minibackend

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// miniFixture 为公共原生登录流程提供可控制的完成和取消功能
type miniFixture struct {
	*issuerFixture
	state      string
	result     string
	cancelFail bool
}

// newMiniFixture 将本地的登录路由附加到隔离的签名签发方
func newMiniFixture(t *testing.T) *miniFixture {
	t.Helper()
	f := &miniFixture{issuerFixture: newIssuerFixture(t), result: "pending"}
	f.native = http.HandlerFunc(f.serveNative)
	return f
}

// serveNative 验证本地传输层，并执行所请求的凭证操作
func (f *miniFixture) serveNative(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" ||
		r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
		f.t.Error("native request must be JSON, cookie-free and without client secrets")
	}
	var body map[string]any
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		f.t.Error("invalid JSON")
		return
	}
	if body["client_id"] != "server-client" {
		f.t.Error("wrong client binding")
	}
	switch r.URL.Path {
	case "/native/v1/login":
		f.beginNative(w, body)
	case "/native/v1/result", "/native/v1/cancel":
		f.finishNative(w, r, body)
	default:
		http.NotFound(w, r)
	}
}

// beginNative 记录独立事务凭证和固定的应用绑定
func (f *miniFixture) beginNative(w http.ResponseWriter, body map[string]any) {
	if body["platform_code"] != "fresh-platform-code" || body["connection_id"] != "connection" ||
		body["redirect_uri"] != "http://localhost:4000/callback" || len(body) != 8 {
		f.t.Error("wrong platform or redirect binding")
	}
	f.nonce, _ = body["nonce"].(string)
	f.challenge, _ = body["code_challenge"].(string)
	f.state, _ = body["state"].(string)
	if !validSessionToken(f.nonce) || !validSessionToken(f.challenge) || !validSessionToken(f.state) ||
		f.nonce == f.state || f.nonce == f.challenge {
		f.t.Error("missing independent strong transaction values")
	}
	f.encode(w, map[string]any{"status": "pending", "request_handle": strings.Repeat("h", 43), "expires_in": 600})
}

// finishNative 在完成或取消待处理的事务之前，先验证所有权
func (f *miniFixture) finishNative(w http.ResponseWriter, r *http.Request, body map[string]any) {
	verifier, _ := body["code_verifier"].(string)
	hash := sha256.Sum256([]byte(verifier))
	if len(body) != 3 || body["request_handle"] != strings.Repeat("h", 43) || !validSessionToken(verifier) ||
		base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge {
		f.t.Error("native proof mismatch")
	}
	if r.URL.Path == "/native/v1/cancel" {
		if f.cancelFail {
			w.WriteHeader(503)
			f.encode(w, map[string]string{"error": "temporarily_unavailable"})
			return
		}
		f.encode(w, map[string]string{"status": "denied"})
		return
	}
	f.encode(w, map[string]any{
		"status": f.result, "state": f.state, "redirect_uri": "http://localhost:4000/callback", "expires_in": 60, "code": "one-use-code",
	})
}
