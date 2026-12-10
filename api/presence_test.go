package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestSettingsCollectionPresence 保留在协议中省略、为空和已填充的补丁
func TestSettingsCollectionPresence(t *testing.T) {
	var received map[string]json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/admin/settings" {
			t.Error("unexpected settings operation")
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

	// 确保缺失的集合仍然被忽略
	input := PatchAdminSettingsInput{}
	input.Body.ExpectedRevision = 5
	if _, err = client.PatchAdminSettings(context.Background(), input); err != nil || len(received) != 1 {
		t.Fatal("omitted fields were transmitted", err, received)
	}

	// 在清除设置时发送明确的空集合
	domains := []string{}
	translations := map[string]string{}
	input.Body.AllowedEmailDomains = &domains
	input.Body.BlockedEmailDomains = &domains
	input.Body.BlockWords = &domains
	input.Body.BrandNameI18n = &translations
	if _, err = client.PatchAdminSettings(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"allowed_email_domains", "blocked_email_domains", "block_words"} {
		if string(received[field]) != "[]" {
			t.Error("explicitly empty collection was lost", field)
		}
	}
	if string(received["brand_name_i18n"]) != "{}" {
		t.Fatal("explicitly empty map was lost")
	}

	domains = []string{"example.test"}
	translations["en"] = "Account centre"
	if _, err = client.PatchAdminSettings(context.Background(), input); err != nil || string(received["allowed_email_domains"]) != `["example.test"]` ||
		string(received["brand_name_i18n"]) != `{"en":"Account centre"}` {
		t.Fatal("populated collection was changed", err)
	}
}

// TestNullableCollections 在需要不可空的响应字段中保留明确的空值
func TestNullableCollections(t *testing.T) {
	raw, err := json.Marshal(AccountApplication{})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || string(fields["name_i18n"]) != "null" {
		t.Fatal("nullable collection no longer represents null")
	}
}
