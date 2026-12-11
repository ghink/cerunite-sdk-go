// Package api 实现账号和管理 JSON 接口
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Audience 选择账号或管理员浏览器会话
type Audience string

const (
	// Account 选择个人账号会话
	Account Audience = "account"
	// Admin 选择管理员会话
	Admin Audience = "admin"
)

// Config 提供一个可信的 API 来源和独立的浏览器会话设置
type Config struct {
	// Origin 设置可信账号 API 来源
	Origin string
	// FrontendOrigin 设置请求时必需的账号站点来源
	FrontendOrigin string
	// AllowLocalHTTP 允许开发循环使用 HTTP 源
	AllowLocalHTTP bool
	// HTTPClient 提供限定的 API 传输层
	HTTPClient *http.Client
	// Language 提供当前首选响应语言
	Language func() string
	// CSRFToken 当返回值时，会覆盖会话受众的已记录凭证
	CSRFToken func(Audience) string
	// Session 恢复之前导出的浏览器会话
	Session *SessionState
}

// Client 为单个浏览器会话提供 JSON API 操作
type Client struct {
	config   Config
	http     *http.Client
	jar      *sessionJar
	mu       sync.Mutex
	proofs   map[Audience]string
	versions map[Audience]uint64
	writes   chan struct{}
}

// String 返回一个无凭据的客户端描述
func (c *Client) String() string { return "api.Client" }

// GoString 返回一个无凭据的客户端表示
func (c *Client) GoString() string { return c.String() }

// New 创建一个具有有限传输层的独立会话客户端
func New(config Config) (*Client, error) {
	origin, err := trustedurl.Parse(config.Origin, config.AllowLocalHTTP)

	if err != nil || config.Origin != fmt.Sprintf("%s://%s", origin.Scheme, origin.Host) {
		return nil, invalidOrigin(config.Origin, config.AllowLocalHTTP, "origin")
	}

	frontend, err := trustedurl.Parse(config.FrontendOrigin, config.AllowLocalHTTP)
	if err != nil || config.FrontendOrigin != fmt.Sprintf("%s://%s", frontend.Scheme, frontend.Host) {
		return nil, invalidOrigin(config.FrontendOrigin, config.AllowLocalHTTP, "frontend_origin")
	}
	if sameBrowserOrigin(origin, frontend) {
		return nil, sdkerrors.ErrAPIInput.WithContext("frontend_origin")
	}

	// 为每个客户端单独保存会话 Cookie
	client := &Client{config: config, jar: newSessionJar(origin), proofs: map[Audience]string{}, versions: map[Audience]uint64{}, writes: make(chan struct{}, 1)}
	client.http = transport.NewClient(config.HTTPClient, 20*time.Second, nil)

	if err = client.restoreSession(config.Session); err != nil {
		return nil, err
	}

	client.config.Session = nil
	return client, nil
}

// sameBrowserOrigin 比较方案、主机和有效端口
func sameBrowserOrigin(first, second *url.URL) bool {
	return first.Scheme == second.Scheme && strings.EqualFold(first.Hostname(), second.Hostname()) &&
		browserOriginPort(first) == browserOriginPort(second)
}

// browserOriginPort 解析 HTTP 或 HTTPS 源所隐含的端口
func browserOriginPort(origin *url.URL) int {
	if port := origin.Port(); port != "" {
		number, _ := strconv.Atoi(port)
		return number
	}
	if origin.Scheme == "https" {
		return 443
	}
	return 80
}

// invalidOrigin 描述了被拒绝的源设置，并保留其验证原因
func invalidOrigin(raw string, localHTTP bool, setting string) error {
	_, cause := trustedurl.Parse(raw, localHTTP)
	return sdkerrors.ErrAPIInput.WithContext(setting).WithCause(cause)
}

// clientIDParameter 在应用撤销路由中识别客户端标识符
func clientIDParameter(parts []string, index int, method string) bool {
	return method == "DELETE" &&
		(len(parts) == 4 &&
			parts[1] == "account" &&
			parts[2] == "apps" &&
			index == 3 ||
			len(parts) == 6 &&
				parts[1] == "admin" &&
				parts[2] == "users" &&
				parts[4] == "apps" &&
				index == 5)
}

// maxAPIPathLength 支持完全转义的元数据客户端标识符和路由前缀
const maxAPIPathLength = 8192

