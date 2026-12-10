package management

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// rejectingManagementServer 拒绝每个具有自身状态和实体的管理端点
func rejectingManagementServer(tokenStatus *atomic.Int32, tokenBody *atomic.Value) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/management/token":
			w.WriteHeader(int(tokenStatus.Load()))
			w.Write([]byte(tokenBody.Load().(string)))
		case "/management/revoke":
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"error":"temporarily_unavailable"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"code":401,"msg":"DO_NOT_ECHO","data":null,"error":"invalid_client"}`))
		}
	}))
}

// assertManagementRejection 检查拒绝的端点阶段、状态和 OAuth 代码
func assertManagementRejection(t *testing.T, err error, stage string, status int, code string) {
	t.Helper()
	var failure *Error
	var details *sdkerrors.ContextError

	if !errors.Is(err, sdkerrors.ErrManagementRejected) || !errors.As(err, &failure) || !errors.As(err, &details) {
		t.Fatal("management rejection lost its category or context", err)
	}

	if details.Operation != stage || failure.Status != status || failure.Code != code {
		t.Fatal("management rejection reported the wrong endpoint or code", details.Operation, failure.Status, failure.Code)
	}

	if strings.Contains(err.Error(), "DO_NOT_ECHO") || strings.Contains(err.Error(), code) && code != "" {
		t.Fatal("management rejection exposed response text")
	}
}

// TestManagementRejectionStages 将令牌、资源和撤销拒绝区分开来，它们的状态是相同的
func TestManagementRejectionStages(t *testing.T) {
	var tokenStatus atomic.Int32
	var tokenBody atomic.Value
	tokenStatus.Store(401)
	tokenBody.Store(`{"error":"invalid_client"}`)
	server := rejectingManagementServer(&tokenStatus, &tokenBody)
	defer server.Close()
	client, err := New(Config{
		APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2), AllowLocalHTTP: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	// 被资源拒绝的缓存令牌与被机器拒绝的凭据是不同的
	client.token, client.expires = managementFixtureValue("mgt_", 3), time.Now().Add(time.Hour)
	assertManagementRejection(t, client.Do(context.Background(), "GET", "/users", nil, nil), StageResource, 401, "")
	assertManagementRejection(t, client.Do(context.Background(), "GET", "/users", nil, nil), StageToken, 401, "invalid_client")

	tokenStatus.Store(429)
	tokenBody.Store(`{"error":"temporarily_unavailable"}`)
	assertManagementRejection(t, client.Do(context.Background(), "GET", "/users", nil, nil), StageToken, 429, "temporarily_unavailable")

	client.token = managementFixtureValue("mgt_", 4)
	assertManagementRejection(t, client.Close(context.Background()), StageRevocation, 503, "temporarily_unavailable")
}

// TestManagementProtocolCodeBounds 排除那些不是小写字母标识符的编码
func TestManagementProtocolCodeBounds(t *testing.T) {
	for body, want := range map[string]string{
		`{"error":"invalid_scope"}`:                                "invalid_scope",
		`{"error":"https://private.example/token"}`:                "",
		`{"error":"INVALID"}`:                                      "",
		fmt.Sprintf("{\"error\":\"%s\"}", strings.Repeat("a", 65)): "",
		`{"error":12}`:                                             "",
		`DO_NOT_ECHO`:                                              "",
		`{"error_description":"private","error":""}`:               "",
		`{"error":"invalid_client","extra":"private"}`:             "invalid_client",
	} {
		if got := managementRejection(400, "/management/token", []byte(body)).Code; got != want {
			t.Fatal("unexpected protocol code", body, got)
		}
	}

	if managementRejection(401, "/management/v1/users", []byte(`{"error":"invalid_client"}`)).Code != "" {
		t.Fatal("resource rejection exposed a protocol code")
	}
}
