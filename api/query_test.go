package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// queryServer 记录每个请求的原始查询，并以空结果进行响应
func queryServer(received *string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*received = r.URL.RawQuery
		io.WriteString(w, `{"code":200,"data":{}}`)
	}))
}

// TestRegisteredQueryValidation 在传输之前拒绝不支持或缺失的过滤器
func TestRegisteredQueryValidation(t *testing.T) {
	cases := []struct {
		operation Operation
		input     Arguments
	}{
		{OpGetAdminAudit, Arguments{Query: url.Values{"actor": {"some-user"}}}},
		{OpGetAdminUsers, Arguments{Query: url.Values{"page": {"1", "2"}}}},
		{OpGetPublicConfig, Arguments{Query: url.Values{"q": {"unexpected"}}}},
		{OpDeleteAdminUsersByUIDAvatar, Arguments{Params: map[string]string{"uid": "abc123456789"}}},
	}
	var client Client
	for _, item := range cases {
		if err := client.Call(context.Background(), item.operation, item.input, nil); !errors.Is(err, sdkerrors.ErrAPIInput) {
			t.Errorf("%s did not reject the invalid query: %v", item.operation, err)
		}
	}
}

// TestTypedQueryEncoding 以协议名称的形式发送提供的查询字段，并省略缺失的字段
func TestTypedQueryEncoding(t *testing.T) {
	var received string
	server := queryServer(&received)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	page, search, admin, disabled := int64(2), "a&b", true, false
	size, sort := int64(50), GetAdminUsersSortNameAscending
	filter := GetAdminUsersQuery{Page: &page, Q: &search, Admin: &admin, Disabled: &disabled, PageSize: &size, Sort: &sort}

	if _, err = client.GetAdminUsers(context.Background(), GetAdminUsersInput{Query: filter}); err != nil {
		t.Fatal(err)
	}

	if received != "admin=true&disabled=false&page=2&page_size=50&q=a%26b&sort=name_ascending" {
		t.Fatal("typed query was not encoded under its wire names", received)
	}

	if _, err = client.GetAdminUsers(context.Background(), GetAdminUsersInput{}); err != nil || received != "" {
		t.Fatal("absent query fields were transmitted", received, err)
	}
}

// TestAvatarRevisionQuery 携带观察到的更新时间，头像由管理员更改，需要管理员操作
func TestAvatarRevisionQuery(t *testing.T) {
	var received string
	server := queryServer(&received)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	observed := "2026-01-02T03:04:05.123456789Z"
	revision := PostAdminUsersByUIDAvatarQuery{ExpectedUpdatedAt: observed}
	upload := PostAdminUsersByUIDAvatarInput{UID: "abc123456789", Query: revision, Body: []byte("image")}

	if _, err = client.PostAdminUsersByUIDAvatar(context.Background(), upload); err != nil {
		t.Fatal(err)
	}

	if received != "expected_updated_at=2026-01-02T03%3A04%3A05.123456789Z" {
		t.Fatal("observed update time was not transmitted unchanged", received)
	}

	removal := DeleteAdminUsersByUIDAvatarInput{UID: "abc123456789", Query: DeleteAdminUsersByUIDAvatarQuery{ExpectedUpdatedAt: observed}}

	if _, err = client.DeleteAdminUsersByUIDAvatar(context.Background(), removal); err != nil || received == "" {
		t.Fatal("avatar removal lost its observed update time", err)
	}
}