// validatePath 在撤销路由中保留客户端标识符，同时拒绝 traversal 操作
func validatePath(method, path string) error {
	if len(path) > maxAPIPathLength || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\#\r\n\x00") {
		return sdkerrors.ErrAPIInput.WithContext("path")
	}

	u, err := url.Parse(path)

	if err != nil || u.IsAbs() || u.Host != "" {
		return sdkerrors.ErrAPIInput.WithContext("path").WithCause(err)
	}

	parts := strings.Split(strings.SplitN(path, "?", 2)[0], "/")

	// 逐段解码并检查路径，作为应用标识传递的元数据 URL 按单独规则处理
	for index, segment := range parts {
		part, err := url.PathUnescape(segment)

		if err == nil && clientIDParameter(parts, index, method) && trustedurl.MetadataClientID(part) {
			continue
		}

		if err != nil || part == "." || part == ".." || strings.ContainsAny(part, "/\\\r\n\x00%") {
			return sdkerrors.ErrAPIInput.WithContext("path").WithCause(err)
		}
	}

	return nil
}

// audience 选择用于 API 路径的浏览器会话
func audience(path string) Audience {
	base := sessionRoute(path)

	if strings.HasPrefix(base, "/admin/") {
		return Admin
	}

	switch base {
	case "/admin-auth/session", "/admin-auth/logout", "/admin-auth/reauth", "/admin-auth/reauth/code":
		return Admin
	}

	return Account
}

// validRequest 拒绝不安全的路径、不支持的方法以及过大或位置不当的数据体
func validRequest(method, path string, body []byte) error {
	if err := validatePath(method, path); err != nil {
		return err
	}

	if len(body) > 8<<20 {
		return sdkerrors.ErrAPIInput.WithContext("body_size")
	}

	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return sdkerrors.ErrAPIInput.WithContext("method")
	}

	if method == "GET" && len(body) != 0 {
		return sdkerrors.ErrAPIInput.WithContext("body")
	}

	return nil
}

// requestHeaders 应用调用者的偏好并选择响应格式
func (c *Client) requestHeaders(req *http.Request, path, contentType, accept string) {
	req.Header.Set("Accept", accept)
	req.Header.Set("Origin", c.config.FrontendOrigin)
	req.Header.Set("X-Cerunite-Client", "web")

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if c.config.Language != nil {
		req.Header.Set("Accept-Language", c.config.Language())
	}

	if c.config.CSRFToken != nil {
		if token := c.config.CSRFToken(audience(path)); token != "" {
			req.Header.Set("X-CSRF-Token", token)
		}
	}
}

// prepareRequest 验证浏览器请求，并应用其配置的偏好设置
func (c *Client) prepareRequest(ctx context.Context, method, path, contentType, accept string, body []byte) (*http.Request, error) {
	if err := validRequest(method, path, body); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprintf("%s/api/v1%s", c.config.Origin, path), bytes.NewReader(body))

	if err != nil {
		return nil, sdkerrors.ErrAPIInput.WithContext("api_request").WithCause(err)
	}

	c.requestHeaders(req, path, contentType, accept)
	return req, nil
}

// sendRequest 绑定当前会话快照并发送一个准备好的请求
func (c *Client) sendRequest(req *http.Request, path string) (*sessionReply, error) {
	version := c.bindSession(req, path)
	response, err := c.http.Do(req)

	if err != nil {
		return nil, sdkerrors.ErrAPITransport.WithContext("api_request").WithCause(err)
	}

	return &sessionReply{response, req, version}, nil
}

// Request 调用一个相对的 JSON API 并解码其解包后的数据
func (c *Client) Request(ctx context.Context, method, path string, input, output any) error {
	return c.requestJSON(ctx, "", method, path, input, output)
}

// requestJSON 发送一个 JSON 主体，并验证任何已注册的凭据投递
func (c *Client) requestJSON(ctx context.Context, operation Operation, method, path string, input, output any) error {
	var body []byte

	if input != nil {
		var err error
		body, err = json.Marshal(input)

		if err != nil {
			return sdkerrors.ErrAPIInput.WithContext("body").WithCause(err)
		}
	}

	return c.exchange(ctx, operation, method, path, "application/json", body, output)
}

// Upload 发送一个有限制的原始图片，并解码其 JSON 结果
func (c *Client) Upload(ctx context.Context, path string, image []byte, output any) error {
	return c.exchange(ctx, "", "POST", path, "application/octet-stream", image, output)
}

// exchange 发送一个编码的请求，并解码其 JSON 封装内容
func (c *Client) exchange(ctx context.Context, operation Operation, method, path, contentType string, body []byte, output any) error {
	req, err := c.prepareRequest(ctx, method, path, contentType, "application/json", body)
	if err != nil {
		return err
	}
	response, wrapper, err := c.exchangeEnvelope(req, path)
	if err != nil {
		return err
	}
	if !validIssuedResponse(operation, wrapper.Data) {
		return responseFailure(response.StatusCode, *wrapper.Code, "response_data", nil)
	}
	return decodeData(response, wrapper, output)
}

