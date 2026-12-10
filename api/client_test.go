package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// sessionServer 生成一个会话 Cookie，并验证哪些客户端和凭证被分配到各个路由
func sessionServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "https://accounts.example" || r.Header.Get("Accept-Language") != "en" {
			t.Error("missing session headers")
		}

		switch r.URL.Path {
		case "/api/v1/auth/session":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "private", Path: "/"})
			io.WriteString(w, `{"code":200,"data":{"csrf_token":"proof","user":null}}`)
		case "/api/v1/admin/users/user id":
			if r.Header.Get("X-CSRF-Token") != "admin-proof" {
				t.Error("wrong CSRF audience")
			}

			cookie, err := r.Cookie("session")

			if err != nil || cookie.Value != "private" {
				t.Error("missing isolated session")
			}

			io.WriteString(w, `{"code":200,"data":{"user":{"uid":"user id","display_name":"Name"}}}`)
		case "/api/v1/user/me":
			if _, err := r.Cookie("session"); err == nil {
				t.Error("session shared between clients")
			}

			io.WriteString(w, `{"code":200,"data":{"uid":"separate"}}`)
		}
	}))
}

// TestSessionIsolation 验证 Cookie、CSRF 受众以及生成的结果模型
func TestSessionIsolation(t *testing.T) {
	server := sessionServer(t)
	defer server.Close()
	cfg := Config{
		Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true, Language: func() string { return "en" },
		CSRFToken: func(a Audience) string { return fmt.Sprintf("%s-proof", string(a)) },
	}
	client, err := New(cfg)

	if err != nil {
		t.Fatal(err)
	}

	session, err := Call[SessionResult](context.Background(), client, OpGetAuthSession, Arguments{})

	if err != nil || session.User != nil || session.CSRFToken != "proof" {
		t.Fatalf("session result: %v", err)
	}

	detail, err := client.GetAdminUsersByUID(context.Background(), GetAdminUsersByUIDInput{UID: "user id"})

	if err != nil || detail.User.UID != "user id" {
		t.Fatalf("user result: %v", err)
	}

	// 第二个客户端在没有第一个客户端会话的情况下启动
	separate, err := New(cfg)

	if err != nil {
		t.Fatal(err)
	}

	if err := separate.Request(context.Background(), "GET", "/user/me", nil, nil); err != nil {
		t.Fatal(err)
	}
}

// TestOriginAndPathBoundaries 在发送任何请求之前，拒绝来自不可信的来源和路径
func TestOriginAndPathBoundaries(t *testing.T) {
	for _, origin := range []string{"http://example.com", "https://example.com/", "https://user:pass@example.com", "https://example.com?x=1"} {
		if _, err := New(Config{Origin: origin}); !errors.Is(err, sdkerrors.ErrAPIInput) {
			t.Fatal("accepted invalid origin")
		}
	}

	for _, path := range []string{"//other/path", "/../user", "/%2e%2e/user", "/a%2fb", "/%252e%252e", "/a#fragment", "/a\\b"} {
		if validatePath("GET", path) == nil {
			t.Fatalf("accepted unsafe path %q", path)
		}
	}

	_, _, err := operationPath(OpGetAdminUsersByUID, Arguments{Params: map[string]string{"uid": "a/b"}})

	if !errors.Is(err, sdkerrors.ErrAPIInput) {
		t.Fatal("accepted path separator")
	}
}

// TestRawAPIPathLength 检查相对路径及其查询的 8192 字节限制
func TestRawAPIPathLength(t *testing.T) {
	for _, prefix := range []string{"/", "/admin/users?q="} {
		path := fmt.Sprint(prefix, strings.Repeat("a", 8192-len(prefix)))
		if err := validatePath("GET", path); err != nil {
			t.Fatal("8192-byte request was rejected", err)
		}
		if err := validatePath("GET", fmt.Sprintf("%sa", path)); !errors.Is(err, sdkerrors.ErrAPIInput) {
			t.Fatal("8193-byte request was not rejected", err)
		}
	}
}

// TestFrontendOriginIsRequired 拒绝省略的或同一源账号站点
func TestFrontendOriginIsRequired(t *testing.T) {
	const origin = "https://api.example"
	for _, supplied := range []string{"", origin, "https://API.example:443"} {
		_, err := New(Config{Origin: origin, FrontendOrigin: supplied})
		var detail *sdkerrors.ContextError
		if !errors.Is(err, sdkerrors.ErrAPIInput) || !errors.As(err, &detail) || detail.Operation != "frontend_origin" {
			t.Fatal("invalid account origin was not rejected during configuration", err)
		}
	}
}

// rejectingServer 重定向一条路由，并拒绝所有包含私有文本的其他请求
func rejectingServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/redirect" {
			http.Redirect(w, r, "/api/v1/secret", 302)
			return
		}

		if r.URL.Path == "/api/v1/secret" {
			t.Error("followed redirect")
		}

		w.WriteHeader(403)
		io.WriteString(w, `{"code":403,"data":null,"msg":"private credential"}`)
	}))
}

