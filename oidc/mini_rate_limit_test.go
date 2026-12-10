package oidc

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestMiniDiscoveryRecovery 在交换端点可用之前，保留一个准备好的结果
func TestMiniDiscoveryRecovery(t *testing.T) {
	f := newMiniFixture(t)
	flow := f.begin()
	f.result = "complete"
	original := http.DefaultTransport
	outage := refreshRecoveryCase{path: "/.well-known/openid-configuration", status: 503}
	f.client.http.Transport = failingRefreshTransport(original, outage)
	_, err := flow.Poll(context.Background())
	var rejected *sdkerrors.IssuerMetadataError
	if !errors.As(err, &rejected) || rejected.Status != 503 || flow.Closed() || f.resultCalls.Load() != 0 || f.tokenCalls.Load() != 0 {
		t.Fatal("discovery outage consumed a native result", err)
	}

	f.client.http.Transport = original
	flow.info.NextPollAt = time.Time{}
	result, err := flow.Poll(context.Background())
	if err != nil || result == nil || result.Claims.Nonce != f.nonce || f.resultCalls.Load() != 1 || f.tokenCalls.Load() != 1 {
		t.Fatal("native login did not recover on the same transaction", err)
	}
}

// TestMiniPollingHonoursLocalDelay 检查待处理的投票数据在本地已合并，无需消耗流程资源
func TestMiniPollingHonoursLocalDelay(t *testing.T) {
	fixture := newMiniFixture(t)
	flow := fixture.begin()
	for range 5 {
		result, err := flow.Poll(context.Background())
		if result != nil || !errors.Is(err, sdkerrors.ErrDevicePending) {
			t.Fatal("pending poll changed flow state", err)
		}
	}
	if fixture.resultCalls.Load() != 1 || flow.closed || !flow.Info().NextPollAt.After(time.Now()) {
		t.Fatal("pending calls bypassed the local interval")
	}
}

// TestMiniRateLimitRetainsFlowAndCause 检查重试延迟，以及安全配额错误在原生边界之外是否仍然有效
func TestMiniRateLimitRetainsFlowAndCause(t *testing.T) {
	fixture := newMiniFixture(t)
	flow := fixture.begin()
	original := fixture.native
	calls := 0
	fixture.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(429)
		w.Write([]byte(`{"code":429,"msg":"private response"}`))
	})

	_, err := flow.Poll(context.Background())
	var limited *sdkerrors.RateLimitError
	var protocol *NativeError
	if !errors.Is(err, sdkerrors.ErrRateLimited) || !errors.As(err, &limited) || limited.RetryAfter != 7*time.Second ||
		!errors.As(err, &protocol) || protocol.Status != 429 {
		t.Fatal("quota failure lost delay or cause", err)
	}
	_, err = flow.Poll(context.Background())
	if calls != 1 || !errors.Is(err, sdkerrors.ErrRateLimited) || flow.closed {
		t.Fatal("quota retry reached the issuer early", err)
	}
	fixture.native = original
	fixture.result = "complete"
	flow.info.NextPollAt = time.Time{}
	if result, err := flow.Poll(context.Background()); err != nil || result == nil {
		t.Fatal("flow could not recover after quota reset", err)
	}
}
