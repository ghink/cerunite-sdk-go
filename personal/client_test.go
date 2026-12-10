package personal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// personalFixtureToken 返回一个语法上有效的个人访问凭据
func personalFixtureToken() string { return fmt.Sprintf("pat_%s", strings.Repeat("a", 43)) }

// personalResourceServer 执行允许的个人操作，并统计每个请求
func personalResourceServer(t *testing.T, calls *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		bearer := r.Header.Get("Authorization") == fmt.Sprintf("Bearer %s", personalFixtureToken())

		if !bearer || r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" || r.ContentLength > 0 {
			t.Error("credential request boundary")
		}

		w.Header().Set("Content-Type", "application/json")
		writePersonalResource(t, w, r)
	}))
}

// writePersonalResource 为个人 API 路径写入测试数据结果
func writePersonalResource(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	encoder := json.NewEncoder(w)

	switch r.URL.Path {
	case "/personal/v1/me":
		encoder.Encode(map[string]any{
			"uid": "abc123456789", "created_at": "2026-01-01 00:00:00+00", "display_name": "Owner", "admin": true, "token": "DO_NOT_ECHO",
		})
	case "/personal/v1/sessions":
		encoder.Encode(map[string]any{"items": []any{}, "total": 0, "page": 2, "page_size": 50})

		if r.URL.Query().Get("page") != "2" {
			t.Error("page missing")
		}
	case "/personal/v1/apps":
		application := map[string]any{"client_id": "client-fixture", "name": "App", "protocol": "oidc"}
		encoder.Encode(map[string]any{"items": []any{application}, "total": 1, "page": 1, "page_size": 50})
	case "/personal/v1/sessions/device", "/personal/v1/apps/client-fixture":
		if r.Method != "DELETE" {
			t.Error("wrong revoke method")
		}

		w.Write([]byte(`{"ok":true}`))
	default:
		t.Error("unexpected path", r.URL.Path)
	}
}

// TestPersonalClientPurposeAndRequests 验证客户端个人用途并发起请求
func TestPersonalClientPurposeAndRequests(t *testing.T) {
	var calls atomic.Int32
	server := personalResourceServer(t, &calls)
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	origin, _ := url.Parse(server.URL)
	jar.SetCookies(origin, []*http.Cookie{{Name: "browser", Value: "DO_NOT_ECHO"}})
	hc := &http.Client{Jar: jar}
	client, err := New(Config{APIOrigin: server.URL, Token: personalFixtureToken(), AllowLocalHTTP: true, HTTPClient: hc})

	if err != nil {
		t.Fatal(err)
	}

	if hc.Jar != jar {
		t.Fatal("caller client mutated")
	}

	if strings.Contains(fmt.Sprintf("%v %#v", client, client), personalFixtureToken()) {
		t.Fatal("formatted client leaked token")
	}

	// 读取并撤销允许的个人资源
	ctx := context.Background()
	profile, err := client.Me(ctx)

	if err != nil || profile.UID != "abc123456789" || profile.CreatedAt != "2026-01-01 00:00:00+00" {
		t.Fatal(profile, err)
	}

	if _, err = client.Sessions(ctx, 2); err != nil {
		t.Fatal(err)
	}

	if apps, e := client.Apps(ctx, 1); e != nil || len(apps.Items) != 1 || apps.Items[0].Protocol != "oidc" {
		t.Fatal(apps, e)
	}

	if err = client.RevokeSession(ctx, "device"); err != nil {
		t.Fatal(err)
	}

	if err = client.RevokeApp(ctx, "client-fixture"); err != nil {
		t.Fatal(err)
	}

	verifyPersonalInputBoundary(t, client, &calls)
}

