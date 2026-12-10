package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// refreshVerificationFixture 在颁发新的刷新凭据后，才轮换签名密钥
type refreshVerificationFixture struct {
	issuer         *issuerFixture
	tokens         TokenSet
	response       any
	available      atomic.Bool
	exchanged      atomic.Bool
	keyRequests    atomic.Int32
	failRevocation atomic.Bool
	mu             sync.Mutex
	requests       []string
	revocations    []string
	entered        chan struct{}
	release        chan struct{}
	once           sync.Once
}

// newRefreshVerificationFixture 安装受控的交易所后验证失败
func newRefreshVerificationFixture(t *testing.T, issuer *issuerFixture) *refreshVerificationFixture {
	t.Helper()
	fixture := &refreshVerificationFixture{issuer: issuer}
	fixture.tokens = TokenSet{
		AccessToken: "access-secret", RefreshToken: "latest-refresh-secret", TokenType: "Bearer", ExpiresIn: 600,
		IDToken: signRotatedRefresh(t, issuer, issuer.baseClaims()),
	}
	issuer.client.http.Transport = businessRoundTrip(fixture.roundTrip)
	return fixture
}

// signRotatedRefresh 使用新发布的密钥标识符来验证签发方的声明
func signRotatedRefresh(t *testing.T, issuer *issuerFixture, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "rotated", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	message := strings.Join([]string{base64.RawURLEncoding.EncodeToString(header), base64.RawURLEncoding.EncodeToString(payload)}, ".")
	hash := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, issuer.key, crypto.SHA256, hash[:])

	if err != nil {
		t.Fatal(err)
	}

	return strings.Join([]string{message, base64.RawURLEncoding.EncodeToString(signature)}, ".")
}

// refreshVerificationResponse 生成独立的 JSON 传输响应
func refreshVerificationResponse(r *http.Request, status int, value any) *http.Response {
	body, _ := json.Marshal(value)
	return &http.Response{StatusCode: status, Header: make(http.Header), Request: r, Body: io.NopCloser(strings.NewReader(string(body)))}
}

// roundTrip 在控制签名密钥可用性的同时，记录交换和清理操作
func (f *refreshVerificationFixture) roundTrip(r *http.Request) (*http.Response, error) {
	switch r.URL.Path {
	case "/oauth/token":
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		if r.Form.Get("grant_type") != "refresh_token" {
			f.issuer.t.Error("recovery attempted a different grant")
		}
		f.mu.Lock()
		f.requests = append(f.requests, r.Form.Get("refresh_token"))
		f.mu.Unlock()
		f.issuer.tokenCalls.Add(1)
		f.exchanged.Store(true)
		f.ageKeys()
		if f.response != nil {
			return refreshVerificationResponse(r, 200, f.response), nil
		}
		return refreshVerificationResponse(r, 200, f.tokens), nil

	case "/keys":
		if f.exchanged.Load() {
			return f.signingKeys(r)
		}

	case "/revoke":
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		f.mu.Lock()
		f.revocations = append(f.revocations, r.Form.Get("token"))
		f.mu.Unlock()
		if f.failRevocation.Load() {
			return nil, context.DeadlineExceeded
		}
		return refreshVerificationResponse(r, 200, nil), nil
	}

	return http.DefaultTransport.RoundTrip(r)
}

// signingKeys 在公布旋转的签名密钥之前，阻止或拒绝检索
func (f *refreshVerificationFixture) signingKeys(r *http.Request) (*http.Response, error) {
	f.keyRequests.Add(1)
	if !f.available.Load() {
		return nil, context.DeadlineExceeded
	}

	if f.entered != nil {
		f.once.Do(func() { close(f.entered) })

		select {
		case <-f.release:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	}

	key := f.issuer.key
	return refreshVerificationResponse(r, 200, map[string]any{"keys": []any{map[string]any{
		"kty": "RSA", "kid": "rotated", "alg": "RS256", "use": "sig",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}}}), nil
}

// ageKeys 将测试数据推进到共享密钥获取失败的限流阈值之外
func (f *refreshVerificationFixture) ageKeys() {
	f.issuer.client.mu.Lock()
	defer f.issuer.client.mu.Unlock()
	f.issuer.expireKeyBackoff()
}

// recoverKeys 允许新的签名密钥请求，无需等待限流机制完成
func (f *refreshVerificationFixture) recoverKeys() {
	f.available.Store(true)
	f.ageKeys()
}

// pending 启动一次刷新操作，并且需要不透明的验证恢复失败
func (f *refreshVerificationFixture) pending(t *testing.T) *RefreshVerificationError {
	t.Helper()
	result, err := f.issuer.client.Refresh(context.Background(), "original-refresh-secret", "user-uid")
	pending, ok := err.(*RefreshVerificationError)

	if result != nil || !ok {
		t.Fatal("issued response was not retained for verification", err)
	}

	return pending
}
