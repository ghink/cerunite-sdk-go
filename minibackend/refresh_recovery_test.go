package minibackend

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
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

// TestMiniBusinessBackendRefreshRecovery 保留未使用的凭据并关闭不安全的会话
func TestMiniBusinessBackendRefreshRecovery(t *testing.T) {
	for _, scenario := range refreshRecoveryCases() {
		t.Run(scenario.name, func(t *testing.T) {
			fixture, backend, request := businessFixture(t)
			token := request("/session", "", "{}", 200)["session_token"].(string)
			request("/login", token, `{"code":"fresh-platform-code"}`, 200)
			fixture.result = "complete"
			token = request("/status", token, "{}", 200)["session_token"].(string)
			session := backend.sessions[businessTokenHash(token)]
			session.accessDeadline = time.Now()

			// 使用一个新的公共客户端来执行冷发现操作和签名密钥准备
			backend.config.Client = fixture.newClient("")
			fixture.transport.next = failingRefreshTransport(http.DefaultTransport, scenario)
			request("/me", token, "{}", 502)

			if session.closing == scenario.retryable {
				t.Fatal("business session did not retain the refresh outcome")
			}

			if scenario.retryable && backend.Cleanup(context.Background()) != nil {
				t.Fatal("retryable session was not retained during cleanup")
			}
			// 在恢复签发方依赖关系后，通过新的公共客户端进行恢复
			fixture.transport.next = http.DefaultTransport
			backend.config.Client = fixture.newClient("")

			if scenario.retryable {
				request("/me", token, "{}", 200)
				request("/status", token, "{}", 200)

				if session.login.Tokens.RefreshToken != "rotated-refresh-secret" || session.closing || !session.accessDeadline.After(time.Now()) {
					t.Fatal("successful recovery did not retain the rotated credentials")
				}
			} else {
				calls := fixture.tokenCalls.Load()
				request("/me", token, "{}", 401)
				request("/status", token, "{}", 401)

				if fixture.tokenCalls.Load() != calls {
					t.Fatal("uncertain credential was replayed")
				}
			}

			if backend.Close(context.Background()) != nil {
				t.Fatal("business session cleanup failed after recovery")
			}
		})
	}
}