// verifyPersonalInputBoundary 在发送任何请求之前，会拒绝不安全的标识符和页面
func verifyPersonalInputBoundary(t *testing.T, client *Client, calls *atomic.Int32) {
	t.Helper()
	ctx := context.Background()
	before := calls.Load()

	for _, id := range []string{"", "..", "../me", "evil?token=secret", "evil%2fme", "https://evil.example", "bad\nvalue"} {
		if client.RevokeApp(ctx, id) == nil {
			t.Fatal("accepted resource", id)
		}
	}

	for _, page := range []int{0, -1, pageLimit + 1} {
		if _, e := client.Sessions(ctx, page); e == nil {
			t.Fatal("accepted page", page)
		}
	}

	if before != calls.Load() {
		t.Fatal("invalid input sent a request")
	}
}

// TestPersonalConfigurationBoundary 拒绝超出个人令牌边界的来源和凭据
func TestPersonalConfigurationBoundary(t *testing.T) {
	const origin = "http://127.0.0.1:8080"
	pat := personalFixtureToken()

	for _, cfg := range []Config{
		{APIOrigin: origin, Token: pat},
		{APIOrigin: fmt.Sprintf("%s/path", origin), Token: pat, AllowLocalHTTP: true},
		{APIOrigin: fmt.Sprintf("%s/", origin), Token: pat, AllowLocalHTTP: true},
		{APIOrigin: origin, Token: strings.Repeat("a", 43), AllowLocalHTTP: true},
		{APIOrigin: origin, Token: fmt.Sprint(pat, "\n"), AllowLocalHTTP: true},
	} {
		if _, e := New(cfg); e == nil {
			t.Fatal("accepted invalid config")
		}
	}
}

type personalResponseFixture struct {
	status int
	body   string
	target string
}

// personalFixtureServer 在请求时重放选定的状态和主体，并进行重定向
func personalFixtureServer(fixture *personalResponseFixture) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if fixture.status == 302 {
			w.Header().Set("Location", fixture.target)
		}

		w.WriteHeader(fixture.status)
		w.Write([]byte(fixture.body))
	}))
}

// TestPersonalClientRejectsRedirectsAndUnsafeResponses 验证客户端个人身份，拒绝重定向和不安全的响应
func TestPersonalClientRejectsRedirectsAndUnsafeResponses(t *testing.T) {
	var leaked atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked.Store(true) }))
	defer target.Close()
	fixture := &personalResponseFixture{status: 302, body: "DO_NOT_ECHO", target: target.URL}
	server := personalFixtureServer(fixture)
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: personalFixtureToken(), AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	for _, code := range []int{302, 401, 403, 429, 500} {
		fixture.status = code
		_, e := client.Me(ctx)
		var apiErr *Error

		if !errors.As(e, &apiErr) || apiErr.Status != code || strings.Contains(e.Error(), "DO_NOT_ECHO") {
			t.Fatal("status/diagnostic safety", e)
		}
	}

	if leaked.Load() {
		t.Fatal("redirect leaked credential")
	}

	// 拒绝格式错误、不完整以及过大成功的回复
	fixture.status = 200

	for _, invalid := range []string{"DO_NOT_ECHO", `{}`, strings.Repeat("x", (1<<20)+1)} {
		fixture.body = invalid

		if _, e := client.Me(ctx); e == nil || strings.Contains(e.Error(), "DO_NOT_ECHO") {
			t.Fatal("invalid response accepted", e)
		}
	}

	verifyPersonalUnconfirmedReplies(t, client, fixture)
	server.Close()

	if _, e := client.Me(ctx); e == nil || strings.Contains(e.Error(), server.URL) {
		t.Fatal("network diagnostic leaked request", e)
	}
}

// verifyPersonalUnconfirmedReplies 拒绝未确认的撤销请求，以及请求页面以外的其他页面
func verifyPersonalUnconfirmedReplies(t *testing.T, client *Client, fixture *personalResponseFixture) {
	t.Helper()
	fixture.body = `{"ok":false}`

	if client.RevokeApp(context.Background(), "app") == nil {
		t.Fatal("unconfirmed revocation accepted")
	}

	fixture.body = `{"items":[],"total":0,"page":2,"page_size":50}`

	if _, e := client.Apps(context.Background(), 1); e == nil {
		t.Fatal("wrong page accepted")
	}
}
