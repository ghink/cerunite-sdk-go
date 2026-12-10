package minibackend

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestSessionLifetimesStartAtVerifiedLogin 将匿名承认与固定的认证截止日期区分开来
func TestSessionLifetimesStartAtVerifiedLogin(t *testing.T) {
	fixture, backend, request := businessFixture(t)
	now := time.Now()
	backend.now = func() time.Time { return now }
	backend.config.AnonymousTTL = 2 * time.Minute
	backend.config.SessionTTL = 2 * time.Hour
	created := request("/session", "", "{}", 200)

	if created["expires_in"] != float64(120) {
		t.Fatal("anonymous response exposed the authenticated lifetime")
	}

	token := created["session_token"].(string)
	originalDeadline := backend.sessions[businessTokenHash(token)].expires
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	now = now.Add(time.Minute)
	fixture.result = "complete"
	result := request("/status", token, "{}", 200)
	token = result["session_token"].(string)
	session := backend.sessions[businessTokenHash(token)]
	authenticatedDeadline := now.Add(2 * time.Hour)

	if !session.expires.Equal(authenticatedDeadline) || result["expires_in"] != float64(7200) {
		t.Fatal("verified login did not establish its own configured lifetime")
	}

	// 在匿名截止日期后，访问仍然有效，无需延长已认证的会话
	now = originalDeadline.Add(time.Second)
	request("/me", token, "{}", 200)
	request("/status", token, "{}", 200)

	if !session.expires.Equal(authenticatedDeadline) {
		t.Fatal("ordinary identity access extended the fixed session deadline")
	}

	now = authenticatedDeadline
	request("/me", token, "{}", 401)

	if err := backend.Cleanup(context.Background()); err != nil || len(backend.sessions) != 0 {
		t.Fatal("authenticated expiry did not clean up its issuer credential", err)
	}
}

// TestLateLoginCannotReviveExpiredAdmission 验证逾期返回的登录结果只保留清理所需的凭据，禁止建立新会话
func TestLateLoginCannotReviveExpiredAdmission(t *testing.T) {
	fixture, backend, request := businessFixture(t)
	now := time.Now()
	backend.now = func() time.Time { return now }
	backend.config.AnonymousTTL = time.Minute
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	fixture.result = "complete"
	original := fixture.transport.next
	revocations := 0
	fixture.transport.next = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth/token" {
			now = now.Add(2 * time.Minute)
		}

		if r.URL.Path == "/revoke" {
			revocations++
		}

		return original.RoundTrip(r)
	})
	result := request("/status", token, "{}", 401)
	session := backend.sessions[businessTokenHash(token)]

	if result["session_token"] != nil || session == nil || !session.closing || session.login == nil {
		t.Fatal("late login published expired authority or lost cleanup credentials")
	}

	if err := backend.Close(context.Background()); err != nil || revocations != 1 || len(backend.sessions) != 0 {
		t.Fatal("late login was not revoked during shutdown", err)
	}
}

// TestAnonymousAdmissionReclaimsIdleCapacity 释放过期且无签发方请求的空会话
func TestAnonymousAdmissionReclaimsIdleCapacity(t *testing.T) {
	_, backend, request := businessFixture(t)
	now := time.Now()
	backend.now = func() time.Time { return now }
	backend.config.AnonymousTTL = time.Minute
	backend.config.MaxSessions = 1
	first := request("/session", "", "{}", 200)["session_token"].(string)
	request("/session", "", "{}", 503)
	now = now.Add(time.Minute)
	second := request("/session", "", "{}", 200)["session_token"].(string)

	if first == second || len(backend.sessions) != 1 {
		t.Fatal("expired anonymous admission retained capacity")
	}

	request("/status", first, "{}", 401)
	request("/status", second, "{}", 200)
}

// TestNativeFlowExpiryAllowsRestart 仅丢弃过期的本地凭证，同时保留其活跃的会话状态
func TestNativeFlowExpiryAllowsRestart(t *testing.T) {
	fixture, backend, request := businessFixture(t)
	backend.config.AnonymousTTL = 30 * time.Minute
	token := request("/session", "", "{}", 200)["session_token"].(string)
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)
	session := backend.sessions[businessTokenHash(token)]
	previous := session.flow
	deadline := session.expires
	expired := previous.Info().ExpiresAt.Add(time.Second)
	backend.now = func() time.Time { return expired }
	request("/login", token, `{"code":"fresh-platform-code"}`, 200)

	if !previous.Closed() || session.flow == nil || session.flow == previous || !session.expires.Equal(deadline) {
		t.Fatal("native restart retained old proof or extended anonymous admission")
	}

	// 在行使新创建的签发方事务之前，恢复共享的挂钟
	backend.now = time.Now
	fixture.result = "complete"
	signed := request("/status", token, "{}", 200)["session_token"].(string)
	request("/me", signed, "{}", 200)

	if err := backend.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestIndependentSessionConfiguration 验证不同的默认设置以及有界的长寿命认证会话
func TestIndependentSessionConfiguration(t *testing.T) {
	_, backend, _ := businessFixture(t)

	if backend.config.AnonymousTTL != 10*time.Minute || backend.config.SessionTTL != 30*time.Minute {
		t.Fatal("unexpected session lifetime defaults")
	}

	config := backend.config

	for _, invalid := range []time.Duration{-time.Second, time.Second, time.Hour + time.Second} {
		config.AnonymousTTL = invalid

		if _, err := New(config); !errors.Is(err, sdkerrors.ErrInvalidMiniBackendLimits) {
			t.Fatal("invalid anonymous lifetime accepted", err)
		}
	}

	config.AnonymousTTL = time.Minute

	for _, invalid := range []time.Duration{-time.Second, time.Second, 30*24*time.Hour + time.Second} {
		config.SessionTTL = invalid

		if _, err := New(config); !errors.Is(err, sdkerrors.ErrInvalidMiniBackendLimits) {
			t.Fatal("invalid authenticated lifetime accepted", err)
		}
	}

	config.SessionTTL = 30 * 24 * time.Hour

	if _, err := New(config); err != nil {
		t.Fatal("configured long authenticated lifetime rejected", err)
	}
}
