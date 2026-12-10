package oidc

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// deviceLoginResponse 包含签发方的设备码和验证说明
type deviceLoginResponse struct {
	// DeviceCode 包含私有设备交换凭据
	DeviceCode string `json:"device_code"`
	// UserCode 包含展示给用户的验证码
	UserCode string `json:"user_code"`
	// VerificationURI 包含托管验证页面
	VerificationURI string `json:"verification_uri"`
	// Complete 包含带有用户代码的验证页面
	Complete string `json:"verification_uri_complete"`
	// ExpiresIn 包含请求有效期，单位秒
	ExpiresIn int `json:"expires_in"`
	// Interval 包含最小轮询间隔（单位：秒）
	Interval int `json:"interval"`
}

// BeginDeviceLogin 使用配置的受信任账号来源开始公共设备授权
func (c *Client) BeginDeviceLogin(ctx context.Context, scopes []string) (*DeviceLogin, error) {
	if c.config.ClientSecret != "" || c.config.AccountOrigin == "" {
		return nil, sdkerrors.ErrInvalidDeviceConfig.WithContext("device_begin.config")
	}
	scopes = append([]string(nil), scopes...)
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile"}
	}
	if err := validateDeviceScopes(scopes); err != nil {
		return nil, err
	}

	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, e := c.Discover(ctx)
	if e != nil {
		return nil, e
	}
	if doc.DeviceAuthorizationEndpoint == "" {
		return nil, sdkerrors.ErrNoDeviceAuthorisationEndpoint.WithContext("device_begin.discovery")
	}
	form := url.Values{"client_id": {c.config.ClientID}, "scope": {strings.Join(scopes, " ")}}
	req, e := http.NewRequestWithContext(ctx, "POST", doc.DeviceAuthorizationEndpoint, strings.NewReader(form.Encode()))
	if e != nil {
		return nil, sdkerrors.ErrIssuerRequestFailed.WithContext("device_begin.request").WithCause(e)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var response deviceLoginResponse
	started := time.Now()
	if _, e = c.requestJSON(req, &response); e != nil {
		return nil, e
	}
	return c.deviceLoginFromResponse(response, started)
}

// deviceLoginFromResponse 验证返回的指令与受信任的账号来源是否一致
func (c *Client) deviceLoginFromResponse(response deviceLoginResponse, started time.Time) (*DeviceLogin, error) {
	if !opaque32(response.DeviceCode) || !validDeviceUserCode(response.UserCode) || response.ExpiresIn < 60 || response.ExpiresIn > 1800 ||
		response.Interval < 5 || response.Interval > 600 || response.VerificationURI != fmt.Sprintf("%s/device", c.config.AccountOrigin) {
		return nil, sdkerrors.ErrInvalidDeviceResponse.WithContext("device_begin.response")
	}
	complete, e := url.Parse(response.Complete)
	if e != nil || complete.Fragment != "" || complete.User != nil {
		return nil, sdkerrors.ErrInvalidDeviceResponse.WithContext("device_begin.response").WithCause(e)
	}

	// 完整验证链接只能携带与响应一致的用户码，便于展示和扫码走同一笔授权
	query, e := url.ParseQuery(complete.RawQuery)
	if e != nil || len(query) != 1 || len(query["user_code"]) != 1 || query.Get("user_code") != response.UserCode {
		return nil, sdkerrors.ErrInvalidDeviceResponse.WithContext("device_begin.response").WithCause(e)
	}
	complete.RawQuery = ""
	if complete.String() != response.VerificationURI {
		return nil, sdkerrors.ErrInvalidDeviceResponse.WithContext("device_begin.response")
	}

	interval := time.Duration(response.Interval) * time.Second
	return &DeviceLogin{
		client: c, code: response.DeviceCode, polling: make(chan struct{}, 1),
		info: DeviceLoginInfo{
			UserCode: response.UserCode, VerificationURI: response.VerificationURI, VerificationURIComplete: response.Complete,
			ExpiresAt:    started.Add(time.Duration(response.ExpiresIn) * time.Second),
			PollInterval: interval, NextPollAt: time.Now().Add(interval),
		},
	}, nil
}

// validateDeviceScopes 验证支持的身份和刷新作用域，且不存在重复
func validateDeviceScopes(scopes []string) error {
	if !validIdentityScopes(scopes, true) {
		return sdkerrors.ErrInvalidDeviceScopes.WithContext("device_begin.scopes")
	}
	return nil
}
