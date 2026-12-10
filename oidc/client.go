// Package oidc 实现 Cerunite 服务器端身份和会话操作
package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/coalesce"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Config 包含可信的签发方、应用和传输层配置
type Config struct {
	// Issuer 设置可信签发方 URL
	Issuer string
	// ClientID 标识依赖的应用程序
	ClientID string
	// TrustedAudiences 在 ID 令牌中列出与 ClientID 一起接受的额外接收方
	TrustedAudiences []string
	// ClientSecret 在配置情况下对机密客户端进行认证
	ClientSecret string
	// AccountOrigin 设置设备授权所需的受信任托管账号来源
	AccountOrigin string
	// AllowLocalHTTP 允许开发循环使用 HTTP 源
	AllowLocalHTTP bool
	// HTTPClient 提供受限的签发方传输层服务
	HTTPClient *http.Client
	// Transactions 存储一次性事务凭证
	Transactions TransactionStore
}

// Discovery 包含已验证的签发方发现端点
type Discovery struct {
	// DeviceAuthorizationEndpoint 定位设备授权服务
	DeviceAuthorizationEndpoint string `json:"device_authorization_endpoint"`
	// FrontchannelLogoutSupported 报告浏览器注销支持
	FrontchannelLogoutSupported bool `json:"frontchannel_logout_supported"`
	// FrontchannelLogoutSessionSupported 报告浏览器注销会话绑定支持
	FrontchannelLogoutSessionSupported bool `json:"frontchannel_logout_session_supported"`
	// BackchannelLogoutSupported 报告服务器注销支持
	BackchannelLogoutSupported bool `json:"backchannel_logout_supported"`
	// BackchannelLogoutSessionSupported 报告服务器注销会话绑定支持
	BackchannelLogoutSessionSupported bool `json:"backchannel_logout_session_supported"`
	// Issuer 标识经过验证的签发方
	Issuer string `json:"issuer"`
	// AuthorizationEndpoint 定位浏览器授权
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	// TokenEndpoint 定位凭据交换
	TokenEndpoint string `json:"token_endpoint"`
	// UserInfoEndpoint 定位已验证的账号信息
	UserInfoEndpoint string `json:"userinfo_endpoint"`
	// JWKSURI 定位公共签名密钥
	JWKSURI string `json:"jwks_uri"`
	// EndSessionEndpoint 定位浏览器会话终止
	EndSessionEndpoint string `json:"end_session_endpoint"`
	// RevocationEndpoint 定位凭据撤销信息
	RevocationEndpoint string `json:"revocation_endpoint"`
}

// Client 协调可信的 OIDC 发现、登录和令牌操作
type Client struct {
	config           Config
	http             *http.Client
	mu               sync.Mutex
	discoveryLoads   coalesce.Group[Discovery]
	signing          *signingKeyCache
	discovery        *Discovery
	discoveryExpires time.Time
	store            TransactionStore
	refreshMu        sync.Mutex
	refreshCalls     map[[32]byte]*refreshCall
}

// OAuthError 包含经过清理的签发方拒绝信息
type OAuthError = sdkerrors.OAuthError

