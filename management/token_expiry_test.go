package management

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// manualClock 提供测试提前的时间
type manualClock struct {
	mu      sync.Mutex
	current time.Time
}

// now 返回当前手动时间
func (c *manualClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

// advance 将手动时间向前推进
func (c *manualClock) advance(duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = c.current.Add(duration)
}

type expiryFixture struct {
	client *Client
	clock  *manualClock
	issued atomic.Int32
}

// expiringClient 发放具有选定生命周期的令牌，并允许令牌请求消耗手动时间
func expiringClient(t *testing.T, lifetime int, latency time.Duration) *expiryFixture {
	t.Helper()
	fixture := &expiryFixture{clock: &manualClock{current: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/management/token" {
			w.Write([]byte(`{}`))
			return
		}

		fixture.clock.advance(latency)
		serial := byte(fixture.issued.Add(1))
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": managementFixtureValue("mgt_", serial), "token_type": "Bearer", "expires_in": lifetime, "scope": "management",
		})
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{
		APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2), AllowLocalHTTP: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	client.now = fixture.clock.now
	fixture.client = client
	return fixture
}

// call 执行一个资源操作，如果操作被拒绝，则测试失败
func (f *expiryFixture) call(t *testing.T) {
	t.Helper()

	if err := f.client.Do(context.Background(), "GET", "/users", nil, nil); err != nil {
		t.Fatal(err)
	}
}

// TestManagementTokenRenewalMargin 重复使用一个令牌，直到剩余十五秒，然后更换它
func TestManagementTokenRenewalMargin(t *testing.T) {
	fixture := expiringClient(t, 300, 0)
	fixture.call(t)
	fixture.clock.advance(284 * time.Second)
	fixture.call(t)

	if fixture.issued.Load() != 1 {
		t.Fatal("token with sixteen seconds remaining was replaced")
	}

	fixture.clock.advance(2 * time.Second)
	fixture.call(t)

	if fixture.issued.Load() != 2 {
		t.Fatal("token with fourteen seconds remaining was reused")
	}

	fixture.clock.advance(time.Hour)
	fixture.call(t)

	if fixture.issued.Load() != 3 {
		t.Fatal("expired token was reused")
	}
}

// TestManagementShortLivedTokenIsNotReused 当生命周期在范围内时，每次调用都会请求一个新的令牌
func TestManagementShortLivedTokenIsNotReused(t *testing.T) {
	fixture := expiringClient(t, 10, 0)

	for attempt := 0; attempt < 3; attempt++ {
		fixture.call(t)
	}

	if fixture.issued.Load() != 3 {
		t.Fatal("token shorter than the renewal margin was reused", fixture.issued.Load())
	}
}

// TestManagementTokenExpiredDuringRequest 在令牌发放期间，如果其生命周期已过期，则拒绝该令牌
func TestManagementTokenExpiredDuringRequest(t *testing.T) {
	fixture := expiringClient(t, 5, 6*time.Second)
	err := fixture.client.Do(context.Background(), "GET", "/users", nil, nil)

	if !errors.Is(err, sdkerrors.ErrManagementTokenExpiredDuringRequest) {
		t.Fatal("token that expired during its request was used", err)
	}

	if fixture.client.token != "" {
		t.Fatal("expired token was cached")
	}
}
