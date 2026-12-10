package sdk_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestNativeFailureConformance 验证公共 SDK 与真实的 HTTP 错误边界是否一致
func TestNativeFailureConformance(t *testing.T) {
	origin := os.Getenv("CERUNITE_TEST_NATIVE_ERROR_BASE_URL")

	if origin == "" {
		t.Skip("set CERUNITE_TEST_NATIVE_ERROR_BASE_URL for core native error conformance")
	}

	client, err := oidc.New(oidc.Config{Issuer: origin, ClientID: "native-error-fixture", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		key    string
		status int
	}{
		{"native_login_expired", 400},
		{"native_platform_login_rejected", 400},
		{"native_interaction_changed", 409},
		{"request_invalid", 400},
		{"access_forbidden", 403},
		{"rate_limited", 429},
		{"platform_unavailable", 503},
		{"service_unavailable", 503},

		{"contact_identifier_invalid", 400},
		{"verification_delivery_limited", 429},
		{"account_security_setup_required", 403},
		{"application_registration_unavailable", 403},
		{"association_account_changed", 409},
		{"association_account_exists", 409},
		{"contact_registration_unavailable", 403},
		{"platform_identity_linked", 409},
	}

	// 通过公共原生请求路径执行每个安全类别的测试
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			_, err := client.BeginMiniLogin(context.Background(), oidc.MiniLoginOptions{
				ConnectionID: "connection", PlatformCode: tc.key, RedirectURI: "http://localhost/callback",
			})
			var failure *oidc.NativeError

			if !errors.Is(err, sdkerrors.ErrNativeRejected) || errors.Is(err, sdkerrors.ErrOAuthRejected) ||
				!errors.As(err, &failure) || failure.Status != tc.status || failure.Code != tc.status || failure.ErrorKey != tc.key {
				t.Fatal("core native response lost its public recovery category", err)
			}

			if tc.status == 429 {
				var limited *sdkerrors.RateLimitError

				if !errors.As(err, &limited) || limited.RetryAfter != 9*time.Second {
					t.Fatal("core quota delay was lost", err)
				}
			}
		})
	}
}
