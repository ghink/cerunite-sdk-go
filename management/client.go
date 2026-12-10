// Package management 调用机器管理 API
package management

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/coalesce"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Config 包含可信的管理源和客户端身份验证设置
type Config struct {
	// APIOrigin 设置可信管理 API 来源
	APIOrigin string
	// ClientID 标识机器凭据
	ClientID string
	// ClientSecret 验证机器凭据
	ClientSecret string
	// AllowLocalHTTP 允许使用本地 HTTP 开发端点
	AllowLocalHTTP bool
	// HTTPClient 提供传输层和请求超时时间
	HTTPClient *http.Client
}

// Client 验证允许的操作机器管理功能
type Client struct {
	origin, id, secret string
	http               *http.Client
	mu                 sync.Mutex
	token              string
	expires            time.Time
	closed             bool
	now                func() time.Time
	tokenLoads         coalesce.Group[string]
	revocations        coalesce.Group[struct{}]
}

// Error 包含被拒绝的管理 API 请求的清理后的状态信息
type Error = sdkerrors.ManagementError

// managementPurpose 验证管理凭据的规范用途前缀
func managementPurpose(raw, prefix string) bool {
	if !strings.HasPrefix(raw, prefix) || len(raw) != len(prefix)+43 {
		return false
	}
	value, err := base64.RawURLEncoding.DecodeString(raw[len(prefix):])
	return err == nil && len(value) == 32 && base64.RawURLEncoding.EncodeToString(value) == raw[len(prefix):]
}

// New 验证配置并创建管理 API 客户端
func New(config Config) (*Client, error) {
	u, err := trustedurl.Parse(config.APIOrigin, config.AllowLocalHTTP)
	if err != nil || config.APIOrigin != fmt.Sprintf("%s://%s", u.Scheme, u.Host) {
		return nil, sdkerrors.ErrInvalidManagementOrigin.WithContext("management.config.origin").WithCause(err)
	}
	if !managementPurpose(config.ClientID, "mc_") || !managementPurpose(config.ClientSecret, "mcs_") {
		return nil, sdkerrors.ErrInvalidManagementCredential
	}
	hc := transport.NewClient(config.HTTPClient, 10*time.Second, nil)
	return &Client{origin: config.APIOrigin, id: config.ClientID, secret: config.ClientSecret, http: hc, now: time.Now}, nil
}

// String 返回管理客户端的无凭据描述
func (c *Client) String() string { return "management.Client" }

// GoString 返回一个无凭据的 Go 表示形式的客户端
func (c *Client) GoString() string { return c.String() }

// request 发送一个受限制的认证过的 API 请求并解码其响应
func (c *Client) request(ctx context.Context, method, path, contentType string, body []byte, bearer string, basic bool, dst any) error {
	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprint(c.origin, path), bytes.NewReader(body))
	if err != nil {
		return sdkerrors.ErrInvalidManagementRequest.WithContext("api_request").WithCause(err)
	}
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if basic {
		req.SetBasicAuth(url.QueryEscape(c.id), url.QueryEscape(c.secret))
	} else {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", bearer))
	}

	// 在解码载荷之前，先读取并验证有界响应
	res, err := c.http.Do(req)
	if err != nil {
		return sdkerrors.ErrManagementRequestFailed.WithContext("api_request").WithCause(err)
	}

	// 先按上限读取响应体，再把完整内容交给协议解码器
	raw, oversized, err := transport.ReadBody(res, 1<<20)
	if err != nil {
		return transport.RateLimit(res, sdkerrors.ErrManagementRequestFailed.WithContext("api_response").WithCause(err))
	}
	if oversized {
		return transport.RateLimit(res, sdkerrors.ErrInvalidManagementResponseSize)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return transport.RateLimit(res, sdkerrors.WithContext(managementRejection(res.StatusCode, path, raw), managementStage(path)))
	}
	if path == "/management/revoke" && res.StatusCode != 200 {
		return sdkerrors.ErrManagementRevocationNotConfirmed
	}
	if dst == nil {
		return nil
	}
	if err = json.Unmarshal(raw, dst); err != nil {
		return sdkerrors.ErrInvalidManagementJSON.WithContext("response_data").WithCause(err)
	}
	return nil
}

// managementLoadCancelled 在等待共享工作期间保留取消操作
func managementLoadCancelled(err error) error {
	return sdkerrors.ErrManagementRequestFailed.WithContext("management_cache_wait").WithCause(err)
}

// renewalMargin 在缓存的令牌被替换之前的剩余生命周期
const renewalMargin = 15 * time.Second

