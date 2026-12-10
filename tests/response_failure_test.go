package sdk_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/api"
	"git.ghink.net/ghink/cerunite-sdk-go/management"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/personal"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestConfigurationPreservesURLCause 验证客户端是否将解析错误隐藏在安全文本中
func TestConfigurationPreservesURLCause(t *testing.T) {
	const origin = "https://issuer.example/%SECRET"
	_, apiFailure := api.New(api.Config{Origin: origin})
	_, machineFailure := management.New(management.Config{APIOrigin: origin})
	_, personalFailure := personal.New(personal.Config{APIOrigin: origin})

	for _, failure := range []struct {
		err      error
		category error
	}{
		{apiFailure, sdkerrors.ErrAPIInput},
		{machineFailure, sdkerrors.ErrInvalidManagementOrigin},
		{personalFailure, sdkerrors.ErrInvalidPersonalOrigin},
	} {
		var parser *url.Error
		if !errors.Is(failure.err, failure.category) || !errors.As(failure.err, &parser) {
			t.Fatal("origin validation lost its category or URL parse cause")
		}

		for _, format := range []string{"%v", "%#v", "%+v"} {
			if strings.Contains(fmt.Sprintf(format, failure.err), "SECRET") {
				t.Fatal("origin validation exposed private parse details")
			}
		}
	}
}

// TestRequestPreservesURLCause 验证路径是否格式正确，如果格式错误，回调将失败，同时不会丢失解析器错误
func TestRequestPreservesURLCause(t *testing.T) {
	ctx := context.Background()
	browser := new(api.Client)
	machine := new(management.Client)
	issuer := new(oidc.Client)
	_, callbackFailure := issuer.CompleteLogin(ctx, "https://account.example/%PRIVATE", "binding")

	for _, test := range []struct {
		failure, category error
		op                string
	}{
		{browser.Request(ctx, "GET", "/account/%PRIVATE", nil, nil), sdkerrors.ErrAPIInput, "path"},
		{machine.Do(ctx, "GET", "/users/%PRIVATE", nil, nil), sdkerrors.ErrUnsupportedManagementOperation, "management.path"},
		{callbackFailure, sdkerrors.ErrInvalidCallback, "callback.url"},
	} {
		var parser *url.Error
		operations := sdkerrors.Operations(test.failure)
		if !errors.Is(test.failure, test.category) || !errors.As(test.failure, &parser) || len(operations) != 1 || operations[0] != test.op {
			t.Fatal("request validation lost the parser cause or operation")
		}
		if strings.Contains(fmt.Sprintf("%#v", test.failure), "PRIVATE") || test.failure.Error() != test.category.Error() {
			t.Fatal("request validation exposed private parse details")
		}
	}
}

type responseReaderCase struct {
	name         string
	limit        int
	transport    error
	size         error
	resourceOnly bool
	call         func(*testing.T, *http.Client) error
}

type interruptedResponse struct {
	partial *strings.Reader
	cause   error
	closed  bool
}

// Read 在报告传输失败之前，先返回一个部分响应
func (b *interruptedResponse) Read(data []byte) (int, error) {
	if b.partial.Len() > 0 {
		return b.partial.Read(data)
	}
	return 0, b.cause
}

// Close 记录调用者释放了失败的响应体
func (b *interruptedResponse) Close() error {
	b.closed = true
	return nil
}

type responseTransport func(*http.Request) (*http.Response, error)

