package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// exportServer 拒绝具有选定状态和内容的审计导出
func exportServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/admin/audit/export" || r.Header.Get("Accept") != "text/csv" {
			t.Error("unexpected export request")
		}

		w.Header().Set("Retry-After", "30")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
}

// TestDownloadRejectionEnvelope 保留被拒绝出口的状态、稳定密钥、代码以及公共信息
func TestDownloadRejectionEnvelope(t *testing.T) {
	server := exportServer(t, 403, `{"code":403,"error_key":"reauthentication_required","msg":"Verify your identity again","data":null}`)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	for name, export := range map[string]func() ([]byte, error){
		"download": func() ([]byte, error) { return client.Download(context.Background(), "/admin/audit/export") },
		"binding": func() ([]byte, error) {
			return client.GetAdminAuditExport(context.Background(), GetAdminAuditExportInput{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := export()
			var failure *Error

			if body != nil || !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) {
				t.Fatal("refused export lost its category", err)
			}

			if failure.Status != 403 || failure.Code != 403 || failure.ErrorKey != "reauthentication_required" ||
				failure.PublicMessage != "Verify your identity again" || failure.RetryAfter != 30*time.Second {
				t.Fatal("refused export lost its envelope")
			}

			if strings.Contains(err.Error(), "Verify") {
				t.Fatal("public message entered the error text")
			}
		})
	}
}

// TestDownloadRejectionWithoutEnvelope 当拒绝响应没有 JSON 包裹时，回退到 HTTP 状态
func TestDownloadRejectionWithoutEnvelope(t *testing.T) {
	for _, body := range []string{"", "<html>bad gateway</html>", `{"code":"text"}`, `{"code":502}`} {
		server := exportServer(t, 502, body)
		client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

		if err != nil {
			t.Fatal(err)
		}

		_, err = client.Download(context.Background(), "/admin/audit/export")
		server.Close()
		var failure *Error

		if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) || failure.Status != 502 || failure.Code != 0 || failure.ErrorKey != "" {
			t.Fatal("refusal without an envelope lost its status", body, err)
		}
	}
}
