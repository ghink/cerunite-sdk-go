package oidc

import (
	"context"
	"errors"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestRefreshVerificationRevocationRetry 在确认清理之前，保留最新的凭据
func TestRefreshVerificationRevocationRetry(t *testing.T) {
	fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
	pending := fixture.pending(t)
	fixture.failRevocation.Store(true)
	err := pending.Revoke(context.Background())
	var retry *RefreshVerificationError

	if !errors.As(err, &retry) || !errors.Is(err, context.DeadlineExceeded) || IsRefreshRetryable(err) {
		t.Fatal("failed revocation lost its retry handle or cause", err)
	}

	if _, err = pending.Retry(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
		t.Fatal("cleanup allowed verification to publish", err)
	}

	fixture.failRevocation.Store(false)

	if err = retry.Revoke(context.Background()); err != nil {
		t.Fatal(err)
	}

	if err = pending.Revoke(context.Background()); err != nil {
		t.Fatal("confirmed revocation was not idempotent", err)
	}

	if len(fixture.revocations) != 2 {
		t.Fatal("revocation retry did not stop after confirmation")
	}

	for _, credential := range fixture.revocations {
		if credential != "latest-refresh-secret" {
			t.Fatal("cleanup used a superseded credential")
		}
	}

	if fixture.issuer.tokenCalls.Load() != 1 {
		t.Fatal("cleanup replayed refresh")
	}
}

// TestRefreshVerificationEndingPreventsPublication 阻止并发恢复，并尊重清理操作的所有权
func TestRefreshVerificationEndingPreventsPublication(t *testing.T) {
	for _, ending := range []string{"forget", "revoke"} {
		t.Run(ending, func(t *testing.T) {
			fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
			pending := fixture.pending(t)
			fixture.recoverKeys()
			fixture.entered, fixture.release = make(chan struct{}), make(chan struct{})
			finished := make(chan error, 1)
			go func() {
				result, err := pending.Retry(context.Background())

				if result != nil {
					t.Error("ended recovery published credentials")
				}

				finished <- err
			}()
			<-fixture.entered

			if _, err := pending.Retry(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryBusy) {
				t.Error("concurrent recovery was not rejected", err)
			}

			// 在验证过程中，恢复结束会生效，否则验证无法发布
			if ending == "forget" {
				pending.Forget()
			} else if err := pending.Revoke(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryBusy) {
				t.Error("concurrent revocation failed to reserve cleanup", err)
			}

			close(fixture.release)

			if err := <-finished; !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
				t.Fatal("ended recovery remained publishable", err)
			}

			if ending == "revoke" {
				if err := pending.Revoke(context.Background()); err != nil {
					t.Fatal(err)
				}

				if len(fixture.revocations) != 1 || fixture.revocations[0] != "latest-refresh-secret" {
					t.Fatal("latest cleanup was lost")
				}
			} else if err := pending.Revoke(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
				t.Fatal("forgotten recovery retained credentials", err)
			}

			if fixture.issuer.tokenCalls.Load() != 1 {
				t.Fatal("ending recovery replayed refresh")
			}
		})
	}
}

// TestRefreshVerificationCancellationRetainsRecovery 在重试调用者取消时保留响应
func TestRefreshVerificationCancellationRetainsRecovery(t *testing.T) {
	fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
	pending := fixture.pending(t)
	fixture.recoverKeys()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := pending.Retry(ctx)
	var retry *RefreshVerificationError

	if result != nil || !errors.Is(err, context.Canceled) || !errors.As(err, &retry) {
		t.Fatal("cancelled verification lost the response", err)
	}

	result, err = retry.Retry(context.Background())

	if err != nil || result == nil || fixture.issuer.tokenCalls.Load() != 1 {
		t.Fatal("cancelled verification could not recover without exchange", err)
	}
}
