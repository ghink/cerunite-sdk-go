package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

type inputFailureCase struct {
	name, operation, resource string
	call                      func() error
}

// configurationFailureCases 列出被拒绝的客户端设置，以及每次失败时的相关上下文信息
func configurationFailureCases() []inputFailureCase {
	return []inputFailureCase{
		{"origin", "origin", "", func() error { _, err := New(Config{Origin: "http://example.com"}); return err }},
		{"frontend origin", "frontend_origin", "", func() error {
			_, err := New(Config{Origin: "https://api.example.com", FrontendOrigin: "https://example.com/path"})
			return err
		}},
	}
}

// requestFailureCases 列出被拒绝的请求及其每个失败的上下文信息
func requestFailureCases(client *Client) []inputFailureCase {
	ctx := context.Background()
	return []inputFailureCase{
		{"path", "path", "", func() error { return client.Request(ctx, "GET", "/../user", nil, nil) }},
		{"method", "method", "", func() error { return client.Request(ctx, "TRACE", "/user/me", nil, nil) }},
		{"body with GET", "body", "", func() error { return client.Request(ctx, "GET", "/user/me", struct{}{}, nil) }},
		{"body size", "body_size", "", func() error { return client.Upload(ctx, "/account/avatar", make([]byte, (8<<20)+1), nil) }},
		{"unknown operation", "operation", "missing", func() error { return client.Call(ctx, Operation("missing"), Arguments{}, nil) }},
		{"path parameter", "path_parameter", "uid", func() error {
			return client.Call(ctx, OpGetAdminUsersByUID, Arguments{Params: map[string]string{"uid": "a/b"}}, nil)
		}},
		{"upload body", "body", string(OpPostAccountAvatar), func() error {
			return client.Call(ctx, OpPostAccountAvatar, Arguments{Body: "text"}, nil)
		}},
		{"download output", "output", string(OpGetAdminAuditExport), func() error {
			return client.Call(ctx, OpGetAdminAuditExport, Arguments{}, &struct{}{})
		}},
	}
}

// TestInputFailureContext 标识无效请求中被拒绝的设置、参数或操作
func TestInputFailureContext(t *testing.T) {
	client, err := New(Config{Origin: "https://api.example.com", FrontendOrigin: "https://accounts.example"})

	if err != nil {
		t.Fatal(err)
	}

	for _, item := range append(configurationFailureCases(), requestFailureCases(client)...) {
		t.Run(item.name, func(t *testing.T) {
			err := item.call()
			var details *sdkerrors.ContextError

			if !errors.Is(err, sdkerrors.ErrAPIInput) || !errors.As(err, &details) {
				t.Fatal("input failure lost its category or context", err)
			}

			if details.Operation != item.operation || details.ResourceID != item.resource {
				t.Fatal("input failure reported the wrong context", details.Operation, details.ResourceID)
			}
		})
	}
}

// TestInputFailureCauses 保留被拒绝输入的验证和编码原因
func TestInputFailureCauses(t *testing.T) {
	_, err := New(Config{Origin: "http://example.com"})

	if !errors.Is(err, sdkerrors.ErrAPIInput) || !errors.Is(err, sdkerrors.ErrHTTPSRequired) {
		t.Fatal("origin failure lost its validation cause", err)
	}

	client, err := New(Config{Origin: "https://api.example.com", FrontendOrigin: "https://accounts.example"})

	if err != nil {
		t.Fatal(err)
	}

	err = client.Request(context.Background(), "POST", "/auth/login", map[string]any{"unsupported": make(chan int)}, nil)
	var details *sdkerrors.ContextError
	var cause *json.UnsupportedTypeError

	if !errors.Is(err, sdkerrors.ErrAPIInput) || !errors.As(err, &details) || details.Operation != "body" || !errors.As(err, &cause) {
		t.Fatal("encoding failure lost its stage or cause", err)
	}
}

// committedServer 响应每个请求时返回 HTTP 200 状态码以及选定的响应体内容
func committedServer(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, body) }))
}

// TestCommittedResponseFailures 在请求执行失败且无法解码时，保留 HTTP 状态信息和原因
func TestCommittedResponseFailures(t *testing.T) {
	for _, item := range []struct {
		name, body, operation string
		code                  int
	}{
		{"mismatched data", `{"code":200,"data":{"ok":"DO_NOT_ECHO"}}`, "response_data", 200},
		{"malformed envelope", `{"code":200,"data":`, "response_envelope", 0},
		{"missing data", `{"code":200}`, "response_envelope", 0},
	} {
		t.Run(item.name, func(t *testing.T) {
			server := committedServer(item.body)
			defer server.Close()
			client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

			if err != nil {
				t.Fatal(err)
			}

			_, err = client.PostAccountLogoutAll(context.Background(), PostAccountLogoutAllInput{})
			var failure *Error
			var details *sdkerrors.ContextError

			if !errors.Is(err, sdkerrors.ErrAPIResponse) || !errors.As(err, &failure) || failure.Status != 200 || failure.Code != item.code {
				t.Fatal("committed response failure lost its status", err)
			}

			if !errors.As(err, &details) || details.Operation != item.operation {
				t.Fatal("committed response failure lost its stage", err)
			}

			if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "DO_NOT_ECHO") {
				t.Fatal("committed response failure exposed response text")
			}
		})
	}
}

// TestCommittedResponseCause 在响应类别下暴露解码错误
func TestCommittedResponseCause(t *testing.T) {
	server := committedServer(`{"code":200,"data":{"ok":"text"}}`)
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	var result MutationResult
	err = client.Request(context.Background(), "POST", "/account/logout-all", nil, &result)
	var cause *json.UnmarshalTypeError

	if !errors.As(err, &cause) || cause.Field != "ok" {
		t.Fatal("decoding cause was not retained", err)
	}
}

// TestCreatedEnvelope 接受匹配的状态和更早的成功代码
func TestCreatedEnvelope(t *testing.T) {
	response := &http.Response{StatusCode: http.StatusCreated}
	for _, code := range []int{201, 200, 202} {
		var result MutationResult
		body := fmt.Appendf(nil, `{"code":%d,"data":{"ok":true}}`, code)
		err := decode(response, body, &result)
		if code == 202 {
			if !errors.Is(err, sdkerrors.ErrAPIRejected) {
				t.Fatal("mismatched success status was accepted", err)
			}
		} else if err != nil || !result.OK {
			t.Fatalf("created envelope with code %d was not decoded: %v", code, err)
		}
	}
}
