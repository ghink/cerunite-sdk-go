package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// sessionFixture 模仿账号 API 发布的会话 Cookie 和 CSRF 凭证
type sessionFixture struct {
	mu       sync.Mutex
	rotation int
	proofs   map[string]string
}

// issue 开始或轮换一个受众会话，并记录其凭证
func (f *sessionFixture) issue(w http.ResponseWriter, selected string) {
	f.rotation++
	f.proofs[selected] = fmt.Sprintf("%s-proof-%d", selected, f.rotation)
	http.SetCookie(w, &http.Cookie{Name: fmt.Sprintf("%s_session", selected), Value: fmt.Sprintf("%s-cookie-%d", selected, f.rotation), Path: "/", HttpOnly: true})
	fmt.Fprintf(w, `{"code":200,"data":{"csrf_token":%q,"user":null}}`, f.proofs[selected])
}

// authorised 验证一个受众的会话 Cookie 和 CSRF 凭证
func (f *sessionFixture) authorised(r *http.Request, selected string) bool {
	cookie, err := r.Cookie(fmt.Sprintf("%s_session", selected))
	return err == nil && cookie.Value != "" && f.proofs[selected] != "" && r.Header.Get("X-CSRF-Token") == f.proofs[selected]
}

// end 移除一个受众会话并使其 Cookie 失效
func (f *sessionFixture) end(w http.ResponseWriter, selected string) {
	delete(f.proofs, selected)
	http.SetCookie(w, &http.Cookie{Name: fmt.Sprintf("%s_session", selected), Value: "", Path: "/", MaxAge: -1})
}

// ServeHTTP 路由包括登录、提升、轮换、注销以及受保护的操作
func (f *sessionFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := strings.TrimRight(strings.TrimPrefix(r.URL.Path, "/api/v1"), "/")

	switch {
	case path == "/auth/login":
		f.issue(w, "account")
	case path == "/admin-auth/elevate" && f.authorised(r, "account"):
		f.issue(w, "admin")
	case path == "/account/totp/confirm" && f.authorised(r, "account"):
		f.issue(w, "account")
	case path == "/admin-auth/logout" && f.authorised(r, "admin"):
		f.end(w, "admin")
		io.WriteString(w, `{"code":200,"data":{"ok":true}}`)
	case path == "/auth/logout" && f.authorised(r, "account"):
		f.end(w, "account")
		f.end(w, "admin")
		io.WriteString(w, `{"code":200,"data":{"ok":true,"logout_url":""}}`)
	case strings.HasPrefix(path, "/admin/") && f.authorised(r, "admin"), strings.HasPrefix(path, "/account/") && f.authorised(r, "account"):
		io.WriteString(w, `{"code":200,"data":{"ok":true}}`)
	default:
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"code":403,"data":null}`)
	}
}

// sessionClient 启动测试数据服务器和客户端，该客户端不提供 CSRF 回调功能
func sessionClient(t *testing.T) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(&sessionFixture{proofs: map[string]string{}})
	t.Cleanup(server.Close)
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	return client, server
}

// post 发送一次受保护的操作，并返回其失败结果
func post(client *Client, path string) error {
	return client.Request(context.Background(), "POST", path, struct{}{}, nil)
}

// TestClientManagesCSRF 记录每个受众的凭证发放情况，并遵循会话轮换机制
func TestClientManagesCSRF(t *testing.T) {
	client, _ := sessionClient(t)

	if err := post(client, "/account/password"); !errors.Is(err, sdkerrors.ErrAPIRejected) {
		t.Fatal("mutation without a session was accepted", err)
	}

	if _, err := client.PostAuthLogin(context.Background(), PostAuthLoginInput{}); err != nil {
		t.Fatal(err)
	}

	if err := post(client, "/account/password"); err != nil {
		t.Fatal("account proof was not recorded after sign-in", err)
	}

	// Elevation 使用凭证来颁发一个单独的管理员凭证
	if err := post(client, "/admin-auth/elevate"); err != nil {
		t.Fatal("elevation did not use the account proof", err)
	}

	if err := post(client, "/admin/users"); err != nil {
		t.Fatal("administrator proof was not recorded after elevation", err)
	}

	// 轮换账号会话时只替换账号凭据，保留管理员凭据
	if err := post(client, "/account/totp/confirm"); err != nil {
		t.Fatal(err)
	}

	if err := post(client, "/account/password"); err != nil {
		t.Fatal("rotated account proof was not recorded", err)
	}

	if err := post(client, "/admin/users"); err != nil {
		t.Fatal("administrator proof was lost by account rotation", err)
	}
}

// TestCSRFOverride 优先使用调用者提供的凭证，如果无法提供，则使用记录的凭证
func TestCSRFOverride(t *testing.T) {
	override := "caller-proof"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"code":200,"data":{"csrf_token":"recorded-proof","seen":%q}}`, r.Header.Get("X-CSRF-Token"))
	}))
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true,
		CSRFToken: func(Audience) string { return override }})

	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"caller-proof", "recorded-proof"} {
		var result struct {
			Seen string `json:"seen"`
		}

		if err = client.Request(context.Background(), "POST", "/account/profile", struct{}{}, &result); err != nil || result.Seen != want {
			t.Fatal("unexpected CSRF proof", result.Seen, err)
		}

		override = ""
	}
}

