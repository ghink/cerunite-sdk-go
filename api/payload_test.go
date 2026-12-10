package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestCataloguePayloadKinds 描述每个操作的请求和结果编码
func TestCataloguePayloadKinds(t *testing.T) {
	uploads, downloads := []string{}, []string{}

	for operation, definition := range catalogue {
		if definition.Response != PayloadJSON && definition.Response != PayloadBinary {
			t.Fatal("operation has no result kind", operation)
		}

		if definition.Method == "GET" && definition.Request != PayloadNone {
			t.Fatal("read operation declares a request body", operation)
		}

		if definition.Request == PayloadBinary {
			uploads = append(uploads, definition.Path)
		}

		if definition.Response == PayloadBinary {
			downloads = append(downloads, definition.Path)
		}
	}

	if len(uploads) != 2 || len(downloads) != 1 || downloads[0] != "/admin/audit/export" {
		t.Fatal("binary operations changed", uploads, downloads)
	}
}

// exportFixture 将审计导出格式转换为 CSV，并验证转发查询的结果
func exportFixture(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/admin/audit/export" || r.URL.Query().Get("event") != "auth.login" {
			t.Error("unexpected export request")
		}

		io.WriteString(w, "id,event\n1,auth.login\n")
	}))
}

// TestCallDownloadsRegisteredExport 通过每个已注册的内核点执行审计导出操作
func TestCallDownloadsRegisteredExport(t *testing.T) {
	server := exportFixture(t)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	event := "auth.login"
	arguments := Arguments{Query: url.Values{"event": {event}}}
	var direct []byte

	if err = client.Call(ctx, OpGetAdminAuditExport, arguments, &direct); err != nil || !strings.Contains(string(direct), "auth.login") {
		t.Fatal("registered export failed through the untyped call", err)
	}

	generic, err := Call[[]byte](ctx, client, OpGetAdminAuditExport, arguments)

	if err != nil || string(generic) != string(direct) {
		t.Fatal("registered export failed through the typed call", err)
	}

	bound, err := client.GetAdminAuditExport(ctx, GetAdminAuditExportInput{Query: GetAdminAuditExportQuery{Event: &event}})

	if err != nil || string(bound) != string(direct) {
		t.Fatal("registered export failed through its binding", err)
	}
}
