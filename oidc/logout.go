package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// LogoutEvent 包含经过验证的签发方会话终止事件
type LogoutEvent struct {
	// Issuer 标识已验证的签发方
	Issuer string
	// ClientID 标识依赖的应用程序
	ClientID string
	// Subject 选择账号以结束
	Subject string
	// SessionID 选择签发方会话以结束
	SessionID string
	// ID 标识注销事件
	ID string
	// IssuedAt 限制由此事件结束的身份验证
	IssuedAt time.Time
	// ExpiresAt 限制事件接受窗口
	ExpiresAt time.Time
}

// VerifyLogoutToken 验证用于幂等会话终止的回传通道注销令牌
func (c *Client) VerifyLogoutToken(ctx context.Context, raw string) (*LogoutEvent, error) {
	payload, err := c.verifyJWT(ctx, raw, "logout")

	if err != nil {
		return nil, err
	}

	var claims logoutClaims
	var fields map[string]json.RawMessage

	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("logout_token.claims").WithCause(err)
	}
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("logout_token.claims").WithCause(err)
	}
	// 拒绝每一个 nonce 声明
	if _, exists := fields["nonce"]; exists {
		return nil, sdkerrors.ErrInvalidToken
	}

	audiences, err := tokenAudiences(claims.Audience)
	if err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("logout_token.audience").WithCause(err)
	}

	return c.logoutEvent(claims, slices.Contains(audiences, c.config.ClientID))
}

// logoutClaims 包含已签名的回传通道注销载荷
type logoutClaims struct {
	// Issuer 标识签名签发方
	Issuer string `json:"iss"`
	// Audience 标识接收的应用程序
	Audience json.RawMessage `json:"aud"`
	// Subject 选择账号以结束
	Subject string `json:"sub"`
	// SessionID 选择签发方会话以结束
	SessionID string `json:"sid"`
	// ID 标识注销事件
	ID string `json:"jti"`
	// IssuedAt 记录事件发生时间
	IssuedAt int64 `json:"iat"`
	// ExpiresAt 限制事件接受
	ExpiresAt int64 `json:"exp"`
	// Events 包含协议事件对象
	Events map[string]json.RawMessage `json:"events"`
}

// logoutEvent 验证签发方、有效期和终止事件
func (c *Client) logoutEvent(claims logoutClaims, matched bool) (*LogoutEvent, error) {
	now := time.Now().Unix()

	if !matched ||
		claims.Issuer != c.config.Issuer ||
		claims.Subject == "" &&
			claims.SessionID == "" ||
		len(claims.Subject) > 256 ||
		len(claims.SessionID) > 256 ||
		claims.ID == "" ||
		len(claims.ID) > 256 ||
		claims.IssuedAt <= 0 ||
		claims.IssuedAt > now+60 ||
		claims.IssuedAt < now-300 ||
		claims.ExpiresAt <= now-30 ||
		claims.ExpiresAt <= claims.IssuedAt ||
		claims.ExpiresAt > claims.IssuedAt+300 {
		return nil, sdkerrors.ErrInvalidToken
	}

	// 验证令牌确实携带后通道退出事件，再接受它指向的会话
	event, exists := claims.Events["http://schemas.openid.net/event/backchannel-logout"]
	var object map[string]json.RawMessage

	if !exists {
		return nil, sdkerrors.ErrInvalidToken
	}
	if err := json.Unmarshal(event, &object); err != nil || object == nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("logout_token.event").WithCause(err)
	}

	return &LogoutEvent{
		Issuer:    claims.Issuer,
		ClientID:  c.config.ClientID,
		Subject:   claims.Subject,
		SessionID: claims.SessionID,
		ID:        claims.ID,
		IssuedAt:  time.Unix(claims.IssuedAt, 0),
		ExpiresAt: time.Unix(claims.ExpiresAt, 0),
	}, nil
}

// BackchannelLogoutHandler 验证已签名的解除登录请求，并应用会话终止操作
func (c *Client) BackchannelLogoutHandler(apply func(context.Context, *LogoutEvent) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(405)
			return
		}

		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

		if err != nil || media != "application/x-www-form-urlencoded" {
			http.Error(w, sdkerrors.ErrInvalidLogoutRequest.Error(), http.StatusBadRequest)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 65536)

		if r.ParseForm() != nil || len(r.PostForm["logout_token"]) != 1 || strings.TrimSpace(r.PostForm.Get("logout_token")) != r.PostForm.Get("logout_token") {
			http.Error(w, sdkerrors.ErrInvalidLogoutRequest.Error(), http.StatusBadRequest)
			return
		}

		// 在应用会话终止之前，先验证已签名事件
		event, err := c.VerifyLogoutToken(r.Context(), r.PostForm.Get("logout_token"))

		if err != nil {
			if retryableLogoutVerification(err) {
				http.Error(w, sdkerrors.ErrLogoutUnavailable.Error(), http.StatusServiceUnavailable)
				return
			}

			http.Error(w, sdkerrors.ErrInvalidLogoutRequest.Error(), http.StatusBadRequest)
			return
		}

		if apply == nil || apply(r.Context(), event) != nil {
			http.Error(w, sdkerrors.ErrLogoutUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(200)
	})
}

// retryableLogoutVerification 区分无效的令牌和无法验证的令牌
func retryableLogoutVerification(err error) bool {
	return err != nil && !errors.Is(err, sdkerrors.ErrInvalidToken)
}
