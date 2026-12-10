package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
