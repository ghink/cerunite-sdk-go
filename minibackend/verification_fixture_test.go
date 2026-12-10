package minibackend

import (
	"context"
	"encoding/json"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// refreshVerificationFixture 在颁发新的刷新凭据后，才轮换签名密钥
type refreshVerificationFixture struct {
	issuer         *issuerFixture
	tokens         oidc.TokenSet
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
	fixture.tokens = oidc.TokenSet{
		AccessToken: "access-secret", RefreshToken: "latest-refresh-secret", TokenType: "Bearer", ExpiresIn: 600,
		IDToken: issuer.sign("rotated", issuer.baseClaims()),
	}
	issuer.transport.next = businessRoundTrip(fixture.roundTrip)
	// 等待缓存的限流间隔结束后再次调用公开接口
	time.Sleep(10100 * time.Millisecond)
	return fixture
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

	return refreshVerificationResponse(r, 200, map[string]any{"keys": []any{f.issuer.publicKey("rotated")}}), nil
}

// recoverKeys 在公共签名密钥重试间隔后允许检索
func (f *refreshVerificationFixture) recoverKeys() {
	f.available.Store(true)
	time.Sleep(10100 * time.Millisecond)
}
