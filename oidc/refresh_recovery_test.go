package oidc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// refreshRecoveryCase 描述一个孤立的签发方故障及其消耗结果
type refreshRecoveryCase struct {
	name      string
	path      string
	status    int
	body      string
	retryable bool
}

// refreshRecoveryCases 明确拒绝和不确定的交换失败
func refreshRecoveryCases() []refreshRecoveryCase {
	return []refreshRecoveryCase{
		{name: "discovery interruption", path: "/.well-known/openid-configuration", retryable: true},
		{name: "discovery proxy refusal", path: "/.well-known/openid-configuration", status: 503, body: "<html>private issuer details</html>", retryable: true},
		{name: "temporary oauth refusal", path: "/oauth/token", status: 400, body: `{"error":"temporarily_unavailable"}`, retryable: true},
		{name: "temporary oauth limit", path: "/oauth/token", status: 429, body: `{"error":"temporarily_unavailable"}`, retryable: true},
		{name: "temporary oauth outage", path: "/oauth/token", status: 503, body: `{"error":"temporarily_unavailable"}`, retryable: true},
		{name: "non-json proxy outage", path: "/oauth/token", status: 503, body: "<html>private issuer details</html>"},
		{name: "non-json proxy limit", path: "/oauth/token", status: 429, body: "<html>private issuer details</html>"},
		{name: "malformed oauth refusal", path: "/oauth/token", status: 503, body: `{"error":"temporarily_unavailable"`},
		{name: "unclassified server failure", path: "/oauth/token", status: 500, body: `{"error":"server_error"}`},
		{name: "invalid refresh credential", path: "/oauth/token", status: 400, body: `{"error":"invalid_grant"}`},
		{name: "token response interruption", path: "/oauth/token"},
		{name: "signing keys preparation interruption", path: "/keys", retryable: true},
		{name: "signing keys preparation refusal", path: "/keys", status: 503, body: `{"error":"temporarily_unavailable"}`, retryable: true},
	}
}

// failingRefreshTransport 中断一个签发方的依赖关系并转发无关的请求
func failingRefreshTransport(original http.RoundTripper, scenario refreshRecoveryCase) http.RoundTripper {
	return businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != scenario.path {
			return original.RoundTrip(r)
		}

		if scenario.status == 0 {
			return nil, context.DeadlineExceeded
		}

		return &http.Response{StatusCode: scenario.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(scenario.body)), Request: r}, nil
	})
}

// TestRefreshConsumptionClassification 保留错误链并区分交换阶段
func TestRefreshConsumptionClassification(t *testing.T) {
	for _, scenario := range refreshRecoveryCases() {
		t.Run(scenario.name, func(t *testing.T) {
			fixture := newIssuerFixture(t)
			fixture.client.http.Transport = failingRefreshTransport(http.DefaultTransport, scenario)
			_, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid")

			if err == nil || IsRefreshRetryable(err) != scenario.retryable {
				t.Fatal("incorrect credential consumption classification", err)
			}

			assertRefreshFailure(t, scenario, err)

			// 将诊断信息与保留的错误元数据分开检查
			for _, secret := range []string{"private-refresh-credential", "private issuer details", "access-secret"} {
				if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), secret) {
					t.Fatal("refresh diagnostic exposed a credential or issuer response")
				}
			}
		})
	}
}

// assertRefreshFailure 验证交换阶段失败的原因
func assertRefreshFailure(t *testing.T, scenario refreshRecoveryCase, err error) {
	t.Helper()
	switch {
	case scenario.status == 0:
		var transport *url.Error
		if !errors.Is(err, sdkerrors.ErrIssuerRequestFailed) || !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &transport) {
			t.Fatal("dependency failure chain lost", err)
		}
	case scenario.path != "/oauth/token":
		var metadata *sdkerrors.IssuerMetadataError
		if errors.Is(err, sdkerrors.ErrOAuthRejected) || !errors.Is(err, sdkerrors.ErrIssuerMetadataRejected) ||
			!errors.As(err, &metadata) || metadata.Status != scenario.status {
			t.Fatal("metadata failure chain lost", err)
		}
	default:
		var rejection *OAuthError
		if !errors.Is(err, sdkerrors.ErrOAuthRejected) || !errors.As(err, &rejection) || rejection.Status != scenario.status {
			t.Fatal("protocol failure chain lost", err)
		}

		// 配额错误会同时导致协议拒绝和重试延迟
		if scenario.status == http.StatusTooManyRequests {
			var limit *sdkerrors.RateLimitError
			if !errors.Is(err, sdkerrors.ErrRateLimited) || !errors.As(err, &limit) || limit.RetryAfter != time.Minute {
				t.Fatal("quota metadata lost", err)
			}
		}
	}
}