// TestSessionExportAndRestore 通过 JSON 形式将已登录的会话迁移到新的客户端
func TestSessionExportAndRestore(t *testing.T) {
	client, server := sessionClient(t)

	if _, err := client.PostAuthLogin(context.Background(), PostAuthLoginInput{}); err != nil {
		t.Fatal(err)
	}

	if err := post(client, "/admin-auth/elevate"); err != nil {
		t.Fatal(err)
	}

	state := client.Session()
	stored, err := json.Marshal(state)

	if err != nil || len(state.Cookies) != 2 || len(state.CSRFTokens) != 2 || state.Origin != server.URL {
		t.Fatal("exported session is incomplete", err)
	}

	for _, format := range []string{"%v", "%+v", "%#v"} {
		if text := fmt.Sprint(fmt.Sprintf(format, state), fmt.Sprintf(format, state.Cookies)); strings.Contains(text, "cookie-") || strings.Contains(text, "proof-") {
			t.Fatal("formatted session exposed private state")
		}
	}

	// 从存储中恢复的新客户端会保持原有的会话
	var loaded SessionState

	if err = json.Unmarshal(stored, &loaded); err != nil {
		t.Fatal(err)
	}

	restored, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true, Session: &loaded})

	if err != nil {
		t.Fatal(err)
	}

	if err = post(restored, "/account/password"); err != nil {
		t.Fatal("restored client lost the account session", err)
	}

	if err = post(restored, "/admin/users"); err != nil {
		t.Fatal("restored client lost the administrator session", err)
	}
}

// TestLogoutEndsExportedSession 在服务器结束会话后，会忘记 Cookie 和凭证
func TestLogoutEndsExportedSession(t *testing.T) {
	client, _ := sessionClient(t)

	if _, err := client.PostAuthLogin(context.Background(), PostAuthLoginInput{}); err != nil {
		t.Fatal(err)
	}

	if err := post(client, "/admin-auth/elevate"); err != nil {
		t.Fatal(err)
	}

	// 相同的管理员路由可以接受带有尾斜杠的路径，并且仅针对自己的会话结束
	if err := post(client, "/admin-auth/logout/"); err != nil {
		t.Fatal("administrator logout did not use the current proof", err)
	}
	if state := client.Session(); len(state.Cookies) != 1 || len(state.CSRFTokens) != 1 || state.CSRFTokens[Account] == "" {
		t.Fatal("administrator logout did not retain just the account session")
	}
	if err := post(client, "/admin-auth/elevate"); err != nil {
		t.Fatal(err)
	}

	if _, err := client.PostAuthLogout(context.Background(), PostAuthLogoutInput{}); err != nil {
		t.Fatal(err)
	}

	if state := client.Session(); len(state.Cookies) != 0 || len(state.CSRFTokens) != 0 {
		t.Fatal("ended session remained exportable")
	}
}

