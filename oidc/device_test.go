package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

type deviceRoundTrip func(*http.Request) (*http.Response, error)

// RoundTrip 提供配置的隔离 HTTP 传输响应
func (f deviceRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type deviceFixture struct {
	*issuerFixture
	response  map[string]any
	pollError string
	malformed bool
	polls     atomic.Int32
}

// newDeviceFixture 创建独立设备的授权签发方
func newDeviceFixture(t *testing.T) *deviceFixture {
	f := &deviceFixture{issuerFixture: newIssuerFixture(t)}
	f.response = map[string]any{"device_code": strings.Repeat("A", 43), "user_code": "BCDF-GHJK", "verification_uri": "https://accounts.example/device",
		"verification_uri_complete": "https://accounts.example/device?user_code=BCDF-GHJK", "expires_in": 600, "interval": 5}

	transport := f.server.Client().Transport
	rt := deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		// 构建具有选定状态的签发方响应
		reply := func(status int, v any) *http.Response {
			b, _ := json.Marshal(v)
			return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(string(b)))}
		}

		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("device request inherited cookie/client secret")
		}

		if r.URL.Path == "/.well-known/openid-configuration" {
			base := f.server.URL
			return reply(200, Discovery{
				Issuer:                      base,
				AuthorizationEndpoint:       fmt.Sprintf("%s/authorize", base),
				TokenEndpoint:               fmt.Sprintf("%s/oauth/token", base),
				UserInfoEndpoint:            fmt.Sprintf("%s/userinfo", base),
				JWKSURI:                     fmt.Sprintf("%s/keys", base),
				DeviceAuthorizationEndpoint: fmt.Sprintf("%s/device_authorization", base),
			}), nil
		}

		if r.URL.Path == "/device_authorization" {
			if r.Method != "POST" || r.ParseForm() != nil || r.PostForm.Get("client_id") != "server-client" ||
				r.PostForm.Get("scope") != "openid profile offline_access" {
				t.Error("invalid device request")
			}
			return reply(200, f.response), nil
		}

		if r.URL.Path == "/oauth/token" {
			f.polls.Add(1)
			if r.ParseForm() != nil || r.PostForm.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" ||
				r.PostForm.Get("device_code") != strings.Repeat("A", 43) {
				t.Error("device proof mismatch")
			}
			if f.pollError != "" {
				return reply(400, map[string]string{"error": f.pollError, "error_description": "private-value"}), nil
			}
			if f.malformed {
				return reply(200, map[string]any{"access_token": "private-value", "token_type": "Bearer", "expires_in": 600}), nil
			}
		}

		if r.GetBody != nil {
			r.Body, _ = r.GetBody()
		}
		return transport.RoundTrip(r)
	})

	var err error
	f.client, err = New(Config{Issuer: f.server.URL, ClientID: "server-client", AccountOrigin: "https://accounts.example", AllowLocalHTTP: true,
		HTTPClient: &http.Client{Transport: rt}})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// begin 启动测试数据应用的登录流程
func (f *deviceFixture) begin() *DeviceLogin {
	f.t.Helper()
	flow, err := f.client.BeginDeviceLogin(context.Background(), []string{"openid", "profile", "offline_access"})
	if err != nil {
		f.t.Fatal(err)
	}
	return flow
}

// deviceReady 返回已批准的测试数据设备授权信息
func deviceReady(flow *DeviceLogin) {
	flow.mu.Lock()
	defer flow.mu.Unlock()
	flow.info.NextPollAt = time.Now().Add(-time.Second)
}

// TestDeviceLoginLifecycle 验证设备登录生命周期
func TestDeviceLoginLifecycle(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	if flow.Info().UserCode != "BCDF-GHJK" || flow.Info().PollInterval != 5*time.Second {
		t.Fatal("display metadata changed")
	}
	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrDevicePending) || f.polls.Load() != 0 {
		t.Fatal("early local poll sent credentials")
	}

	// 在签发方要求调用者持续轮询时，保留设备码
	for _, code := range []string{"authorization_pending", "slow_down"} {
		f.pollError = code
		deviceReady(flow)
		if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrDevicePending) {
			t.Fatal(err)
		}
	}
	if flow.Info().PollInterval != 10*time.Second || time.Until(flow.Info().NextPollAt) < 9*time.Second {
		t.Fatal("slow_down did not persist interval")
	}

	// 只允许一次并发的轮询来完成交换
	f.pollError = ""
	deviceReady(flow)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := flow.Poll(context.Background())
			if err == nil && (result.Claims.Subject != "user-uid" || result.Tokens.RefreshToken == "") {
				err = errors.New("invalid verified identity")
			}
			results <- err
		}()
	}
	wg.Wait()

	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		} else if !errors.Is(err, sdkerrors.ErrInvalidDeviceLogin) {
			t.Fatal(err)
		}
	}
	if wins != 1 || f.polls.Load() != 3 || flow.code != "" {
		t.Fatal("exchange was not once-only")
	}
}

