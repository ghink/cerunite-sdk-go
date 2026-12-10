package management

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// managementFixtureValue 构建规范的透明测试数据管理凭据
func managementFixtureValue(prefix string, n byte) string {
	value := make([]byte, 32)
	value[0] = n
	return fmt.Sprint(prefix, base64.RawURLEncoding.EncodeToString(value))
}

// TestManagementPaths 验证管理路径
func TestManagementPaths(t *testing.T) {
	if validateManagementPath("GET", "/dynamic-clients") != nil || validateManagementPath("PATCH", "/dynamic-clients/dc_fixture") != nil ||
		validateManagementPath("POST", "/dynamic-clients") == nil || validateManagementPath("DELETE", "/dynamic-clients/dc_fixture") != nil {
		t.Fatal("dynamic management capability boundary")
	}

	for _, v := range []struct{ method, path string }{
		{"GET", "/users?page=1&q=%E7%94%A8%E6%88%B7"},
		{"GET", "/dynamic-clients?page=2"},
		{"POST", "/users"},
		{"PATCH", "/users/abc123456789"},
		{"DELETE", "/users/abc123456789"},
		{"POST", "/users/abc123456789/password"},
		{"DELETE", "/users/abc123456789/factors/passkey/key"},
		{"DELETE", "/users/abc123456789/apps/client-id"},
		{"POST", "/clients/id/rotate-secret"},
		{"POST", "/mini-programs/id/activate"},
	} {
		if validateManagementPath(v.method, v.path) != nil {
			t.Fatal("valid operation rejected", v)
		}
	}

	// 拒绝不支持的凭据、路由和集合查询参数

	for _, path := range []string{
		"https://other.example/users",
		"//other.example/users",
		"/users/../settings",
		"/users/%2e%2e/settings",
		"/users?access_token=secret",
		"/users?client_secret=secret",
		"/users?page=1&page=2",
		"/dynamic-clients?page=1&page=2",
		"/dynamic-clients?q=ignored",

		"/connectors/delegations",
		"/connectors/delegations/id/activate",
		"/extensions",
		"/extensions/test",
		"/settings",
		"/signing-keys/reload",
		"/saml/signing/reload",
		"/users/id/impersonations",
		"/management-credentials",
		"/users#fragment",
		"/users\\settings",
	} {
		if validateManagementPath("POST", path) == nil || validateManagementPath("GET", path) == nil {
			t.Fatal("unsupported path accepted", path)
		}
	}
}

// TestManagementClientLifecycleAndConcurrentCache 验证管理客户端生命周期和并发缓存
func TestManagementClientLifecycleAndConcurrentCache(t *testing.T) {
	id, secret := managementFixtureValue("mc_", 1), managementFixtureValue("mcs_", 2)
	var issued, operations, revoked atomic.Int32
	var deny, failClose atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" {
			t.Error("browser authority sent")
		}

		// 分别提供凭据授权、受保护的操作以及令牌撤销服务
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/management/token":
			gotID, gotSecret, ok := r.BasicAuth()
			if !ok || gotID != id || gotSecret != secret {
				t.Error("wrong machine authentication")
			}
			r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("scope") != "management" || r.Form.Get("client_secret") != "" {
				t.Error("invalid grant request")
			}
			n := issued.Add(1)
			json.NewEncoder(w).Encode(
				map[string]any{"access_token": managementFixtureValue("mgt_", byte(n)), "token_type": "Bearer", "expires_in": 300, "scope": "management"},
			)

		case "/management/v1/users":
			operations.Add(1)
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer mgt_") {
				t.Error("missing purpose bearer")
			}
			if deny.Load() {
				w.WriteHeader(401)
				w.Write([]byte(`{"msg":"DO_NOT_ECHO"}`))
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"items": []any{}, "page": 1, "total": 0})

		case "/management/revoke":
			revoked.Add(1)
			if failClose.Load() {
				w.WriteHeader(503)
				w.Write([]byte("DO_NOT_ECHO"))
				return
			}
			r.ParseForm()
			if !strings.HasPrefix(r.Form.Get("token"), "mgt_") {
				t.Error("wrong revocation purpose")
			}
		default:
			t.Error("unexpected path")
		}
	}))
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, ClientID: id, ClientSecret: secret, AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(fmt.Sprintf("%v %#v", client, client), secret) {
		t.Fatal("formatted client leaked secret")
	}

	// 并发操作共享一个令牌，失败的写入操作在重试后仍不会被消耗
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out map[string]any

			if e := client.Do(context.Background(), "GET", "/users", nil, &out); e != nil {
				t.Error(e)
			}
		}()
	}

	wg.Wait()

	if issued.Load() != 1 || operations.Load() != 10 {
		t.Fatal("concurrent access did not share token")
	}

	verifyManagementRetries(t, client, &issued, &operations, &revoked, &deny, &failClose)
}