// RoundTrip 无需建立网络连接即可注入选定的响应
func (f responseTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// responseReaderCases 选择具有有限响应范围的公共操作读取器
func responseReaderCases() []responseReaderCase {
	return []responseReaderCase{
		{name: "api_json", limit: 8 << 20, transport: sdkerrors.ErrAPITransport, size: sdkerrors.ErrAPIResponse, call: readAPIResponse},
		{name: "api_upload", limit: 8 << 20, transport: sdkerrors.ErrAPITransport, size: sdkerrors.ErrAPIResponse, call: readUploadResponse},
		{name: "api_download", limit: 8 << 20, transport: sdkerrors.ErrAPITransport, size: sdkerrors.ErrAPIResponse, call: readDownloadResponse},
		{name: "management_token", limit: 1 << 20, transport: sdkerrors.ErrManagementRequestFailed, size: sdkerrors.ErrInvalidManagementResponseSize,
			call: readManagementResponse},
		{name: "management_resource", limit: 1 << 20, transport: sdkerrors.ErrManagementRequestFailed, size: sdkerrors.ErrInvalidManagementResponseSize,
			resourceOnly: true, call: readManagementResponse},
		{name: "personal_profile", limit: 1 << 20, transport: sdkerrors.ErrPersonalAPIRequestFailed, size: sdkerrors.ErrInvalidPersonalAPIResponseSize,
			call: readPersonalResponse},
	}
}

// responseClient 为某个公共操作提供响应标头和选定的主体内容
func responseClient(body io.ReadCloser, resourceOnly bool) *http.Client {
	return &http.Client{Transport: responseTransport(func(request *http.Request) (*http.Response, error) {
		responseBody := body
		if resourceOnly && request.URL.Path == "/management/token" {
			responseBody = io.NopCloser(strings.NewReader(fmt.Sprintf(
				"{\"access_token\":\"mgt_%s\",\"token_type\":\"Bearer\",\"expires_in\":300,\"scope\":\"management\"}",
				strings.Repeat("A", 43),
			)))
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: responseBody}, nil
	})}
}

// publicAPIClient 使用注入的响应传输方式创建一个 API 客户端
func publicAPIClient(t *testing.T, transport *http.Client) *api.Client {
	t.Helper()
	client, err := api.New(api.Config{Origin: "https://issuer.example", FrontendOrigin: "https://accounts.example", HTTPClient: transport})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// readAPIResponse 通过公共 API 客户端读取一个 JSON 数据包
func readAPIResponse(t *testing.T, transport *http.Client) error {
	t.Helper()
	return publicAPIClient(t, transport).Request(context.Background(), "GET", "/public/config", nil, nil)
}

// readUploadResponse 通过公共 API 客户端读取上传结果
func readUploadResponse(t *testing.T, transport *http.Client) error {
	t.Helper()
	return publicAPIClient(t, transport).Upload(context.Background(), "/account/avatar", []byte("image"), nil)
}

// readDownloadResponse 通过公共 API 客户端读取导出数据
func readDownloadResponse(t *testing.T, transport *http.Client) error {
	t.Helper()
	_, err := publicAPIClient(t, transport).Download(context.Background(), "/admin/audit/export")
	return err
}

// readManagementResponse 通过公共管理客户端读取令牌和资源响应
func readManagementResponse(t *testing.T, transport *http.Client) error {
	t.Helper()
	client, err := management.New(management.Config{
		APIOrigin: "https://issuer.example", ClientID: fmt.Sprintf("mc_%s", strings.Repeat("A", 43)),
		ClientSecret: fmt.Sprintf("mcs_%s", strings.Repeat("A", 43)), HTTPClient: transport,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client.Do(context.Background(), "GET", "/users", nil, nil)
}

// readPersonalResponse 通过公共个人令牌客户端读取个人资料
func readPersonalResponse(t *testing.T, transport *http.Client) error {
	t.Helper()
	client, err := personal.New(personal.Config{
		APIOrigin: "https://issuer.example", Token: fmt.Sprintf("pat_%s", strings.Repeat("A", 43)), HTTPClient: transport,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Me(context.Background())
	return err
}

// TestResponseReadFailures 在成功验证标头后，保留传输层类别和原因
func TestResponseReadFailures(t *testing.T) {
	typed := &net.OpError{Op: "private-response-fixture", Net: "tcp", Err: io.ErrUnexpectedEOF}

	for _, fixture := range responseReaderCases() {
		t.Run(fixture.name, func(t *testing.T) {
			for _, cause := range []struct {
				name  string
				error error
			}{
				{name: "deadline", error: context.DeadlineExceeded},
				{name: "cancelled", error: context.Canceled},
				{name: "typed_transport", error: typed},
			} {

				t.Run(cause.name, func(t *testing.T) {
					body := &interruptedResponse{partial: strings.NewReader(`{"private-response-fixture":`), cause: cause.error}
					err := fixture.call(t, responseClient(body, fixture.resourceOnly))
					assertResponseFailure(t, err, fixture, cause.error)
					if !body.closed {
						t.Fatal("failed response body was not closed")
					}
				})
			}
		})
	}
}

// assertResponseFailure 验证结构化传输上下文、错误链和安全的格式
func assertResponseFailure(t *testing.T, err error, fixture responseReaderCase, cause error) {
	t.Helper()
	if !errors.Is(err, fixture.transport) || !errors.Is(err, cause) || errors.Is(err, fixture.size) {
		t.Fatalf("response failure lost its category or cause: %v", err)
	}
	var details *sdkerrors.ContextError
	if !errors.As(err, &details) || details.Operation != "api_response" {
		t.Fatal("response failure lost its structured operation")
	}
	if expected, ok := cause.(*net.OpError); ok {
		var network *net.OpError
		if !errors.As(err, &network) || network != expected || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal("response failure lost its typed network cause")
		}
	}
	for _, format := range []string{"%v", "%+v", "%#v"} {
		if strings.Contains(fmt.Sprintf(format, err), "private-response-fixture") {
			t.Fatal("response failure leaked private diagnostics")
		}
	}
}

// TestResponseSizeLimits 将完成的超大响应与传输失败区分开来
func TestResponseSizeLimits(t *testing.T) {
	for _, fixture := range responseReaderCases() {
		t.Run(fixture.name, func(t *testing.T) {
			body := io.NopCloser(strings.NewReader(strings.Repeat("x", fixture.limit+1)))
			err := fixture.call(t, responseClient(body, fixture.resourceOnly))
			if !errors.Is(err, fixture.size) || errors.Is(err, fixture.transport) {
				t.Fatalf("oversized response lost its category: %v", err)
			}
		})
	}
}
