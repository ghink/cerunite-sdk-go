package oidc

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestRefreshPreparesSigningKeysBeforeExchange 在不使用凭据的情况下拒绝密钥失败
func TestRefreshPreparesSigningKeysBeforeExchange(t *testing.T) {
	for _, warm := range []bool{false, true} {
		name := "cold cache"
		if warm {
			name = "expired cache"
		}
		t.Run(name, func(t *testing.T) {
			fixture := newIssuerFixture(t)
			if warm {
				if _, err := fixture.client.VerifyIDTokenWithoutNonce(context.Background(), fixture.sign(fixture.baseClaims()), "access-secret"); err != nil {
					t.Fatal(err)
				}
				fixture.client.signing.keysExpire = time.Time{}
			}

			fixture.client.http.Transport = refreshFailureTransport{path: "/keys"}
			for range 2 {
				_, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid")
				if fixture.tokenCalls.Load() != 0 {
					t.Fatal("refresh credential consumed before signing keys became available")
				}
				if !IsRefreshRetryable(err) || !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal("key preparation lost its retryable dependency failure", err)
				}
			}

			fixture.client.http.Transport = http.DefaultTransport
			fixture.expireKeyBackoff()
			tokens, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid")
			if err != nil || tokens.Tokens.RefreshToken != "rotated-refresh-secret" || fixture.tokenCalls.Load() != 1 {
				t.Fatal("refresh did not recover once signing keys became available", err)
			}
		})
	}
}

// TestRefreshUsesCurrentSigningKeys 保持有效的缓存验证，不受签发方中断的影响
func TestRefreshUsesCurrentSigningKeys(t *testing.T) {
	fixture := newIssuerFixture(t)
	if _, err := fixture.client.VerifyIDTokenWithoutNonce(context.Background(), fixture.sign(fixture.baseClaims()), "access-secret"); err != nil {
		t.Fatal(err)
	}

	fixture.client.http.Transport = refreshFailureTransport{path: "/keys"}
	if _, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid"); err != nil {
		t.Fatal("valid cached keys did not permit refresh", err)
	}
	if fixture.keyCalls.Load() != 1 || fixture.tokenCalls.Load() != 1 {
		t.Fatal("refresh fetched current keys again")
	}
}

// TestRefreshRejectsInvalidSigningKeysBeforeExchange 在密钥元数据损坏后仍然保留凭据
func TestRefreshRejectsInvalidSigningKeysBeforeExchange(t *testing.T) {
	fixture := newIssuerFixture(t)
	fixture.client.http.Transport = failingRefreshTransport(http.DefaultTransport, refreshRecoveryCase{
		path: "/keys", status: 200, body: `{"keys":[]}`,
	})
	_, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid")
	if !IsRefreshRetryable(err) || !errors.Is(err, sdkerrors.ErrInvalidJWKS) || fixture.tokenCalls.Load() != 0 {
		t.Fatal("invalid issuer key metadata reached the token exchange", err)
	}
}

// TestRefreshPreparationSharesLoadsAndHonoursCancellation 在不消耗已取消调用者的凭证的情况下，保留共享的检索结果
func TestRefreshPreparationSharesLoadsAndHonoursCancellation(t *testing.T) {
	fixture := newIssuerFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var requests atomic.Int32

	fixture.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/keys" {
			if requests.Add(1) == 1 {
				close(entered)
			}
			<-release
		}
		return http.DefaultTransport.RoundTrip(r)
	})

	first := make(chan error, 1)
	go func() {
		_, err := fixture.client.Refresh(context.Background(), "first-refresh", "user-uid")
		first <- err
	}()

	defer func() {
		close(release)
		if err := <-first; err != nil {
			t.Error("shared refresh failed after another caller cancelled", err)
		}
	}()
	<-entered

	// 在共享签名密钥请求仍然有效的情况下取消一个 waiter
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := fixture.client.Refresh(ctx, "second-refresh", "user-uid")
	if !IsRefreshRetryable(err) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("preparation cancellation lost its retryable cause", err)
	}
	if fixture.tokenCalls.Load() != 0 {
		t.Fatal("a refresh credential was consumed before signing keys arrived")
	}
	if requests.Load() != 1 {
		t.Fatal("preparation started another signing-key request for the waiter")
	}
	if _, err := fixture.client.Discover(context.Background()); err != nil {
		t.Fatal("key preparation blocked cached discovery", err)
	}
}
