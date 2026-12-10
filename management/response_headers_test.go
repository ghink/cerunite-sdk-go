package management

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// proxiedManagementServer 在每一个成功的响应中添加反向代理 Cookie 和资源位置
func proxiedManagementServer(t *testing.T, issued, created *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "__cf_bm=proxy-fixture; Path=/; HttpOnly")
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/management/token" {
			issued.Add(1)
			json.NewEncoder(w).Encode(map[string]any{
				"access_token": managementFixtureValue("mgt_", 7), "token_type": "bearer", "expires_in": 300, "scope": "management",
			})
			return
		}

		if r.Header.Get("Cookie") != "" {
			t.Error("proxy cookie was returned to the server")
		}

		created.Add(1)
		w.Header().Set("Location", "/management/v1/users/abc123456789")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{"user": map[string]any{"uid": "abc123456789"}, "initial_password": "issued-once"})
	}))
}

// TestManagementAcceptsProxyResponseHeaders 当代理添加 Cookie 或更改位置时，保持执行操作的成功
func TestManagementAcceptsProxyResponseHeaders(t *testing.T) {
	var issued, created atomic.Int32
	server := proxiedManagementServer(t, &issued, &created)
	defer server.Close()
	client, err := New(Config{
		APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2), AllowLocalHTTP: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	for attempt := 0; attempt < 3; attempt++ {
		var result struct {
			InitialPassword string `json:"initial_password"`
		}
		err = client.Do(context.Background(), "POST", "/users", map[string]string{"email": "a@example.test"}, &result)

		if err != nil || result.InitialPassword != "issued-once" {
			t.Fatal("executed management operation was reported as failed", err)
		}
	}

	if issued.Load() != 1 || created.Load() != 3 {
		t.Fatal("proxy response headers prevented token reuse", issued.Load(), created.Load())
	}
}