// TestProtocolBoundaries 验证重定向、清理拒绝和取消操作
func TestProtocolBoundaries(t *testing.T) {
	server := rejectingServer(t)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	err = client.Request(context.Background(), "POST", "/rejected", struct{}{}, nil)
	var protocol *Error

	if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &protocol) || protocol.Status != 403 || protocol.Code != 403 {
		t.Fatal("lost stable protocol failure")
	}

	if strings.Contains(err.Error(), "private") {
		t.Fatal("rejection text entered the error message")
	}

	if err = client.Request(context.Background(), "GET", "/redirect", nil, nil); err == nil {
		t.Fatal("accepted redirect")
	}

	// 一个被取消的请求会保留传输层类别和取消原因
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = client.Request(ctx, "GET", "/cancelled", nil, nil)

	if !errors.Is(err, context.Canceled) || !errors.Is(err, sdkerrors.ErrAPITransport) {
		t.Fatal("lost cancellation cause")
	}
}

// binaryServer 接受原始头像上传，提供审计导出文件，并检查查询编码
func binaryServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/avatar") {
			body, _ := io.ReadAll(r.Body)

			if string(body) != "image" || r.Header.Get("Content-Type") != "application/octet-stream" {
				t.Error("invalid upload")
			}

			io.WriteString(w, `{"code":200,"data":{"avatar_url":"/avatar/one"}}`)
			return
		}

		if r.URL.Path == "/api/v1/admin/audit/export" {
			io.WriteString(w, "id,event\n1,login\n")
			return
		}

		if r.URL.Query().Get("q") != "a&b" {
			t.Error("invalid query encoding")
		}

		io.WriteString(w, `{"code":200,"data":{"items":[],"total":0}}`)
	}))
}

// TestBinaryAndQueryOperations 验证原始上传、下载和查询编码数据
func TestBinaryAndQueryOperations(t *testing.T) {
	server := binaryServer(t)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	var result map[string]string
	upload := Arguments{
		Params: map[string]string{"uid": "one"}, Body: []byte("image"),
		Query: url.Values{"expected_updated_at": {"2026-11-19T08:00:00Z"}},
	}

	if err = client.Call(context.Background(), OpPostAdminUsersByUIDAvatar, upload, &result); err != nil || result["avatar_url"] == "" {
		t.Fatalf("upload failed: %v", err)
	}

	body, err := client.Download(context.Background(), "/admin/audit/export")

	if err != nil || !strings.Contains(string(body), "login") {
		t.Fatal("download failed")
	}

	page, err := Call[Page[AdminUser]](context.Background(), client, OpGetAdminUsers, Arguments{Query: url.Values{"q": {"a&b"}}})

	if err != nil || page.Total != 0 {
		t.Fatal("page failed")
	}

	data, err := json.Marshal(JSONValue(`{"safe":true}`))

	if err != nil || string(data) != `{"safe":true}` {
		t.Fatal("raw JSON encoding lost")
	}
}

// TestElevationAudience 在管理员提升过程中验证账号凭证
func TestElevationAudience(t *testing.T) {
	for _, path := range []string{"/admin-auth/elevate", "/admin-auth/totp", "/admin-auth/passkey/begin", "/admin-auth/passkey/finish"} {
		if audience(path) != Account {
			t.Fatal("elevation requires account proof")
		}
	}

	for _, path := range []string{"/admin/users", "/admin-auth/session?view=all", "/admin-auth/logout", "/admin-auth/reauth", "/admin-auth/reauth/code"} {
		if audience(path) != Admin {
			t.Fatal("administration requires administrator proof")
		}
	}
}

// assertProtocolErrorKey 解码一个被拒绝的包裹，并检查保留的分类信息
func assertProtocolErrorKey(t *testing.T, value any, want string) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"code": 403, "data": nil, "error_key": value})

	if err != nil {
		t.Fatal(err)
	}

	err = decode(&http.Response{StatusCode: 403}, body, nil)
	var failure *Error

	if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) || failure.ErrorKey != want || failure.Code != 403 || failure.Status != 403 {
		t.Fatal("protocol error classification was lost")
	}

	wrapped := sdkerrors.WithContext(err, "account.update")

	if !errors.Is(wrapped, sdkerrors.ErrAPIRejected) || !errors.As(wrapped, &failure) || failure.ErrorKey != want {
		t.Fatal("wrapped protocol error classification was lost")
	}
}

// TestProtocolErrorKeys 保留稳定的重新认证密钥，但不接受任意文本
func TestProtocolErrorKeys(t *testing.T) {
	for _, test := range []struct {
		name  string
		value any
		want  string
	}{
		{"reauthentication", "reauthentication_required", "reauthentication_required"},
		{"passkey", "passkey_reauthentication_required", "passkey_reauthentication_required"},
		{"legacy", nil, ""},
		{"incorrect type", 123, ""},
		{"private text", "https://private.example/token", ""},
		{"upper case", "PRIVATE", ""},
		{"overlong", strings.Repeat("a", 65), ""},
	} {
		t.Run(test.name, func(t *testing.T) { assertProtocolErrorKey(t, test.value, test.want) })
	}
}