// TestDeviceLoginTrustAndExpiry 验证设备的登录信任和有效期
func TestDeviceLoginTrustAndExpiry(t *testing.T) {
	f := newDeviceFixture(t)
	for _, change := range []map[string]any{{"verification_uri": "https://evil.example/device"},
		{"verification_uri_complete": "https://accounts.example/device?user_code=BCDF-GHJK&user_code=BCDF-GHJK"},
		{"verification_uri_complete": "https://accounts.example/device?user_code=BCDF-GHJK#fragment"}, {"device_code": "short"},
		{"user_code": "OOOO-OOOO"}, {"expires_in": 1801}, {"interval": 0}} {
		original := map[string]any{}
		for k, v := range change {
			original[k] = f.response[k]
			f.response[k] = v
		}

		if _, err := f.client.BeginDeviceLogin(context.Background(), []string{"openid", "profile", "offline_access"}); !errors.Is(err,
			sdkerrors.ErrInvalidDeviceResponse) {
			t.Fatal("untrusted response accepted")
		}
		for k, v := range original {
			f.response[k] = v
		}
	}

	flow := f.begin()
	flow.info.ExpiresAt = time.Now().Add(-time.Second)
	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidDeviceLogin) || flow.code != "" {
		t.Fatal("expired credential retained")
	}
	flow = f.begin()
	flow.Forget()
	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidDeviceLogin) {
		t.Fatal("forgotten flow reused")
	}

	f.client.config.ClientSecret = "forbidden"
	if _, err := f.client.BeginDeviceLogin(context.Background(), []string{"openid"}); !errors.Is(err, sdkerrors.ErrInvalidDeviceConfig) {
		t.Fatal("confidential client accepted")
	}
}

// TestDeviceLoginTerminalAndCancellation 验证设备登录终端和取消功能
func TestDeviceLoginTerminalAndCancellation(t *testing.T) {
	f := newDeviceFixture(t)
	for _, code := range []string{"access_denied", "expired_token", "untrusted-private-value"} {
		flow := f.begin()
		deviceReady(flow)
		f.pollError = code
		_, err := flow.Poll(context.Background())
		if err == nil || strings.Contains(err.Error(), "private-value") || flow.code != "" {
			t.Fatal("terminal error leaked or retained credential")
		}
	}

	f.pollError = ""
	f.malformed = true
	flow := f.begin()
	deviceReady(flow)
	if _, err := flow.Poll(context.Background()); err == nil || flow.code != "" {
		t.Fatal("invalid ID token accepted or credential retained")
	}

	flow = f.begin()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := flow.Wait(ctx); !errors.Is(err, context.Canceled) || flow.closed {
		t.Fatal("cancelled timer wait consumed login")
	}
}

// TestDeviceDiscoveryOrigin 验证设备发现来源
func TestDeviceDiscoveryOrigin(t *testing.T) {
	f := newDeviceFixture(t)
	original := f.client.http.Transport
	f.client.http.Transport = deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/.well-known/openid-configuration" {
			base := f.server.URL
			b, _ := json.Marshal(Discovery{
				Issuer:                      base,
				AuthorizationEndpoint:       fmt.Sprintf("%s/authorize", base),
				TokenEndpoint:               fmt.Sprintf("%s/oauth/token", base),
				UserInfoEndpoint:            fmt.Sprintf("%s/userinfo", base),
				JWKSURI:                     fmt.Sprintf("%s/keys", base),
				DeviceAuthorizationEndpoint: "https://untrusted.example/device_authorization",
			})
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
		}

		t.Error("credentials sent after untrusted discovery endpoint")
		return original.RoundTrip(r)
	})
	if _, err := f.client.BeginDeviceLogin(context.Background(), []string{"openid", "profile", "offline_access"}); err == nil {
		t.Fatal("cross-origin device endpoint accepted")
	}
}
