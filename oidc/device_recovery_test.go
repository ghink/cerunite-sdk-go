package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestDevicePollingRecoversFromTransientFailures 保留凭据并在重试前先暂停操作
func TestDevicePollingRecoversFromTransientFailures(t *testing.T) {
	cases := []refreshRecoveryCase{
		{name: "discovery timeout", path: "/.well-known/openid-configuration"},
		{name: "discovery unavailable", path: "/.well-known/openid-configuration", status: 503},
		{name: "poll timeout", path: "/oauth/token"},
		{name: "poll throttled", path: "/oauth/token", status: 429, body: `{"error":"temporarily_unavailable"}`},
		{name: "poll unavailable", path: "/oauth/token", status: 503, body: `{"error":"temporarily_unavailable"}`},
	}

	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			f := newDeviceFixture(t)
			flow := f.begin()
			original := f.client.http.Transport
			if scenario.path == "/.well-known/openid-configuration" {
				f.client.discovery = nil
			}
			f.client.http.Transport = failingRefreshTransport(original, scenario)

			// 验证临时错误是否持续存在，保留凭据并延长轮询间隔
			deviceReady(flow)
			_, err := flow.Poll(context.Background())
			if !errors.Is(err, sdkerrors.ErrDevicePending) || flow.closed || flow.code == "" {
				t.Fatal("transient failure consumed the device credential", err)
			}
			if flow.Info().PollInterval != 10*time.Second || time.Until(flow.Info().NextPollAt) < 9*time.Second {
				t.Fatal("transient failure did not increase the polling interval")
			}

			if scenario.status == 0 && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("transport cause lost", err)
			}
			if scenario.path == "/.well-known/openid-configuration" && scenario.status != 0 {
				var rejected *sdkerrors.IssuerMetadataError
				if !errors.As(err, &rejected) || rejected.Status != scenario.status {
					t.Fatal("metadata status lost", err)
				}
			} else if scenario.status != 0 {
				var rejected *OAuthError
				if !errors.As(err, &rejected) || rejected.Status != scenario.status {
					t.Fatal("protocol status lost", err)
				}
			}

			f.client.http.Transport = original
			deviceReady(flow)
			result, err := flow.Poll(context.Background())
			if err != nil || result.Claims.Subject != "user-uid" || !flow.closed {
				t.Fatal("polling did not recover", err)
			}
		})
	}
}

// TestDeviceWaitStopsOnUntrustedDiscovery 在无需再次轮询的情况下返回发现失败信息
func TestDeviceWaitStopsOnUntrustedDiscovery(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	f.client.discovery = nil
	f.client.http.Transport = deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			t.Error("sent a device request without trusted discovery")
		}
		base := f.server.URL
		return refreshVerificationResponse(r, http.StatusOK, Discovery{
			Issuer: base, AuthorizationEndpoint: fmt.Sprintf("%s/authorize", base), TokenEndpoint: "https://untrusted.example/token",
			UserInfoEndpoint: fmt.Sprintf("%s/userinfo", base), JWKSURI: fmt.Sprintf("%s/keys", base),
		}), nil
	})
	deviceReady(flow)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := flow.Wait(ctx); !errors.Is(err, sdkerrors.ErrUntrustedEndpoint) || flow.code != "" {
		t.Fatal("untrusted discovery did not terminate the device flow", err)
	}
}

// TestDevicePollStopsOnCancelledDiscovery 保留正在进行的取消操作，使其成为最终状态
func TestDevicePollStopsOnCancelledDiscovery(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	f.client.discovery = nil
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.client.http.Transport = deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			t.Error("sent a device request after cancelling discovery")
		}
		cancel()
		return nil, context.Canceled
	})
	deviceReady(flow)
	if _, err := flow.Poll(ctx); !errors.Is(err, context.Canceled) || errors.Is(err, sdkerrors.ErrDevicePending) || flow.code != "" {
		t.Fatal("cancelled discovery did not terminate the device flow", err)
	}
}

// TestDevicePollingBackoffIsBounded 检查重复失败情况可以保留有效期，并限制轮询延迟
func TestDevicePollingBackoffIsBounded(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	expiry := flow.Info().ExpiresAt
	f.client.http.Transport = failingRefreshTransport(http.DefaultTransport, refreshRecoveryCase{path: "/oauth/token"})
	for range 8 {
		deviceReady(flow)
		if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrDevicePending) {
			t.Fatal(err)
		}
	}
	if flow.Info().PollInterval != time.Minute || !flow.Info().ExpiresAt.Equal(expiry) {
		t.Fatal("backoff extended expiry or exceeded its bound")
	}
	flow.info.ExpiresAt = time.Now().Add(-time.Second)
	if _, err := flow.Poll(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidDeviceLogin) || flow.code != "" {
		t.Fatal("expired device credential retained", err)
	}
}

// TestDeviceWaitCancelsIndependently 为原始调用者保留一个实时通信通道
func TestDeviceWaitCancelsIndependently(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	deviceReady(flow)
	entered, release := make(chan struct{}), make(chan struct{})
	original := f.client.http.Transport
	f.client.http.Transport = deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth/token" {
			close(entered)
			<-release
		}
		return original.RoundTrip(r)
	})
	first := make(chan error, 1)
	go func() { _, err := flow.Poll(context.Background()); first <- err }()
	<-entered

	// 等待交换，直到第二个调用者达到自己的截止时间
	second := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	go func() { _, err := flow.Wait(ctx); second <- err }()
	select {
	case err := <-second:
		if !errors.Is(err, context.DeadlineExceeded) {
			close(release)
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("waiting caller did not observe its deadline")
	}
	close(release)
	if err := <-first; err != nil || f.polls.Load() != 1 {
		t.Fatal("waiting caller interrupted the original exchange", err)
	}
}
