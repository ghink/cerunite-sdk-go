package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestBrowserLoginVerificationRecovery 保留已发布的响应和浏览器随机数，用于两个回调入口点
func TestBrowserLoginVerificationRecovery(t *testing.T) {
	for _, input := range []string{"url", "query"} {
		t.Run(input, func(t *testing.T) {
			f := newIssuerFixture(t)
			binding := strings.Repeat("browser-session", 4)
			callback := f.begin(binding)
			address, err := url.Parse(callback)
			if err != nil {
				t.Fatal(err)
			}
			// 通过选定的回调方式完成相同的绑定登录
			complete := func(ctx context.Context) (*LoginResult, error) {
				if input == "query" {
					return f.client.CompleteLoginQuery(ctx, address.Query(), binding)
				}
				return f.client.CompleteLogin(ctx, callback, binding)
			}
			assertLoginRecovery(t, f, complete, sdkerrors.ErrInvalidCallback)
		})
	}
}

// TestBrowserLoginRecoveryChecksNonce 拒绝与不同事务相关的签名登录响应
func TestBrowserLoginRecoveryChecksNonce(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	binding := strings.Repeat("browser-session", 4)
	callback := f.begin(binding)
	f.nonce = fmt.Sprintf("%s-different", f.nonce)
	result, err := f.client.CompleteLogin(ctx, callback, binding)
	var recovery *TokenVerificationError
	if result != nil || !errors.As(err, &recovery) || !errors.Is(err, sdkerrors.ErrInvalidToken) {
		t.Fatal("browser login accepted a mismatched nonce", err)
	}
	if verified, err := recovery.Retry(ctx); verified != nil || !errors.Is(err, sdkerrors.ErrInvalidToken) || f.tokenCalls.Load() != 1 {
		t.Fatal("verification retry lost its nonce binding", err)
	}
}

// TestDeviceVerificationRecovery 在临时密钥失败后，保留已颁发的设备响应
func TestDeviceVerificationRecovery(t *testing.T) {
	f := newDeviceFixture(t)
	flow := f.begin()
	deviceReady(flow)
	assertLoginRecovery(t, f.issuerFixture, flow.Poll, sdkerrors.ErrInvalidDeviceLogin)
}

// TestMiniVerificationRecovery 在代码交换后保留原始本地 nonce
func TestMiniVerificationRecovery(t *testing.T) {
	f := newMiniFixture(t)
	flow := f.begin()
	f.result = "complete"
	assertLoginRecovery(t, f.issuerFixture, flow.Poll, sdkerrors.ErrInvalidMiniLogin)
}

// assertLoginRecovery 验证原始发布的响应，避免重复交换信息
func assertLoginRecovery(t *testing.T, f *issuerFixture, poll func(context.Context) (*LoginResult, error), closed error) {
	t.Helper()
	ctx := context.Background()
	transport := f.client.http.Transport
	if transport == nil {
		transport = f.server.Client().Transport
	}
	f.client.http.Transport = failingRefreshTransport(transport, refreshRecoveryCase{path: "/keys"})
	before := time.Now()
	result, err := poll(ctx)
	var recovery *TokenVerificationError
	if result != nil || !errors.As(err, &recovery) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("issued login did not retain its verification failure", err)
	}
	if _, err = poll(ctx); !errors.Is(err, closed) {
		t.Fatal("completed login could exchange again", err)
	}

	// 超过失败的密钥加载冷却时间，并验证原始令牌
	f.client.http.Transport = transport
	f.expireKeyBackoff()
	verified, err := recovery.Retry(ctx)
	if err != nil || verified == nil || verified.Claims == nil || verified.Claims.Subject != "user-uid" ||
		verified.Claims.Nonce != f.nonce || f.tokenCalls.Load() != 1 {
		t.Fatal("verification retry did not preserve the issued identity", err)
	}
	if verified.ExpiresAt.Before(before.Add(10*time.Minute)) || verified.ExpiresAt.After(time.Now().Add(10*time.Minute)) {
		t.Fatal("verification retry changed the original access deadline")
	}
	if _, err = recovery.Retry(ctx); !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
		t.Fatal("verified response could be published twice", err)
	}
}