// verifyManagementRetries 检查失败，包括写入操作、令牌续期以及可重复关闭操作
func verifyManagementRetries(t *testing.T, client *Client, issued, operations, revoked *atomic.Int32, deny, failClose *atomic.Bool) {
	t.Helper()
	deny.Store(true)
	err := client.Do(context.Background(), "POST", "/users", map[string]string{"email": "a@example.test"}, nil)
	var apiError *Error

	if !errors.As(err, &apiError) || apiError.Status != 401 || strings.Contains(err.Error(), "DO_NOT_ECHO") {
		t.Fatal("invalid rejection diagnostic", err)
	}

	if operations.Load() != 11 || issued.Load() != 1 {
		t.Fatal("failed write was automatically replayed")
	}

	deny.Store(false)

	if e := client.Do(context.Background(), "GET", "/users", nil, nil); e != nil {
		t.Fatal(e)
	}

	if issued.Load() != 2 {
		t.Fatal("next call did not obtain a fresh token")
	}

	// 关闭操作在保留一次可重试的撤销操作的同时，防止进一步的操作
	failClose.Store(true)

	if e := client.Close(context.Background()); e == nil || strings.Contains(e.Error(), "DO_NOT_ECHO") {
		t.Fatal("revocation failure hidden", e)
	}

	before := operations.Load()

	if client.Do(context.Background(), "GET", "/users", nil, nil) == nil || operations.Load() != before {
		t.Fatal("closed client sent operation")
	}

	failClose.Store(false)

	if e := client.Close(context.Background()); e != nil {
		t.Fatal(e)
	}

	if e := client.Close(context.Background()); e != nil {
		t.Fatal(e)
	}

	if revoked.Load() != 2 {
		t.Fatal("revocation retry or idempotence missing")
	}
}

// TestManagementClientRedirectAndGrantBoundary 验证管理客户端重定向和授权边界
func TestManagementClientRedirectAndGrantBoundary(t *testing.T) {
	var leaked atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Store(true) }))
	defer target.Close()
	var mode atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode.Load() == 0 {
			w.Header().Set("Location", target.URL)
			w.WriteHeader(307)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{"access_token": managementFixtureValue("pat_", 1), "token_type": "Bearer", "expires_in": 300, "scope": "management"})
	}))
	defer server.Close()
	cfg := Config{APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2), AllowLocalHTTP: true}
	client, err := New(cfg)

	if err != nil {
		t.Fatal(err)
	}

	if client.Do(context.Background(), "GET", "/users", nil, nil) == nil || leaked.Load() {
		t.Fatal("redirect followed")
	}

	mode.Store(1)

	if client.Do(context.Background(), "GET", "/users", nil, nil) == nil {
		t.Fatal("wrong token purpose accepted")
	}

	// 拒绝超出管理边界的凭据和来源变更
	for _, change := range []func(*Config){
		func(c *Config) { c.AllowLocalHTTP = false },
		func(c *Config) { c.APIOrigin = fmt.Sprintf("%s/path", c.APIOrigin) },
		func(c *Config) { c.ClientSecret = managementFixtureValue("pat_", 1) },
		func(c *Config) { c.ClientID = "oidc-app" },
	} {
		bad := cfg
		change(&bad)

		if _, e := New(bad); e == nil {
			t.Fatal("invalid configuration accepted")
		}
	}
}
