package management

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestMetadataConsentRevocation 在允许的撤销路由中保留客户端 URL 标识符
func TestMetadataConsentRevocation(t *testing.T) {
	const id = "https://client.example/oauth/metadata?version=1&key=a%2Fb"
	path := fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape(id))
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/management/token" {
			json.NewEncoder(w).Encode(map[string]any{"access_token": managementFixtureValue("mgt_", 3), "token_type": "Bearer", "expires_in": 300,
				"scope": "management"})
			return
		}
		if r.Method != http.MethodDelete || r.URL.EscapedPath() != fmt.Sprintf("/management/v1%s", path) || r.URL.RawQuery != "" {
			t.Error("metadata identifier escaped its route parameter")
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client, err := New(Config{APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2),
		AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}

	// 通过管理客户端对原始 URL 进行往返操作
	var result struct{ OK bool }
	if err = client.Do(context.Background(), http.MethodDelete, path, nil, &result); err != nil || !result.OK {
		t.Fatal("metadata consent revocation failed", err)
	}

	// 将 URL 标识符限制在特定操作及其参数范围内
	for _, invalid := range []string{
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape(url.PathEscape(id))),
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape("http://client.example/metadata")),
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape("https://user:password@client.example/metadata")),
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape("https://client.example/metadata#fragment")),
		"/users/abcdefgh1234/apps/%2e%2e",
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape("client/../settings")),
		fmt.Sprintf("/users/abcdefgh1234/apps/%s", url.PathEscape(url.PathEscape("client/settings"))),
		fmt.Sprintf("/users/abcdefgh1234/sessions/%s", url.PathEscape(id)),
		fmt.Sprintf("/users/%s/apps/client", url.PathEscape(id)),
		fmt.Sprintf("/clients/%s", url.PathEscape(id)),
		fmt.Sprintf("%s/extra", path),
		fmt.Sprintf("%s?extra=1", path),
	} {
		if err = client.Do(context.Background(), http.MethodDelete, invalid, nil, nil); !errors.Is(err, sdkerrors.ErrUnsupportedManagementOperation) {
			t.Fatal("unsafe or unrelated metadata parameter accepted", invalid, err)
		}
	}

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch} {
		if err = client.Do(context.Background(), method, path, nil, nil); !errors.Is(err, sdkerrors.ErrUnsupportedManagementOperation) {
			t.Fatal("metadata identifier escaped its permitted operation", method)
		}
	}
	if calls != 2 {
		t.Fatal("rejected input reached the transport", calls)
	}
}
