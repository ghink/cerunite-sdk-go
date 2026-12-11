package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHTMLOnlyMailTemplate 检查管理请求能省略纯文本，并完整读回较大的 HTML 模板
func TestHTMLOnlyMailTemplate(t *testing.T) {
	markup := "<p>{{code}}</p>"
	var content strings.Builder
	content.WriteString(markup)
	content.WriteString(strings.Repeat("&", 1536<<10))
	stored := content.String()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Templates map[string]map[string]string `json:"code_mail_templates"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		input := request.Templates["en"]
		if _, present := input["body"]; present || input["html"] != markup {
			t.Error("HTML-only template changed in transit")
		}

		// 标准 JSON 编码器会把每个与号转义为六个字节
		output := InstanceSettings{CodeMailTemplates: map[string]MailTemplate{"en": {Subject: "Code", Html: &stored}}}
		if err := json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": output}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}

	templates := map[string]MailTemplateInput{"en": {Subject: "Code", Html: &markup}}
	result, err := client.PatchAdminSettings(context.Background(), PatchAdminSettingsInput{Body: PatchAdminSettingsBody{CodeMailTemplates: &templates}})
	if err != nil {
		t.Fatal(err)
	}
	if actual := result.CodeMailTemplates["en"].Html; actual == nil || *actual != stored {
		t.Fatal("HTML template changed in the response")
	}
}

// TestApplicationPatchPresence 保留生成的代码中省略的值以及明确的 false 或空值
func TestApplicationPatchPresence(t *testing.T) {
	var received map[string]json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/admin/clients/application" {
			t.Error("unexpected application operation")
		}

		received = nil

		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Error(err)
		}

		io.WriteString(w, `{"code":200,"data":{}}`)
	}))
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	// 通过生成的 HTTP 操作来设置可选值
	name, disabled, redirects := "Renamed", false, []string{}

	for _, scenario := range []struct {
		name string
		body ApplicationUpdateInput
		want string
	}{
		{"empty", ApplicationUpdateInput{}, `{}`},
		{"name only", ApplicationUpdateInput{Name: &name}, `{"name":"Renamed"}`},
		{"explicit zero values", ApplicationUpdateInput{Disabled: &disabled, PostLogoutRedirectURIs: &redirects},
			`{"disabled":false,"post_logout_redirect_uris":[]}`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			_, err := client.PatchAdminClientsByID(context.Background(), PatchAdminClientsByIDInput{ID: "application", Body: scenario.body})
			encoded, marshalErr := json.Marshal(received)

			if err != nil || marshalErr != nil || string(encoded) != scenario.want {
				t.Fatal("partial application body changed in transit", err, marshalErr)
			}
		})
	}
}
