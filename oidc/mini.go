package oidc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// MiniLoginOptions 包含原生登录的应用程序连接、回调以及平台代码
type MiniLoginOptions struct {
	// ConnectionID 选择平台应用程序连接
	ConnectionID string
	// PlatformCode 包含最新的平台登录代码
	PlatformCode string
	// RedirectURI 绑定已注册的公共客户端回调
	RedirectURI string
	// Scopes 选择请求的身份权限
	Scopes []string
}

// MiniLoginInfo 描述当前的原生登录状态
type MiniLoginInfo struct {
	// Status 报告当前本地登录状态
	Status string
	// ExpiresAt 限制原生事务生命周期
	ExpiresAt time.Time
	// NextPollAt 设置允许的最早结果轮询时间
	NextPollAt time.Time
}

// MiniLogin 协调一次性的原生登录事务
type MiniLogin struct {
	mu          sync.Mutex
	client      *Client
	info        MiniLoginInfo
	verifier    string
	nonce       string
	state       string
	handle      string
	redirect    string
	closed      bool
	pollLimited bool
}

// miniToken 验证规范化的小程序事务值
func miniToken(value string) bool {
	if len(value) != 43 {
		return false
	}

	for _, c := range value {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}

	return true
}

// miniRequest 发送一个有限期的小程序交互请求
func (c *Client) miniRequest(ctx context.Context, endpoint string, body, result any) error {
	data, err := json.Marshal(body)

	if err != nil {
		return sdkerrors.ErrInvalidMiniRequest.WithContext("mini_request.encode").WithCause(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprint(c.config.Issuer, endpoint), bytes.NewReader(data))

	if err != nil {
		return sdkerrors.ErrInvalidMiniRequest.WithContext("mini_request.build").WithCause(err)
	}

	req.Header.Set("Content-Type", "application/json")
	_, err = c.requestJSONWithFailure(req, result, nativeResponseFailure)
	return err
}

// BeginMiniLogin 从新的平台代码创建一个公共客户端事务
func (c *Client) BeginMiniLogin(ctx context.Context, options MiniLoginOptions) (*MiniLogin, error) {
	if c.config.ClientSecret != "" {
		return nil, sdkerrors.ErrMiniPublicClientRequired.WithContext("mini_begin.config")
	}

	if options.ConnectionID == "" ||
		len(options.ConnectionID) > 128 ||
		options.PlatformCode == "" ||
		len(options.PlatformCode) > 2048 ||
		strings.ContainsAny(options.PlatformCode, " \t\r\n") {
		return nil, sdkerrors.ErrInvalidMiniLoginOptions.WithContext("mini_begin.input")
	}

	if _, err := trustedurl.Callback(options.RedirectURI, c.config.AllowLocalHTTP); err != nil {
		return nil, sdkerrors.ErrInvalidMiniLoginOptions.WithContext("mini_begin.redirect").WithCause(err)
	}

	scopes, err := miniLoginScopes(options)
	if err != nil {
		return nil, err
	}

	f, err := c.newMiniLogin(options)
	if err != nil {
		return nil, err
	}

	// 将远程请求与生成的本地凭证绑定
	hash := sha256.Sum256([]byte(f.verifier))
	started := time.Now()
	var response struct {
		Handle    string `json:"request_handle"`
		ExpiresIn int    `json:"expires_in"`
		Status    string `json:"status"`
	}
	err = c.miniRequest(ctx, "/native/v1/login", map[string]any{
		"client_id": c.config.ClientID, "connection_id": options.ConnectionID,
		"platform_code": options.PlatformCode, "redirect_uri": options.RedirectURI,
		"code_challenge": base64.RawURLEncoding.EncodeToString(hash[:]),
		"nonce":          f.nonce, "state": f.state, "scopes": scopes,
	}, &response)

	if err != nil {
		return nil, err
	}

	if !miniToken(response.Handle) || response.ExpiresIn < 60 || response.ExpiresIn > 900 || response.Status != "pending" && response.Status != "ready" {
		return nil, sdkerrors.ErrInvalidMiniResponse
	}

	f.handle = response.Handle
	f.info.Status = response.Status
	f.info.ExpiresAt = started.Add(time.Duration(response.ExpiresIn) * time.Second)
	return f, nil
}

// miniLoginScopes 验证请求的公共客户端身份作用域
func miniLoginScopes(options MiniLoginOptions) ([]string, error) {
	scopes := append([]string(nil), options.Scopes...)

	if len(scopes) == 0 {
		scopes = []string{"openid", "profile"}
	}

	if !slices.Contains(scopes, "openid") {
		return nil, sdkerrors.ErrMiniOpenIDRequired
	}

	if !validIdentityScopes(scopes, true) {
		return nil, sdkerrors.ErrUnsupportedIdentityScope
	}

	return scopes, nil
}

// newMiniLogin 生成私有本地事务凭证
func (c *Client) newMiniLogin(options MiniLoginOptions) (*MiniLogin, error) {
	f := &MiniLogin{client: c, redirect: options.RedirectURI}

	for _, field := range []*string{&f.verifier, &f.nonce, &f.state} {
		value, err := randomValue()

		if err != nil {
			return nil, err
		}

		*field = value
	}

	return f, nil
}

// Info 返回可公开的登录事务信息
// 可能需要等待正在进行的轮询、交互或取消操作结束
func (f *MiniLogin) Info() MiniLoginInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.info
}

