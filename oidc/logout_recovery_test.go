package oidc

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestBackchannelVerificationRecovery 在依赖失败的情况下，可以重试，直到验证恢复为止
func TestBackchannelVerificationRecovery(t *testing.T) {
	for _, endpoint := range []string{"/.well-known/openid-configuration", "/keys"} {
		for _, status := range []int{0, 408, 429, 503} {
			t.Run(strings.Join([]string{endpoint, http.StatusText(status)}, "/"), func(t *testing.T) {
				f := newIssuerFixture(t)
				token := f.signLogout(f.logoutClaims(), "logout+jwt")
				transport := f.server.Client().Transport
				unavailable := true
				calls := 0

				f.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
					if r.URL.Path == endpoint && unavailable {
						calls++
						if status == 0 {
							return nil, context.DeadlineExceeded
						}
						return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"error":"temporarily_unavailable"}`))}, nil
					}
					return transport.RoundTrip(r)
				})

				// 在不应用未验证的注销的情况下重试验证
				applied := 0
				handler := f.client.BackchannelLogoutHandler(func(context.Context, *LogoutEvent) error { applied++; return nil })
				for attempt := 0; attempt < 2; attempt++ {
					if code := logoutResponse(handler, token); code != 503 || applied != 0 {
						t.Fatalf("dependency failure returned %d and applied %d logouts", code, applied)
					}
				}
				if endpoint == "/keys" && calls != 1 {
					t.Fatal("key retrieval throttle was bypassed")
				}

				// 恢复失败的签发方依赖关系，并处理未处理的注销请求
				unavailable = false
				f.expireKeyBackoff()
				if code := logoutResponse(handler, token); code != 200 || applied != 1 {
					t.Fatalf("recovered verification returned %d and applied %d logouts", code, applied)
				}

				claims := f.logoutClaims()
				claims["aud"] = "other-client"
				if code := logoutResponse(handler, f.signLogout(claims, "logout+jwt")); code != 400 || applied != 1 {
					t.Fatal("invalid claims became retryable or terminated a session")
				}

				parts := strings.Split(token, ".")
				signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
				signature[0] ^= 1
				parts[2] = base64.RawURLEncoding.EncodeToString(signature)
				if code := logoutResponse(handler, strings.Join(parts, ".")); code != 400 || applied != 1 {
					t.Fatal("invalid signature became retryable or terminated a session")
				}
			})
		}
	}
}

// logoutResponse 向协议接收方传递一个已签名的令牌
func logoutResponse(handler http.Handler, token string) int {
	r := httptest.NewRequest(http.MethodPost, "/backchannel", strings.NewReader(url.Values{"logout_token": {token}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Code
}

// TestInterruptedIssuerResponse 保留可重试的类别，并在底层读取失败时进行处理
func TestInterruptedIssuerResponse(t *testing.T) {
	client, err := New(Config{Issuer: "https://issuer.example", ClientID: "client",
		HTTPClient: &http.Client{Transport: businessRoundTrip(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF))}, nil
		})}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Discover(context.Background())
	if !errors.Is(err, sdkerrors.ErrIssuerRequestFailed) || !errors.Is(err, io.ErrUnexpectedEOF) || !retryableLogoutVerification(err) {
		t.Fatal("interrupted issuer response lost its retryable cause")
	}
}

// TestBackchannelMetadataFailuresRemainRetryable 在签发方响应出现格式错误后仍能保持投递功能
func TestBackchannelMetadataFailuresRemainRetryable(t *testing.T) {
	for _, scenario := range []refreshRecoveryCase{
		{name: "maintenance page", path: "/.well-known/openid-configuration", status: 200, body: "<html>Maintenance</html>"},
		{name: "wrong issuer", path: "/.well-known/openid-configuration", status: 200, body: `{"issuer":"https://wrong.example"}`},
		{name: "oversized response", path: "/keys", status: 200, body: strings.Repeat(" ", (1<<20)+1)},
		{name: "empty keys", path: "/keys", status: 200, body: `{"keys":[]}`},
		{name: "unsupported keys", path: "/keys", status: 200, body: `{"keys":[{"kty":"EC","kid":"other"}]}`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f := newIssuerFixture(t)
			f.client.http.Transport = failingRefreshTransport(f.server.Client().Transport, scenario)

			// 检测未经验证就应用的任何终止操作
			applied := func(context.Context, *LogoutEvent) error {
				t.Error("event applied before issuer dependencies recovered")
				return nil
			}

			token := f.signLogout(f.logoutClaims(), "logout+jwt")
			if status := logoutResponse(f.client.BackchannelLogoutHandler(applied), token); status != http.StatusServiceUnavailable {
				t.Errorf("dependency failure returned status %d", status)
			}
		})
	}
}

// TestBackchannelWaitsForSigningKeyRotation 在刷新限流期间，标记一个未知密钥的可重试性
func TestBackchannelWaitsForSigningKeyRotation(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	claims := f.logoutClaims()
	if _, err := f.client.VerifyLogoutToken(ctx, f.signLogout(claims, "logout+jwt")); err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(f.signLogout(claims, "logout+jwt"), ".")
	parts[0] = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"pending-rotation","typ":"logout+jwt"}`))
	if status := logoutResponse(f.client.BackchannelLogoutHandler(nil), strings.Join(parts, ".")); status != http.StatusServiceUnavailable {
		t.Errorf("unknown key during throttle returned status %d", status)
	}
	if f.keyCalls.Load() != 1 {
		t.Fatal("key lookup bypassed the refresh throttle")
	}
}
