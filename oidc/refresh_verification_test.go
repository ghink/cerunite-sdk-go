package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestRefreshVerificationRecovery 保留已颁发的凭据，保持原始访问截止日期
func TestRefreshVerificationRecovery(t *testing.T) {
	fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
	before := time.Now()
	pending := fixture.pending(t)
	after := time.Now()
	var transport *url.Error
	var detail *sdkerrors.ContextError

	if IsRefreshRetryable(pending) || !errors.Is(pending, context.DeadlineExceeded) ||
		!errors.Is(pending, sdkerrors.ErrIssuerRequestFailed) || !errors.As(pending, &transport) ||
		!errors.As(pending, &detail) || detail.Operation != "refresh_verification" {
		t.Fatal("post-exchange failure lost its classification or cause")
	}

	diagnostic, err := json.Marshal(pending)

	if err != nil {
		t.Fatal(err)
	}

	formatted := fmt.Sprintf("%v %+v %#v %v %#v %s", pending, pending, pending, *pending, *pending, diagnostic)

	for _, secret := range []string{"original-refresh-secret", "latest-refresh-secret", "access-secret", fixture.tokens.IDToken} {
		if strings.Contains(formatted, secret) {
			t.Fatal("verification diagnostic disclosed credentials")
		}
	}

	// 在签发方的验证依赖恢复后，仅重试保留的响应
	if _, err = pending.Retry(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("immediate retry bypassed the original failure throttle", err)
	}

	if fixture.keyRequests.Load() != 1 {
		t.Fatal("immediate retry repeated the signing-key request")
	}
	fixture.recoverKeys()
	result, err := pending.Retry(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if result.Tokens.RefreshToken != "latest-refresh-secret" || result.Claims == nil || result.Claims.Subject != "user-uid" {
		t.Fatal("verified recovery lost the rotated credential or claims")
	}

	if result.ExpiresAt.Before(before.Add(600*time.Second)) || result.ExpiresAt.After(after.Add(600*time.Second)) {
		t.Fatal("verification retry restarted the original access lifetime")
	}

	if fixture.issuer.tokenCalls.Load() != 1 || len(fixture.requests) != 1 || fixture.requests[0] != "original-refresh-secret" {
		t.Fatal("verification recovery replayed the consumed credential")
	}

	if _, err = pending.Retry(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
		t.Fatal("published recovery remained reusable", err)
	}

	if err = pending.Revoke(context.Background()); !errors.Is(err, sdkerrors.ErrTokenRecoveryClosed) {
		t.Fatal("published credential remained owned by recovery", err)
	}
}

// TestRefreshVerificationRejectsRetainedProof 在密钥恢复后保留所有原有的身份验证检查
func TestRefreshVerificationRejectsRetainedProof(t *testing.T) {
	for _, kind := range []string{"subject", "signature", "hash", "expiry"} {
		t.Run(kind, func(t *testing.T) {
			fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
			claims := fixture.issuer.baseClaims()

			switch kind {
			case "subject":
				claims["sub"] = "different-account"
			case "hash":
				claims["at_hash"] = "different-access-proof"
			case "expiry":
				claims["iat"] = time.Now().Add(-10 * time.Minute).Unix()
				claims["exp"] = time.Now().Add(-2 * time.Minute).Unix()
			}

			fixture.tokens.IDToken = signRotatedRefresh(t, fixture.issuer, claims)

			if kind == "signature" {
				parts := strings.Split(fixture.tokens.IDToken, ".")
				parts[2] = strings.Repeat("A", len(parts[2]))
				fixture.tokens.IDToken = strings.Join(parts, ".")
			}

			pending := fixture.pending(t)

			// 后续的有效签发方响应不得替换已经使用的响应
			fixture.tokens.IDToken = signRotatedRefresh(t, fixture.issuer, fixture.issuer.baseClaims())
			fixture.recoverKeys()

			for attempt := 0; attempt < 2; attempt++ {
				result, err := pending.Retry(context.Background())
				var retained *RefreshVerificationError

				if result != nil || !errors.Is(err, sdkerrors.ErrInvalidToken) || !errors.As(err, &retained) {
					t.Fatal("invalid retained proof became a verified result", err)
				}
			}

			if fixture.issuer.tokenCalls.Load() != 1 {
				t.Fatal("invalid proof caused another exchange")
			}

			if err := pending.Revoke(context.Background()); err != nil {
				t.Fatal(err)
			}

			if len(fixture.revocations) != 1 || fixture.revocations[0] != "latest-refresh-secret" {
				t.Fatal("invalid proof lost its latest revocation credential")
			}
		})
	}
}

// TestRefreshResultOptionalIdentity 验证刷新响应省略身份或刷新字段时沿用原值，只使用已验证的身份声明
func TestRefreshResultOptionalIdentity(t *testing.T) {
	fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
	fixture.tokens.IDToken = ""
	fixture.tokens.RefreshToken = ""
	before := time.Now()
	result, err := fixture.issuer.client.Refresh(context.Background(), "original-refresh-secret", "user-uid")

	if err != nil {
		t.Fatal(err)
	}

	if result.Claims != nil || result.Tokens.RefreshToken != "original-refresh-secret" || result.ExpiresAt.Before(before.Add(600*time.Second)) {
		t.Fatal("omitted refresh fields changed their documented meaning")
	}
}

// TestMalformedRotationRetainsDecodedCredentials 在解码失败后撤销返回的凭据
func TestMalformedRotationRetainsDecodedCredentials(t *testing.T) {
	fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
	fixture.response = map[string]any{"expires_in": "invalid", "refresh_token": "returned"}
	pending := fixture.pending(t)
	if !errors.Is(pending, sdkerrors.ErrInvalidIssuerJSON) {
		t.Fatal("decoding failure lost its category")
	}
	if _, err := pending.Retry(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidTokenResponse) {
		t.Fatal("malformed credentials became usable", err)
	}
	if err := pending.Revoke(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(fixture.revocations) != 1 || fixture.revocations[0] != "returned" {
		t.Fatal("decoded refresh credential lost")
	}
}

// TestIncompleteRotatedResponsesRetainCleanup 仅撤销新颁发的凭据，不用于其他用途
func TestIncompleteRotatedResponsesRetainCleanup(t *testing.T) {
	for _, reply := range []TokenSet{
		{AccessToken: "access", RefreshToken: "rotated", TokenType: "Bearer", ExpiresIn: 1<<63 - 1},
		{AccessToken: "access", RefreshToken: "rotated", TokenType: "Bearer"},
		{AccessToken: "access", RefreshToken: "rotated", TokenType: "other", ExpiresIn: 60},
		{RefreshToken: "rotated", TokenType: "Bearer", ExpiresIn: 60},
		{AccessToken: "access", TokenType: "Bearer"},
	} {
		fixture := newRefreshVerificationFixture(t, newIssuerFixture(t))
		fixture.tokens = reply
		pending := fixture.pending(t)

		if !errors.Is(pending, sdkerrors.ErrInvalidTokenResponse) {
			t.Fatal("incomplete response was accepted")
		}
		if _, err := pending.Retry(context.Background()); !errors.Is(err, sdkerrors.ErrInvalidTokenResponse) {
			t.Fatal("retry published incomplete credentials", err)
		}

		if err := pending.Revoke(context.Background()); err != nil {
			t.Fatal(err)
		}

		if err := pending.Revoke(context.Background()); err != nil {
			t.Fatal(err)
		}
		expected := reply.RefreshToken
		if expected == "" {
			expected = reply.AccessToken
		}
		if len(fixture.revocations) != 1 || fixture.revocations[0] != expected {
			t.Fatal("cleanup lost the issued credential")
		}
	}
}