// Closed 判断本地登录凭证是否已被丢弃
// 可能需要等待正在进行的轮询、交互或取消操作结束
func (f *MiniLogin) Closed() bool {
	if f == nil {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.client == nil || f.closed
}

// valid 验证小程序事务是否仍然有效
func (f *MiniLogin) valid() bool {
	return f.client != nil && !f.closed && time.Now().Before(f.info.ExpiresAt)
}

// miniProof 携带将请求绑定到实时原生事务的字段
type miniProof struct {
	// ClientID 标识发起原生请求的应用
	ClientID string `json:"client_id"`
	// RequestHandle 标识待处理的原生操作
	RequestHandle string `json:"request_handle"`
	// CodeVerifier 验证对本地事务的所有权
	CodeVerifier string `json:"code_verifier"`
}

// proof 返回实时小程序事务凭证
func (f *MiniLogin) proof() miniProof {
	return miniProof{ClientID: f.client.config.ClientID, RequestHandle: f.handle, CodeVerifier: f.verifier}
}

// forget 清除本地小程序事务和凭据
func (f *MiniLogin) forget() {
	f.closed = true
	f.info.NextPollAt = time.Time{}
	f.verifier, f.nonce, f.state, f.handle = "", "", "", ""
}

// Poll 执行本地轮询间隔限制，原生登录完成后仅兑换一次
// 等待期间返回 ErrDevicePending，无法验证已签发的凭证时返回 TokenVerificationError
func (f *MiniLogin) Poll(ctx context.Context) (*LoginResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.valid() {
		f.forget()
		return nil, sdkerrors.ErrInvalidMiniLogin.WithContext("mini.poll")
	}

	if remaining := time.Until(f.info.NextPollAt); remaining > 0 {
		if f.pollLimited {
			return nil, sdkerrors.RateLimited(remaining, nil)
		}

		return nil, sdkerrors.ErrDevicePending.WithContext("mini.poll")
	}

	f.info.NextPollAt = time.Now().Add(2 * time.Second)
	f.pollLimited = false

	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, err := f.client.Discover(ctx)
	if err != nil {
		return nil, f.pollFailure(err)
	}
	var response miniLoginResult

	if err := f.client.miniRequest(ctx, "/native/v1/result", f.proof(), &response); err != nil {
		return nil, f.pollFailure(err)
	}

	if response.Status == "pending" {
		return nil, sdkerrors.ErrDevicePending.WithContext("mini.poll")
	}

	return f.complete(ctx, response, doc)
}

// pollFailure 在原生拒绝终端后，保留配额延迟并清除凭证
func (f *MiniLogin) pollFailure(err error) error {
	var limited *sdkerrors.RateLimitError
	if errors.As(err, &limited) {
		f.pollLimited = true
		f.info.NextPollAt = time.Now().Add(limited.RetryAfter)
	}
	return f.nativeFailure(err)
}

// miniLoginResult 包含本地事务结果
type miniLoginResult struct {
	// Status 报告原生事务结果
	Status string `json:"status"`
	// Code 包含一次性交换代码
	Code string `json:"code"`
	// State 绑定发起的事务
	State string `json:"state"`
	// RedirectURI 绑定已注册的回调
	RedirectURI string `json:"redirect_uri"`
	// ExpiresIn 限制交换代码的生命周期为秒数
	ExpiresIn int `json:"expires_in"`
}

// complete 使用本地凭证并验证终端本地登录结果
func (f *MiniLogin) complete(ctx context.Context, response miniLoginResult, doc Discovery) (*LoginResult, error) {
	verifier, nonce, state := f.verifier, f.nonce, f.state
	f.forget()

	if response.Status == "denied" {
		return nil, &OAuthError{Code: OAuthCodeAccessDenied, Status: http.StatusBadRequest, Source: OAuthSourceNativeResult}
	}

	if response.Status != "complete" ||
		response.State != state ||
		response.RedirectURI != f.redirect ||
		(response.ExpiresIn < 10 || response.ExpiresIn > 120) ||
		response.Code == "" ||
		len(response.Code) > 4096 {
		return nil, sdkerrors.ErrInvalidMiniResponse.WithContext("mini_complete.response")
	}

	// 用本次小程序登录保存的校验信息兑换并验证令牌
	started := time.Now()
	tokens, err := f.client.exchangeTokens(
		ctx, doc,
		url.Values{"grant_type": {"authorization_code"}, "code": {response.Code}, "redirect_uri": {f.redirect}, "code_verifier": {verifier}},
	)

	if err != nil {
		return nil, err
	}

	// 校验令牌的身份声明和本次登录的绑定，通过后才允许调用方使用
	return f.client.verifyLoginTokens(ctx, tokens, started, nonce, "mini")
}

// Cancel 在确认签发方拒绝后清除本地事务
func (f *MiniLogin) Cancel(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.valid() {
		f.forget()
		return sdkerrors.ErrInvalidMiniLogin.WithContext("mini.cancel")
	}

	var response struct {
		Status string `json:"status"`
	}

	if err := f.client.miniRequest(ctx, "/native/v1/cancel", f.proof(), &response); err != nil {
		return f.nativeFailure(err)
	}

	// 确认服务端返回终止状态后，才清除本地的小程序登录信息
	if response.Status != "denied" {
		return sdkerrors.ErrInvalidMiniResponse.WithContext("mini_cancel.response")
	}

	f.forget()
	return nil
}

// Forget 清除本地原生登录密钥
func (f *MiniLogin) Forget() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forget()
}