// cachedAccess 返回一个可用的令牌或关闭的客户端状态
func (c *Client) cachedAccess() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return "", sdkerrors.ErrManagementClosed
	}
	if c.token != "" && c.expires.Sub(c.now()) > renewalMargin {
		return c.token, nil
	}
	return "", nil
}

// access 在请求过程中获取令牌，无需持有缓存互斥锁
func (c *Client) access(ctx context.Context) (string, error) {
	if token, err := c.cachedAccess(); token != "" || err != nil {
		return token, err
	}
	return c.tokenLoads.Do(ctx, c.loadAccess, managementLoadCancelled)
}

// loadAccess 在缓存锁之外获取并存储一个管理令牌
func (c *Client) loadAccess(ctx context.Context) (string, error) {
	if token, err := c.cachedAccess(); token != "" || err != nil {
		return token, err
	}
	var out struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
	}

	started := c.now()
	form := url.Values{"grant_type": {"client_credentials"}, "scope": {"management"}}
	if err := c.request(ctx, "POST", "/management/token", "application/x-www-form-urlencoded", []byte(form.Encode()), "", true, &out); err != nil {
		return "", err
	}
	if !managementPurpose(out.AccessToken, "mgt_") || !strings.EqualFold(out.TokenType, "Bearer") || out.Scope != "management" ||
		out.ExpiresIn < 1 || out.ExpiresIn > 300 || out.RefreshToken != "" || out.IDToken != "" {
		return "", sdkerrors.ErrInvalidManagementTokenResponse
	}

	// 从请求开始时间计算缓存期限，避免把等待响应的时间算作额外有效期
	expires := started.Add(time.Duration(out.ExpiresIn) * time.Second)
	if !expires.After(c.now()) {
		return "", sdkerrors.ErrManagementTokenExpiredDuringRequest
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expires, c.token = expires, out.AccessToken
	if c.closed {
		return "", sdkerrors.ErrManagementClosed
	}
	return c.token, nil
}

// Do 验证并调用一个明确支持的管理资源操作
func (c *Client) Do(ctx context.Context, method, resourcePath string, input, output any) error {
	if err := validateManagementPath(method, resourcePath); err != nil {
		return err
	}

	var body []byte
	contentType := ""
	if input != nil {
		if method == "GET" {
			return sdkerrors.ErrUnexpectedManagementInput
		}
		var err error
		body, err = json.Marshal(input)
		if err != nil {
			return sdkerrors.ErrInvalidManagementInput.WithContext("body").WithCause(err)
		}
		if len(body) > 64*1024 {
			return sdkerrors.ErrInvalidManagementInput.WithContext("body_size")
		}
		contentType = "application/json"
	}

	token, err := c.access(ctx)
	if err != nil {
		return err
	}
	err = c.request(ctx, method, fmt.Sprintf("/management/v1%s", resourcePath), contentType, body, token, false, output)
	var rejected *Error

	// 管理接口拒绝凭据时清理本次使用的缓存令牌，下一次请求可以重新获取
	if errors.As(err, &rejected) && rejected.Status == 401 {
		c.mu.Lock()
		if c.token == token {
			c.token = ""
		}
		c.mu.Unlock()
	}
	return err
}

// Close 防止新的调用，并保留撤销信息以供重试，同时清理失败的清理操作
func (c *Client) Close(ctx context.Context) error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	_, err := c.revocations.Do(ctx, c.closeToken, managementLoadCancelled)
	return err
}

// closeToken 等待令牌获取并撤销缓存的凭据
func (c *Client) closeToken(ctx context.Context) (struct{}, error) {
	_, _ = c.tokenLoads.Do(ctx, func(context.Context) (string, error) { return "", nil }, managementLoadCancelled)
	c.mu.Lock()
	token := c.token
	c.mu.Unlock()
	if token == "" {
		return struct{}{}, nil
	}

	form := url.Values{"token": {token}, "token_type_hint": {"access_token"}}
	if err := c.request(ctx, "POST", "/management/revoke", "application/x-www-form-urlencoded", []byte(form.Encode()), "", true, nil); err != nil {
		return struct{}{}, err
	}
	c.mu.Lock()

	// 仅清除刚撤销的缓存令牌，保留并发请求取得的新令牌
	if c.token == token {
		c.token = ""
	}
	c.mu.Unlock()
	return struct{}{}, nil
}

// String 返回一个无凭据的 Config 描述
func (v Config) String() string { return "management.Config" }

// GoString 返回一个无凭据的 Config 表示
func (v Config) GoString() string { return v.String() }
