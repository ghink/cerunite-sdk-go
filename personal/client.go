// Package personal 调用个人访问令牌 API
package personal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Config 提供可信的 API 来源和个人访问凭据
type Config struct {
	// APIOrigin 设置精确的受信任账号 API 来源
	APIOrigin string
	// Token 包含个人访问凭据
	Token string
	// AllowLocalHTTP 允许开发循环使用 HTTP 源
	AllowLocalHTTP bool
	// HTTPClient 提供限定的 API 传输层
	HTTPClient *http.Client
}

// Client 使用个人访问令牌调用允许的个人账号 API
type Client struct {
	origin, token string
	http          *http.Client
}

// Error 包含被拒绝的个人 API 请求的清理后的状态信息
type Error = sdkerrors.PersonalError

// New 验证 API 来源并创建客户端个人访问令牌
func New(config Config) (*Client, error) {
	u, err := trustedurl.Parse(config.APIOrigin, config.AllowLocalHTTP)

	if err != nil || config.APIOrigin != fmt.Sprintf("%s://%s", u.Scheme, u.Host) {
		return nil, sdkerrors.ErrInvalidPersonalOrigin.WithContext("personal.config.origin").WithCause(err)
	}

	if len(config.Token) != 47 || !strings.HasPrefix(config.Token, "pat_") {
		return nil, sdkerrors.ErrInvalidPersonalToken
	}

	for _, ch := range config.Token[4:] {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-') {
			return nil, sdkerrors.ErrInvalidPersonalToken
		}
	}

	return &Client{origin: config.APIOrigin, token: config.Token, http: transport.NewClient(config.HTTPClient, 10*time.Second, nil)}, nil
}

// String 返回一个无凭据的客户端描述
func (c *Client) String() string { return "personal.Client" }

// GoString 返回一个无凭据的 Go 表示形式的客户端
func (c *Client) GoString() string { return c.String() }

// Profile 包含个人令牌访问允许的个人资料字段
type Profile struct {
	// UID 标识个人账号
	UID string `json:"uid"`
	// Username 包含可选的账号用户名
	Username *string `json:"username"`
	// Email 包含可选的账号电子邮件地址
	Email *string `json:"email"`
	// Phone 包含可选的账号电话号码
	Phone *string `json:"phone"`
	// DisplayName 包含账号显示名称
	DisplayName string `json:"display_name"`
	// AvatarURL 定位账号头像
	AvatarURL string `json:"avatar_url"`
	// Profile 包含允许的个人资料属性
	Profile map[string]any `json:"profile"`
	// CreatedAt 保留来自 API 的账号创建时间戳
	CreatedAt string `json:"created_at"`
}

// Session 包含个人令牌访问所允许的账号会话元数据
type Session struct {
	// ID 标识账号会话
	ID string `json:"id"`
	// Audience 标识账号或管理员会话作用域
	Audience string `json:"audience"`
	// Method 确定身份验证方法
	Method string `json:"method"`
	// MFA 报告多因素认证
	MFA bool `json:"mfa"`
	// CreatedAt 保留来自 API 的会话创建时间戳
	CreatedAt string `json:"created_at"`
	// ExpiresAt 保留来自 API 的会话到期时间戳
	ExpiresAt string `json:"expires_at"`
	// IP 记录观察到的源地址
	IP string `json:"ip"`
	// Location 包含允许的位置元数据
	Location map[string]any `json:"location"`
	// UserAgent 记录客户端软件描述
	UserAgent string `json:"user_agent"`
}

// Application 包含关联应用的授权同意元数据
type Application struct {
	// ClientID 标识连接的应用程序
	ClientID string `json:"client_id"`
	// Name 包含应用显示名称
	Name string `json:"name"`
	// Scopes 列出已授予的身份权限
	Scopes []string `json:"scopes"`
	// CreatedAt 从 API 中保留授权同意的创建时间戳
	CreatedAt string `json:"created_at"`
	// Protocol 标识连接协议
	Protocol string `json:"protocol"`
}

// Page 包含有界个人 API 分页元数据
type Page[T any] struct {
	// Items 包含当前结果页面
	Items []T `json:"items"`
	// Total 统计所有匹配的记录
	Total int64 `json:"total"`
	// Page 标识当前页码
	Page int `json:"page"`
	// PageSize 限制每页显示的记录数量
	PageSize int `json:"page_size"`
}

