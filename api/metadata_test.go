package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestMetadataClientRevocation 在已注册和直接请求中保留元数据标识符字节
func TestMetadataClientRevocation(t *testing.T) {
	const id = "https://client.example/oauth/metadata?version=1&key=a%2Fb"
	want := ""
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodDelete || r.URL.EscapedPath() != fmt.Sprintf("/api/v1%s", want) || r.URL.RawQuery != "" {
			t.Error("metadata identifier escaped its route parameter")
		}
		io.WriteString(w, `{"code":200,"data":{"ok":true}}`)
	}))
	defer server.Close()

	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// 使用相同的标识符进行账号和管理员撤销操作
	want = fmt.Sprintf("/account/apps/%s", url.PathEscape(id))
	if _, err = client.DeleteAccountAppsByID(ctx, DeleteAccountAppsByIDInput{ID: id}); err != nil {
		t.Fatal(err)
	}
	if err = client.Request(ctx, http.MethodDelete, want, nil, nil); err != nil {
		t.Fatal(err)
	}
	want = fmt.Sprintf("/admin/users/user/apps/%s", url.PathEscape(id))
	if _, err = client.DeleteAdminUsersByUIDAppsByID(ctx, DeleteAdminUsersByUIDAppsByIDInput{UID: "user", ID: id}); err != nil {
		t.Fatal(err)
	}

	// 拒绝超出其确切撤销路由的 URL 标识符
	for _, path := range []string{
		fmt.Sprintf("/account/sessions/%s", url.PathEscape(id)),
		fmt.Sprintf("/admin/users/%s/apps/client", url.PathEscape(id)),
		fmt.Sprintf("/account/apps/%s", url.PathEscape("https://user:password@client.example/metadata")),
		fmt.Sprintf("/account/apps/%s", url.PathEscape("http://client.example/metadata")),
		fmt.Sprintf("/account/apps/%s", url.PathEscape("https://client.example/metadata#fragment")),
		fmt.Sprintf("/account/apps/%s", url.PathEscape(url.PathEscape(id))),
		"/account/apps/%2e%2e",
	} {
		if err = client.Request(ctx, http.MethodDelete, path, nil, nil); !errors.Is(err, sdkerrors.ErrAPIInput) {
			t.Fatal("unsafe or unrelated parameter accepted", path)
		}
	}

	if err = client.Request(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/account/apps/%s", url.PathEscape(id)),
		nil,
		nil,
	); !errors.Is(err, sdkerrors.ErrAPIInput) || calls != 3 {
		t.Fatal("metadata exception escaped its operation")
	}
}
