package personal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestPersonalMetadataIDEncoding 验证个人元数据 ID 编码
func TestPersonalMetadataIDEncoding(t *testing.T) {
	const id = "https://client.example/oauth/metadata?version=1&key=a%2Fb"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.RawQuery != "" || r.URL.EscapedPath() != fmt.Sprintf("/personal/v1/apps/%s", url.PathEscape(id)) {
			t.Error("dynamic ID escaped its route parameter", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: fmt.Sprintf("pat_%s", strings.Repeat("a", 43)), AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = client.RevokeApp(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if err = client.RevokeSession(context.Background(), id); err == nil {
		t.Fatal("URL accepted as session ID")
	}
}
