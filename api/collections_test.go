package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// encodedFields 对请求值进行编码，并返回其顶级 JSON 字段
func encodedFields(t *testing.T, value any) map[string]string {
	t.Helper()
	raw, err := json.Marshal(value)

	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage

	if err = json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}

	result := map[string]string{}

	for name, field := range fields {
		result[name] = string(field)
	}

	return result
}

// TestRequiredCollectionsEncodeEmpty 如果请求集合中缺少必需的字段，则将这些请求集合视为空集合
func TestRequiredCollectionsEncodeEmpty(t *testing.T) {
	for _, item := range []struct {
		name  string
		value any
		want  map[string]string
	}{
		{"application", ApplicationInput{}, map[string]string{"redirect_uris": "[]", "post_logout_redirect_uris": "[]"}},
		{"application pointer", &ApplicationInput{}, map[string]string{"redirect_uris": "[]"}},
		{"connector", ConnectorInput{}, map[string]string{"configuration": "{}", "secrets": "{}"}},
		{"impersonation", PostAdminUsersByUIDImpersonationsBody{}, map[string]string{"scopes": "[]"}},
		{"populated", ApplicationInput{RedirectURIs: []string{"https://app.example/callback"}}, map[string]string{
			"redirect_uris": `["https://app.example/callback"]`, "post_logout_redirect_uris": "[]"}},
	} {
		t.Run(item.name, func(t *testing.T) {
			fields := encodedFields(t, item.value)

			for name, want := range item.want {
				if fields[name] != want {
					t.Fatal("required collection was not encoded as expected", name, fields[name])
				}
			}
		})
	}
}

// TestOptionalCollectionsStayAbsent 保留可选的集合字段不变，其他字段保持不变
func TestOptionalCollectionsStayAbsent(t *testing.T) {
	name := "Example"
	fields := encodedFields(t, ApplicationInput{Name: name, Kind: "public"})

	if fields["name"] != `"Example"` || fields["kind"] != `"public"` {
		t.Fatal("scalar fields changed during encoding")
	}

	if _, present := fields["name_i18n"]; present {
		t.Fatal("absent optional collection was transmitted")
	}

	if update := encodedFields(t, ApplicationUpdateInput{Name: &name}); len(update) != 1 {
		t.Fatal("partial update transmitted absent collections", update)
	}
}

// TestRequiredCollectionsOnTheWire 以空列表形式发送应用程序，不包含重定向地址
func TestRequiredCollectionsOnTheWire(t *testing.T) {
	var received map[string]json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Error(err)
		}

		io.WriteString(w, `{"code":200,"data":{"client_id":"app","kind":"public"}}`)
	}))
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	input := PostAdminClientsInput{Body: ApplicationInput{Name: "Public application", Kind: "public"}}

	if _, err = client.PostAdminClients(context.Background(), input); err != nil {
		t.Fatal(err)
	}

	if string(received["redirect_uris"]) != "[]" || string(received["post_logout_redirect_uris"]) != "[]" {
		t.Fatal("required collection reached the server as null", string(received["redirect_uris"]))
	}
}
