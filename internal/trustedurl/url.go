// Package trustedurl 验证携带凭据的软件开发工具包目标
package trustedurl

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Parse 验证一个受信任的 HTTPS 地址或明确允许的本机地址
func Parse(raw string, localHTTP bool) (*url.URL, error) {
	u, err := parseAddress(raw, localHTTP)
	if err == nil && (u.ForceQuery || u.RawQuery != "") {
		return nil, sdkerrors.ErrInvalidURL
	}
	return u, err
}

// AuthorisationEndpoint 接受固定的路由参数以及由 SDK 生成的登录参数
func AuthorisationEndpoint(raw string, localHTTP bool) (*url.URL, error) {
	u, err := parseAddress(raw, localHTTP)
	if err != nil {
		return nil, err
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, sdkerrors.ErrInvalidURL
	}
	for _, field := range []string{"client_id", "redirect_uri", "response_type", "response_mode", "scope", "state", "nonce",
		"code_challenge", "code_challenge_method", "prompt", "login_hint", "ui_locales", "max_age", "request", "request_uri"} {
		if values.Has(field) {
			return nil, sdkerrors.ErrInvalidURL
		}
	}
	return u, nil
}

// Callback 验证已注册的返回地址及其固定的查询参数
func Callback(raw string, localHTTP bool) (*url.URL, error) {
	u, err := parseAddress(raw, localHTTP)
	if err != nil {
		return nil, err
	}

	// 按字段解析回调查询串，使后续校验能够识别重复参数
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, sdkerrors.ErrInvalidURL.WithContext("callback.query").WithCause(err)
	}
	for _, key := range []string{"state", "code", "error", "error_description", "error_uri", "iss", "session_state"} {
		if values.Has(key) {
			return nil, sdkerrors.ErrInvalidURL
		}
	}
	return u, nil
}

// parseAddress 验证目标主机、传输层以及凭据
func parseAddress(raw string, localHTTP bool) (*url.URL, error) {
	u, e := url.Parse(raw)
	if e != nil {
		return nil, sdkerrors.ErrInvalidURL.WithContext("url.parse").WithCause(e)
	}
	if u.Hostname() == "" || u.User != nil || strings.Contains(raw, "#") || u.Opaque != "" {
		return nil, sdkerrors.ErrInvalidURL
	}
	ip := net.ParseIP(u.Hostname())
	loopback := u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()
	if u.Scheme != "https" && !(localHTTP && loopback && u.Scheme == "http") {
		return nil, sdkerrors.ErrHTTPSRequired
	}
	return u, nil
}

// Origin 验证一个精确的 HTTPS 来源，允许选择性地包含循环回传的例外情况
func Origin(raw string, localHTTP bool) bool {
	value, err := Parse(raw, localHTTP)
	return err == nil && raw == fmt.Sprintf("%s://%s", value.Scheme, value.Host)
}

// MetadataClientID 按标识符的原始字节验证 HTTPS 客户端元数据地址
func MetadataClientID(value string) bool {
	if len(value) > 2048 || strings.ContainsAny(value, "\\#") {
		return false
	}
	for _, char := range value {
		if char < 0x21 || char > 0x7e {
			return false
		}
	}
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Opaque == "" && u.Path != "" && u.Path != "/"
}