// New 验证客户端配置并创建 OIDC 客户端
func New(config Config) (*Client, error) {
	if config.ClientID == "" || len(config.ClientID) > 2048 || len(config.ClientID) > 512 && !strings.HasPrefix(strings.ToLower(config.ClientID), "https://") {
		return nil, sdkerrors.ErrInvalidClientID.WithContext("client_config.client_id")
	}
	config.TrustedAudiences = slices.Clone(config.TrustedAudiences)
	for _, audience := range config.TrustedAudiences {
		if strings.TrimSpace(audience) == "" {
			return nil, sdkerrors.ErrInvalidClientID.WithContext("client_config.trusted_audiences")
		}
	}

	if _, e := trustedurl.Parse(config.Issuer, config.AllowLocalHTTP); e != nil {
		return nil, sdkerrors.ErrInvalidIssuer.WithContext("client_config.issuer").WithCause(e)
	}

	if strings.HasSuffix(config.Issuer, "/") {
		return nil, sdkerrors.ErrInvalidIssuer.WithContext("client_config.issuer")
	}

	if config.AccountOrigin != "" {
		u, err := trustedurl.Parse(config.AccountOrigin, config.AllowLocalHTTP)

		if err != nil || config.AccountOrigin != fmt.Sprintf("%s://%s", u.Scheme, u.Host) {
			return nil, sdkerrors.ErrInvalidAccountOrigin.WithContext("client_config.account_origin").WithCause(err)
		}
	}

	hc := http.Client{Timeout: 10 * time.Second}

	if config.HTTPClient != nil {
		hc = *config.HTTPClient
	}

	if hc.Timeout <= 0 {
		hc.Timeout = 10 * time.Second
	}

	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	// 从浏览器 Cookie 中提取签发方凭据
	hc.Jar = nil
	store := config.Transactions

	if store == nil {
		store = NewMemoryTransactionStore()
	}

	return &Client{config: config, http: &hc, store: store}, nil
}

// IsPublic 报告客户端是否使用公共应用身份验证
func (c *Client) IsPublic() bool {
	return c != nil && c.http != nil && c.config.ClientID != "" && c.config.ClientSecret == ""
}

// validateEndpoint 验证一个端点是否属于配置的签发方来源
func (c *Client) validateEndpoint(raw string, parse func(string, bool) (*url.URL, error)) error {
	u, e := parse(raw, c.config.AllowLocalHTTP)

	if e != nil {
		return sdkerrors.ErrInvalidIssuerEndpoint.WithContext("discovery.endpoint").WithCause(e)
	}

	issuer, _ := url.Parse(c.config.Issuer)

	if u.Scheme != issuer.Scheme || u.Host != issuer.Host {
		return sdkerrors.ErrUntrustedEndpoint.WithContext("discovery.endpoint")
	}

	return nil
}

// Discover 返回一份经过验证的签发方元数据副本，同时处理并发请求
func (c *Client) Discover(ctx context.Context) (Discovery, error) {
	c.mu.Lock()

	if c.discovery != nil && time.Now().Before(c.discoveryExpires) {
		doc := *c.discovery
		c.mu.Unlock()
		return doc, nil
	}

	c.mu.Unlock()
	return c.discoveryLoads.Do(ctx, c.loadDiscovery, issuerLoadCancelled)
}

// issuerLoadCancelled 在等待签发方资源时，保留取消操作
func issuerLoadCancelled(err error) error {
	return sdkerrors.ErrIssuerRequestFailed.WithContext("issuer_cache_wait").WithCause(err)
}

// loadDiscovery 在缓存锁之外获取并缓存经过验证的签发方元数据
func (c *Client) loadDiscovery(ctx context.Context) (Discovery, error) {
	c.mu.Lock()

	if c.discovery != nil && time.Now().Before(c.discoveryExpires) {
		doc := *c.discovery
		c.mu.Unlock()
		return doc, nil
	}

	c.mu.Unlock()

	req, e := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/.well-known/openid-configuration", c.config.Issuer), nil)

	if e != nil {
		return Discovery{}, sdkerrors.ErrIssuerRequestFailed.WithContext("discovery.request").WithCause(e)
	}

	var doc Discovery

	started := time.Now()
	headers, e := c.requestMetadata(req, &doc, "discovery.response")
	if e != nil {
		return Discovery{}, e
	}

	// 在将签发方元数据发布到缓存之前，先对其进行验证
	if doc.Issuer != c.config.Issuer {
		return Discovery{}, sdkerrors.ErrDiscoveryIssuerMismatch
	}

	if e = c.validateEndpoint(doc.AuthorizationEndpoint, trustedurl.AuthorisationEndpoint); e != nil {
		return Discovery{}, e
	}
	for _, endpoint := range []string{doc.TokenEndpoint, doc.UserInfoEndpoint, doc.JWKSURI} {
		if e = c.validateEndpoint(endpoint, trustedurl.Parse); e != nil {
			return Discovery{}, e
		}
	}

	for _, endpoint := range []string{doc.EndSessionEndpoint, doc.RevocationEndpoint, doc.DeviceAuthorizationEndpoint} {
		if endpoint != "" {
			if e = c.validateEndpoint(endpoint, trustedurl.Parse); e != nil {
				return Discovery{}, e
			}
		}
	}

	c.mu.Lock()
	c.discovery = nil
	if expires := metadataExpiry(headers, started); time.Now().Before(expires) {
		c.discovery, c.discoveryExpires = &doc, expires
	}
	c.mu.Unlock()
	return doc, nil
}

