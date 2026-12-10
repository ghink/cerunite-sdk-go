package minibackend

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// businessVerificationFixture 拥有已认证的会话及其受控的签发方恢复功能
type businessVerificationFixture struct {
	issuer  *refreshVerificationFixture
	backend *Backend
	session *miniBusinessSession
	token   string
	request func(string, string, string, int) map[string]any
}

// newBusinessVerificationFixture 在轮换签发方密钥之前，准备一个即将到期的本地会话
func newBusinessVerificationFixture(t *testing.T) *businessVerificationFixture {
	t.Helper()
	issuer, backend, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	issuer.result = "complete"
	token = request("/status", token, "{}", 200)["session_token"].(string)
	session := backend.sessions[businessTokenHash(token)]
	session.accessDeadline = time.Now()
	return &businessVerificationFixture{
		issuer: newRefreshVerificationFixture(t, issuer.issuerFixture), backend: backend,
		session: session, token: token, request: request,
	}
}

// TestMiniBusinessVerificationRecovery 仅在验证成功后才替换凭据和声明
func TestMiniBusinessVerificationRecovery(t *testing.T) {
	t.Parallel()
	fixture := newBusinessVerificationFixture(t)
	originalTokens, originalClaims := fixture.session.login.Tokens, fixture.session.login.Claims
	before := time.Now()
	fixture.request("/me", fixture.token, "{}", 502)
	after := time.Now()

	if fixture.issuer.keyRequests.Load() != 1 {
		t.Fatal("rotated signing key did not reach the unavailable issuer")
	}

	if fixture.session.verification == nil || fixture.session.closing || fixture.session.login.Tokens != originalTokens ||
		fixture.session.login.Claims != originalClaims {
		t.Fatal("unverified credentials changed the business session")
	}

	if err := fixture.backend.Cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}

	if len(fixture.backend.sessions) != 1 || len(fixture.issuer.revocations) != 0 {
		t.Fatal("recoverable session was cleaned up prematurely")
	}

	// 无需再次刷新请求即可继续验证，并发布完整的验证结果
	fixture.issuer.recoverKeys()
	fixture.backend.now = func() time.Time { return before.Add(-time.Minute) }
	fixture.request("/me", fixture.token, "{}", 200)
	fixture.request("/status", fixture.token, "{}", 200)

	if fixture.issuer.keyRequests.Load() != 2 {
		t.Fatal("verification recovery did not reload the rotated key exactly once")
	}

	if fixture.session.verification != nil || fixture.session.closing || fixture.session.login.Tokens.RefreshToken != "latest-refresh-secret" ||
		fixture.session.login.Claims == originalClaims || fixture.session.login.Claims.Subject != "user-uid" {
		t.Fatal("verified response did not replace the complete business session")
	}

	if fixture.session.accessDeadline.Before(before.Add(600*time.Second)) || fixture.session.accessDeadline.After(after.Add(600*time.Second)) {
		t.Fatal("business session extended the recovered token lifetime")
	}

	if len(fixture.issuer.requests) != 1 || fixture.issuer.requests[0] != originalTokens.RefreshToken {
		t.Fatal("business recovery replayed its consumed credential")
	}

	if err := fixture.backend.Close(context.Background()); err != nil {
		t.Fatal(err)
	}

	if len(fixture.issuer.revocations) != 1 || fixture.issuer.revocations[0] != "latest-refresh-secret" {
		t.Fatal("closed recovered session used an older credential")
	}
}

// TestMiniBusinessVerificationCleanupRetry 在注销、失效或关闭失败时，仍保留未处理的凭据
func TestMiniBusinessVerificationCleanupRetry(t *testing.T) {
	for _, ending := range []string{"logout", "expiry", "close"} {
		t.Run(ending, func(t *testing.T) {
			t.Parallel()
			fixture := newBusinessVerificationFixture(t)
			fixture.request("/me", fixture.token, "{}", 502)
			fixture.issuer.failRevocation.Store(true)

			switch ending {
			case "logout":
				fixture.request("/logout", fixture.token, "{}", 502)
			case "expiry":
				fixture.session.expires = time.Now().Add(-time.Second)
				if err := fixture.backend.Cleanup(context.Background()); err == nil {
					t.Fatal("expired cleanup failure was hidden")
				}
			case "close":
				if err := fixture.backend.Close(context.Background()); err == nil {
					t.Fatal("close failure was hidden")
				}
			}

			if fixture.session.verification == nil || !fixture.session.closing || len(fixture.backend.sessions) != 1 {
				t.Fatal("failed cleanup lost the pending credential")
			}

			// 使用同一份最新颁发的凭据进行重试清理，无需再次交换
			fixture.issuer.failRevocation.Store(false)

			if ending == "logout" {
				fixture.request("/me", fixture.token, "{}", 401)
				fixture.request("/logout", fixture.token, "{}", 200)
			} else if err := fixture.backend.Close(context.Background()); err != nil {
				t.Fatal(err)
			}

			if len(fixture.backend.sessions) != 0 || fixture.session.verification != nil || fixture.session.login != nil {
				t.Fatal("confirmed cleanup retained the business session")
			}

			if len(fixture.issuer.revocations) != 2 || len(fixture.issuer.requests) != 1 {
				t.Fatal("cleanup did not retain exactly one pending rotation")
			}

			for _, credential := range fixture.issuer.revocations {
				if credential != "latest-refresh-secret" {
					t.Fatal("cleanup revoked an obsolete credential")
				}
			}
		})
	}
}

// TestMiniBusinessCloseDuringVerification 防止恢复后的响应重新打开已关闭的后端
func TestMiniBusinessCloseDuringVerification(t *testing.T) {
	t.Parallel()
	fixture := newBusinessVerificationFixture(t)
	fixture.request("/me", fixture.token, "{}", 502)
	fixture.issuer.recoverKeys()
	fixture.issuer.entered, fixture.issuer.release = make(chan struct{}), make(chan struct{})
	request := httptest.NewRequest("POST", "http://localhost:4005/me", strings.NewReader("{}"))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Cerunite-Mini", "1")
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", fixture.token))
	response := httptest.NewRecorder()
	finished := make(chan struct{})
	go func() { fixture.backend.ServeHTTP(response, request); close(finished) }()
	<-fixture.issuer.entered

	// 关闭标记表示后端不可用，在等待活跃会话操作之前进行提示
	closed := make(chan error, 1)
	go func() { closed <- fixture.backend.Close(context.Background()) }()
	deadline := time.Now().Add(time.Second)

	for {
		fixture.backend.mu.Lock()
		ending := fixture.backend.closed
		fixture.backend.mu.Unlock()

		if ending {
			break
		}

		if time.Now().After(deadline) {
			t.Error("close did not reserve backend shutdown")
			break
		}

		time.Sleep(time.Millisecond)
	}

	close(fixture.issuer.release)
	<-finished

	if err := <-closed; err != nil {
		t.Fatal(err)
	}

	if response.Code != 401 || len(fixture.backend.sessions) != 0 || fixture.session.login != nil {
		t.Fatal("verification restored a closed business backend")
	}

	if len(fixture.issuer.requests) != 1 || len(fixture.issuer.revocations) != 1 || fixture.issuer.revocations[0] != "latest-refresh-secret" {
		t.Fatal("concurrent close lost the latest cleanup credential")
	}
}