// TestSessionRotationIgnoresEarlierRead 在续订过程中，会检查导出数据以及晚些时候读取的数据
func TestSessionRotationIgnoresEarlierRead(t *testing.T) {
	started, headers := make(chan struct{}), make(chan struct{})
	finishRead, finishRenewal := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			close(started)
			<-finishRead
			io.WriteString(w, `{"code":200,"data":{"csrf_token":"before"}}`)
			return
		}

		http.SetCookie(w, &http.Cookie{Name: "cerunite-account", Value: "after", Path: "/"})
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(headers)
		<-finishRenewal
		io.WriteString(w, `{"code":200,"data":{"csrf_token":"after"}}`)
	}))
	defer server.Close()

	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://account.example", AllowLocalHTTP: true,
		Session: &SessionState{Origin: server.URL, Cookies: []SessionCookie{{Name: "cerunite-account", Value: "before", Path: "/"}},
			CSRFTokens: map[Audience]string{Account: "before"}}})
	if err != nil {
		t.Fatal(err)
	}

	// 在新的 Cookie 和凭证发布之前，保持旧的读取状态
	read, renewal := make(chan error, 1), make(chan error, 1)
	go func() { read <- client.Request(context.Background(), "GET", "/auth/session", nil, nil) }()
	<-started
	go func() { renewal <- post(client, "/auth/reauth") }()
	<-headers
	before := client.Session()
	close(finishRenewal)
	renewalErr := <-renewal
	close(finishRead)
	readErr := <-read
	after := client.Session()
	if renewalErr != nil || readErr != nil || len(before.Cookies) != 1 || before.Cookies[0].Value != "before" || before.CSRFTokens[Account] != "before" ||
		len(after.Cookies) != 1 || after.Cookies[0].Value != "after" || after.CSRFTokens[Account] != "after" {
		t.Fatal("session export did not retain matching cookies and proofs", renewalErr, readErr)
	}
}

// sessionResultReader 检查客户端状态，作为调用者解码响应
type sessionResultReader func() error

// UnmarshalJSON 调用外部传入的会话检查函数
func (read sessionResultReader) UnmarshalJSON(_ []byte) error { return read() }

// TestSessionAvailableDuringDecoding 使用调用者结果解码器中的新会话
func TestSessionAvailableDuringDecoding(t *testing.T) {
	client, _ := sessionClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	read := sessionResultReader(func() error {
		return client.Request(ctx, http.MethodPost, "/account/password", struct{}{}, nil)
	})
	if err := client.Request(ctx, http.MethodPost, "/auth/login", struct{}{}, &read); err != nil {
		t.Fatal("the caller could not use the newly issued session", err)
	}
}

// TestSessionRestoreValidation 拒绝来自其他来源的州数据以及格式错误的条目
func TestSessionRestoreValidation(t *testing.T) {
	const origin = "https://api.example.com"

	for name, state := range map[string]SessionState{
		"origin":       {Origin: "https://other.example.com"},
		"cookie name":  {Origin: origin, Cookies: []SessionCookie{{Name: "bad name", Value: "v", Path: "/"}}},
		"cookie value": {Origin: origin, Cookies: []SessionCookie{{Name: "session", Value: "a;b", Path: "/"}}},
		"cookie path":  {Origin: origin, Cookies: []SessionCookie{{Name: "session", Value: "v", Path: "relative"}}},
		"audience":     {Origin: origin, CSRFTokens: map[Audience]string{"other": "proof"}},
		"proof":        {Origin: origin, CSRFTokens: map[Audience]string{Account: "line\nbreak"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := New(Config{Origin: origin, FrontendOrigin: "https://accounts.example", Session: &state})
			var details *sdkerrors.ContextError

			if !errors.Is(err, sdkerrors.ErrAPIInput) || !errors.As(err, &details) || details.Operation != "session" || details.ResourceID == "" {
				t.Fatal("invalid session state was accepted", err)
			}
		})
	}
}