// requestJSON 发送一个受限制的签发方请求，并解码其 JSON 响应
func (c *Client) requestJSON(req *http.Request, dest any) (http.Header, error) {
	return c.requestJSONWithFailure(req, dest, func(res *http.Response, body []byte) error {
		return oauthResponseFailure(res, body, OAuthSourceIssuerEndpoint)
	})
}

// requestMetadata 分别处理发现文档请求、签名密钥请求和 OAuth 协议返回的错误
func (c *Client) requestMetadata(req *http.Request, dest any, operation string) (http.Header, error) {
	return c.requestJSONWithFailure(req, dest, func(res *http.Response, _ []byte) error {
		return sdkerrors.WithContext(&sdkerrors.IssuerMetadataError{Status: res.StatusCode}, operation)
	})
}

// requestJSONWithFailure 保留有界签发方传输层，并委托处理特定协议的拒绝解码
func (c *Client) requestJSONWithFailure(req *http.Request, dest any, reject func(*http.Response, []byte) error) (http.Header, error) {
	req.Header.Set("Accept", "application/json")
	res, e := c.http.Do(req)

	if e != nil {
		return nil, sdkerrors.ErrIssuerRequestFailed.WithContext("issuer_request").WithCause(e)
	}

	body, oversized, e := transport.ReadBody(res, 1<<20)

	if e != nil {
		return nil, transport.RateLimit(res, sdkerrors.ErrIssuerRequestFailed.WithContext("issuer_response").WithCause(e))
	}

	if oversized {
		return nil, transport.RateLimit(res, sdkerrors.ErrInvalidIssuerResponseSize)
	}

	// 判断 HTTP 状态后再选择错误解码或业务解码，保留限流信息
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res.Header.Clone(), transport.RateLimit(res, reject(res, body))
	}

	if dest != nil {
		if err := json.Unmarshal(body, dest); err != nil {
			return nil, sdkerrors.ErrInvalidIssuerJSON.WithContext("issuer_response.json").WithCause(err)
		}
	}

	return res.Header.Clone(), nil
}

// oauthResponseFailure 仅保留允许的使用 OAuth 拒绝代码
func oauthResponseFailure(res *http.Response, body []byte, source string) error {
	var payload struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &payload)
	code := OAuthCodeRequestFailed
	switch payload.Error {
	case OAuthCodeAuthorisationPending, OAuthCodeSlowDown, OAuthCodeExpiredToken, OAuthCodeInvalidRequest,
		OAuthCodeInvalidClient, OAuthCodeInvalidGrant, OAuthCodeUnauthorisedClient, OAuthCodeUnsupportedGrantType,
		OAuthCodeInvalidScope, OAuthCodeInvalidToken, OAuthCodeAccessDenied, OAuthCodeServerError, OAuthCodeTemporarilyUnavailable:
		code = payload.Error
	}
	return &OAuthError{Code: code, Status: res.StatusCode, Source: source}
}