// request 发送一个受限制的认证过的 API 请求并解码其响应
func (c *Client) request(ctx context.Context, method, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprintf("%s/personal/v1%s", c.origin, path), nil)

	if err != nil {
		return sdkerrors.ErrInvalidPersonalAPIRequest.WithContext("api_request").WithCause(err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)

	if err != nil {
		return sdkerrors.ErrPersonalAPIRequestFailed.WithContext("api_request").WithCause(err)
	}

	// 先按上限读取响应体，再把完整内容交给协议解码器
	raw, oversized, err := transport.ReadBody(res, 1<<20)

	if err != nil {
		return transport.RateLimit(res, sdkerrors.ErrPersonalAPIRequestFailed.WithContext("api_response").WithCause(err))
	}

	if oversized {
		return transport.RateLimit(res, sdkerrors.ErrInvalidPersonalAPIResponseSize)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return transport.RateLimit(res, &Error{Status: res.StatusCode})
	}

	if err = json.Unmarshal(raw, dst); err != nil {
		return sdkerrors.ErrInvalidPersonalAPIJSON.WithContext("response_data").WithCause(err)
	}

	return nil
}

// Me 返回个人令牌账号资料
func (c *Client) Me(ctx context.Context) (Profile, error) {
	var out Profile
	err := c.request(ctx, "GET", "/me", &out)

	if err == nil && (len(out.UID) != 12 || out.CreatedAt == "") {
		err = sdkerrors.ErrInvalidPersonalProfile
	}

	return out, err
}

// Sessions 列出个人令牌账号的登录会话
func (c *Client) Sessions(ctx context.Context, page int) (Page[Session], error) {
	var out Page[Session]

	if page < 1 || page > pageLimit {
		return out, sdkerrors.ErrInvalidPage
	}

	err := c.request(ctx, "GET", fmt.Sprintf("/sessions?page=%d", page), &out)

	if err == nil {
		err = validPersonalPage(out, page)
	}

	return out, err
}

// Apps 列出个人令牌账号的授权同意列表
func (c *Client) Apps(ctx context.Context, page int) (Page[Application], error) {
	var out Page[Application]

	if page < 1 || page > pageLimit {
		return out, sdkerrors.ErrInvalidPage
	}

	err := c.request(ctx, "GET", fmt.Sprintf("/apps?page=%d", page), &out)

	if err == nil {
		err = validPersonalPage(out, page)
	}

	return out, err
}

// pageLimit 个人 API 列表接受的最高页码是多少
const pageLimit = 100000

// pageSizeLimit 限制页面大小，个人 API 响应可以声明
const pageSizeLimit = 1000

// validPersonalPage 验证分页元数据是否与请求及其自身项目一致
func validPersonalPage[T any](value Page[T], page int) error {
	if value.Page != page || value.PageSize < 1 || value.PageSize > pageSizeLimit || value.Total < 0 {
		return sdkerrors.ErrInvalidPersonalPage
	}

	if value.Items == nil || len(value.Items) > value.PageSize {
		return sdkerrors.ErrInvalidPersonalPage
	}

	return nil
}

// revoke 发送并验证个人资源撤销信息
func (c *Client) revoke(ctx context.Context, path, id string) error {
	// 元数据形式的应用标识可以是 URL，作为 API 路径段发送时应把整个标识转义
	metadataID := path == "/apps/" && trustedurl.MetadataClientID(id)

	if !metadataID && (len(id) == 0 || len(id) > 512 || strings.ContainsAny(id, "/\\?#%\r\n\x00") || id == "." || id == "..") {
		return sdkerrors.ErrInvalidPersonalResourceID
	}

	var out struct {
		OK bool `json:"ok"`
	}

	if err := c.request(ctx, "DELETE", fmt.Sprint(path, url.PathEscape(id)), &out); err != nil {
		return err
	}

	if !out.OK {
		return sdkerrors.ErrPersonalRevocationNotConfirmed
	}

	return nil
}

// RevokeSession 撤销由个人令牌账号拥有的选定登录会话
func (c *Client) RevokeSession(ctx context.Context, id string) error {
	return c.revoke(ctx, "/sessions/", id)
}

// RevokeApp 撤销该个人令牌账号所拥有的选定应用的授权同意
func (c *Client) RevokeApp(ctx context.Context, id string) error {
	return c.revoke(ctx, "/apps/", id)
}

// String 返回一个无凭据的 Config 描述
func (v Config) String() string { return "personal.Config" }

// GoString 返回一个无凭据的 Config 表示
func (v Config) GoString() string { return v.String() }