// exchangeEnvelope 在下次写操作开始之前发布写操作的会话更改
func (c *Client) exchangeEnvelope(req *http.Request, path string) (*http.Response, envelope, error) {
	if req.Method != http.MethodGet {
		select {
		case c.writes <- struct{}{}:
			defer func() { <-c.writes }()
		case <-req.Context().Done():
			return nil, envelope{}, sdkerrors.ErrAPITransport.WithContext("api_request").WithCause(req.Context().Err())
		}
	}
	response, err := c.sendRequest(req, path)

	if err != nil {
		return nil, envelope{}, err
	}

	content, err := readResponse(response.Response, jsonResponseLimit(req.Method, path, response.StatusCode))
	if err != nil {
		c.observe(path, response, nil)
		return nil, envelope{}, err
	}

	wrapper, err := unwrap(response.Response, content)

	// 收到有效响应后再让会话管理器读取其中的状态变化
	c.observe(path, response, wrapper.Data)
	return response.Response, wrapper, err
}

// Download 读取一个有限制的出口响应，并保留被拒绝的出口的封套
func (c *Client) Download(ctx context.Context, path string) ([]byte, error) {
	req, err := c.prepareRequest(ctx, "GET", path, "", "text/csv", nil)
	if err != nil {
		return nil, err
	}
	response, err := c.sendRequest(req, path)

	if err != nil {
		return nil, err
	}

	defer c.observe(path, response, nil)
	body, err := readResponse(response.Response, defaultResponseLimit)

	if err != nil {
		return nil, err
	}

	// 成功状态返回下载内容，失败状态仍按 API 的错误格式解析
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return body, nil
	}

	return nil, downloadRejection(response.Response, body)
}

// Arguments 提供编码的路径参数、查询值和一个 JSON 体
type Arguments struct {
	// Params 提供指定的路由值
	Params map[string]string
	// Query 提供编码的查询参数
	Query url.Values
	// Body 提供操作请求体
	Body any
}

// operationPath 展开并验证已注册的路径模板
func operationPath(operation Operation, args Arguments) (Definition, string, error) {
	definition, ok := Lookup(operation)

	if !ok {
		return Definition{}, "", sdkerrors.ErrAPIInput.WithContext("operation").WithResourceID(string(operation))
	}

	// 逐段填入路由参数并转义，最后才拼入查询串
	parts := strings.Split(definition.Path, "/")

	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			value := args.Params[part[1:]]
			metadata := clientIDParameter(parts, i, definition.Method) && trustedurl.MetadataClientID(value)

			if !metadata && (value == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\%\r\n\x00")) {
				return Definition{}, "", sdkerrors.ErrAPIInput.WithContext("path_parameter").WithResourceID(part[1:])
			}

			parts[i] = url.PathEscape(value)
		}
	}

	path := strings.Join(parts, "/")

	if len(args.Query) > 0 {
		path = fmt.Sprintf("%s?%s", path, args.Query.Encode())
	}

	return definition, path, nil
}

// Call 使用定义的载荷类型执行已注册的 API 操作
func (c *Client) Call(ctx context.Context, operation Operation, args Arguments, output any) error {
	definition, path, err := operationPath(operation, args)

	if err != nil {
		return err
	}

	if err := validateOperationQuery(operation, args.Query); err != nil {
		return err
	}

	// 按操作目录区分二进制下载和普通 JSON 调用
	if definition.Response == PayloadBinary {
		return c.callDownload(ctx, operation, path, output)
	}

	if definition.Request != PayloadBinary {
		return c.requestJSON(ctx, operation, definition.Method, path, args.Body, output)
	}

	content, ok := args.Body.([]byte)

	if !ok {
		return sdkerrors.ErrAPIInput.WithContext("body").WithResourceID(string(operation))
	}

	return c.exchange(ctx, operation, definition.Method, path, "application/octet-stream", content, output)
}

// callDownload 将调用者提供的字节切片中存储原始下载数据
func (c *Client) callDownload(ctx context.Context, operation Operation, path string, output any) error {
	destination, ok := output.(*[]byte)

	if !ok || destination == nil {
		return sdkerrors.ErrAPIInput.WithContext("output").WithResourceID(string(operation))
	}

	content, err := c.Download(ctx, path)

	if err != nil {
		return err
	}

	*destination = content
	return nil
}

// Call 从已注册的操作中返回一个类型化的结果
func Call[T any](ctx context.Context, client *Client, operation Operation, args Arguments) (T, error) {
	var output T
	err := client.Call(ctx, operation, args, &output)
	if err != nil && issuedFields[operation] != nil {
		var empty T
		return empty, err
	}
	return output, err
}