// TokenSet 包含通过令牌交换成功返回的凭据
type TokenSet struct {
	// AccessToken 授权身份 API 请求
	AccessToken string `json:"access_token"`
	// RefreshToken 更新已颁发的凭据
	RefreshToken string `json:"refresh_token"`
	// IDToken 携带签署的身份凭证
	IDToken string `json:"id_token"`
	// TokenType 标识访问凭据方案
	TokenType string `json:"token_type"`
	// ExpiresIn 限制访问凭据的有效期（以秒为单位）
	ExpiresIn int64 `json:"expires_in"`
	// Scope 列出已授权的身份范围
	Scope string `json:"scope"`
}

// validBearer 报告颁发的访问凭据是否为 bearer 类型，并且生命周期是否为正值
func (tokens TokenSet) validBearer() bool {
	return tokens.AccessToken != "" && strings.EqualFold(tokens.TokenType, "Bearer") && tokens.ExpiresIn > 0
}

// exchangeTokens 在验证或清理之前读取已颁发的凭据
func (c *Client) exchangeTokens(ctx context.Context, doc Discovery, form url.Values) (TokenSet, error) {
	var tokens TokenSet
	if err := c.postIssuerForm(ctx, doc.TokenEndpoint, form, &tokens, OAuthSourceTokenEndpoint); err != nil {
		if errors.Is(err, sdkerrors.ErrInvalidIssuerJSON) && (tokens.AccessToken != "" || tokens.RefreshToken != "") {
			return TokenSet{}, c.cleanupMalformedTokens(tokens, err)
		}
		return TokenSet{}, err
	}

	if tokens.AccessToken == "" && tokens.RefreshToken == "" {
		return TokenSet{}, sdkerrors.ErrInvalidTokenResponse
	}

	return tokens, nil
}

// UserInfo 将响应与验证后的 ID 令牌主体绑定
func (c *Client) UserInfo(ctx context.Context, accessToken, expectedSubject string) (map[string]any, error) {
	if accessToken == "" || expectedSubject == "" || strings.ContainsAny(accessToken, "\r\n") {
		return nil, sdkerrors.ErrInvalidUserInfoInput.WithContext("userinfo.input")
	}

	doc, e := c.Discover(ctx)

	if e != nil {
		return nil, e
	}

	req, e := http.NewRequestWithContext(ctx, "GET", doc.UserInfoEndpoint, nil)
	if e != nil {
		return nil, sdkerrors.ErrIssuerRequestFailed.WithContext("userinfo.request").WithCause(e)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	var info map[string]any

	if _, e = c.requestJSON(req, &info); e != nil {
		return nil, e
	}

	// 将返回的主体与预期账号核对，避免把其他会话的资料交给调用方
	if info["sub"] != expectedSubject {
		return nil, sdkerrors.ErrInvalidUserInfoResponse.WithContext("userinfo.subject")
	}

	return info, nil
}

// Revoke 在签发方撤销访问令牌或刷新令牌
func (c *Client) Revoke(ctx context.Context, token string) error {
	if token == "" {
		return sdkerrors.ErrInvalidRevocationInput.WithContext("revoke.input")
	}

	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, e := c.Discover(ctx)

	if e != nil {
		return e
	}

	if doc.RevocationEndpoint == "" {
		return sdkerrors.ErrNoRevocationEndpoint.WithContext("revoke.discovery")
	}

	return c.postIssuerForm(ctx, doc.RevocationEndpoint, url.Values{"token": {token}}, nil, OAuthSourceIssuerEndpoint)
}

// postIssuerForm 对 OAuth 表单应用已配置的客户端身份验证
func (c *Client) postIssuerForm(ctx context.Context, endpoint string, form url.Values, dest any, source string) error {
	if c.config.ClientSecret == "" {
		form.Set("client_id", c.config.ClientID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return sdkerrors.ErrIssuerRequestFailed.WithContext("oauth_form.request").WithCause(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if c.config.ClientSecret != "" {
		req.SetBasicAuth(url.QueryEscape(c.config.ClientID), url.QueryEscape(c.config.ClientSecret))
	}
	_, err = c.requestJSONWithFailure(req, dest, func(res *http.Response, body []byte) error {
		return oauthResponseFailure(res, body, source)
	})
	return err
}
