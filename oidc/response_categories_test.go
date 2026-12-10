package oidc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestDeviceFailureCategories 分离配置、调用者作用域、签发方指令和最终凭证
func TestDeviceFailureCategories(t *testing.T) {
	fixture := newDeviceFixture(t)
	ctx := context.Background()
	_, err := fixture.client.BeginDeviceLogin(ctx, []string{"openid", "PRIVATE-scope"})
	requireCategory(t, err, sdkerrors.ErrInvalidDeviceScopes, "device_begin.scopes", sdkerrors.ErrInvalidDeviceLogin, sdkerrors.ErrInvalidDeviceResponse)
	fixture.response["verification_uri"] = "https://PRIVATE.example/device"
	_, err = fixture.client.BeginDeviceLogin(ctx, []string{"openid", "profile", "offline_access"})
	requireCategory(t, err, sdkerrors.ErrInvalidDeviceResponse, "device_begin.response", sdkerrors.ErrInvalidDeviceLogin, sdkerrors.ErrInvalidDeviceScopes)

	// 不同的客户端配置和缺失的可选能力是两种不同的决定
	confidential := newIssuerFixture(t)
	_, err = confidential.client.BeginDeviceLogin(ctx, nil)
	requireCategory(t, err, sdkerrors.ErrInvalidDeviceConfig, "device_begin.config", sdkerrors.ErrInvalidDeviceLogin)
	public := newMiniFixture(t)
	_, err = public.client.BeginDeviceLogin(ctx, nil)
	requireCategory(
		t,
		err,
		sdkerrors.ErrNoDeviceAuthorisationEndpoint,
		"device_begin.discovery",
		sdkerrors.ErrInvalidDeviceConfig,
		sdkerrors.ErrInvalidDeviceResponse,
	)
	fixture.response["verification_uri"] = "https://accounts.example/device"
	flow := fixture.begin()
	flow.Forget()
	_, err = flow.Poll(ctx)
	requireCategory(t, err, sdkerrors.ErrInvalidDeviceLogin, "", sdkerrors.ErrInvalidDeviceConfig, sdkerrors.ErrInvalidDeviceResponse)
}

// TestMiniFailureCategories 分离关联输入，处理格式错误的签发方回复以及关闭凭证
func TestMiniFailureCategories(t *testing.T) {
	fixture := newMiniFixture(t)
	flow := fixture.begin()
	ctx := context.Background()
	_, err := flow.Interaction(ctx, MiniInteractionInput{Action: "PRIVATE-action"})
	requireCategory(t, err, sdkerrors.ErrInvalidMiniInteractionInput, "mini_interaction.action", sdkerrors.ErrInvalidMiniLogin, sdkerrors.ErrInvalidMiniResponse)
	original := fixture.native
	fixture.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "PRIVATE-status"})
	})
	_, err = flow.Interaction(ctx, MiniInteractionInput{Action: "inspect"})
	requireCategory(t, err, sdkerrors.ErrInvalidMiniResponse, "mini_interaction.response", sdkerrors.ErrInvalidMiniLogin, sdkerrors.ErrInvalidMiniInteractionInput)
	err = flow.Cancel(ctx)
	requireCategory(t, err, sdkerrors.ErrInvalidMiniResponse, "mini_cancel.response", sdkerrors.ErrInvalidMiniLogin)

	if flow.Closed() {
		t.Fatal("unconfirmed cancellation discarded native proof")
	}

	// 终端结构错误导致凭证被消耗，同时仍保留响应失败类别
	fixture.native = original
	fixture.result = "bad_state"
	_, err = flow.Poll(ctx)
	requireCategory(t, err, sdkerrors.ErrInvalidMiniResponse, "mini_complete.response", sdkerrors.ErrInvalidMiniLogin)

	if !flow.Closed() {
		t.Fatal("terminal response retained reusable proof")
	}

	_, err = flow.Interaction(ctx, MiniInteractionInput{Action: "inspect"})
	requireCategory(t, err, sdkerrors.ErrInvalidMiniLogin, "mini_interaction.state", sdkerrors.ErrInvalidMiniResponse)
}

// TestIdentityResponseCategories 区分不匹配的个人资料和无效的签名凭证
func TestIdentityResponseCategories(t *testing.T) {
	fixture := newIssuerFixture(t)
	_, err := fixture.client.UserInfo(context.Background(), "access-secret", "PRIVATE-other-subject")
	requireCategory(t, err, sdkerrors.ErrInvalidUserInfoResponse, "userinfo.subject", sdkerrors.ErrInvalidToken, sdkerrors.ErrInvalidUserInfoInput)
	_, err = fixture.client.VerifyIDTokenWithoutNonce(context.Background(), "PRIVATE-invalid-token", "")
	requireCategory(t, err, sdkerrors.ErrInvalidToken, "", sdkerrors.ErrInvalidUserInfoResponse, sdkerrors.ErrInvalidRefreshInput)
}

// TestDiscoveryResponseCategories 区分格式错误的签发方端点和本地客户端配置
func TestDiscoveryResponseCategories(t *testing.T) {
	for _, missing := range []string{"invalid endpoint", "revocation endpoint"} {
		t.Run(missing, func(t *testing.T) {
			fixture := newIssuerFixture(t)
			fixture.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
				base := fixture.server.URL
				doc := Discovery{
					Issuer:                base,
					AuthorizationEndpoint: fmt.Sprintf("%s/authorize", base),
					TokenEndpoint:         fmt.Sprintf("%s/oauth/token", base),
					UserInfoEndpoint:      fmt.Sprintf("%s/userinfo", base),
					JWKSURI:               fmt.Sprintf("%s/keys", base),
				}

				if missing == "invalid endpoint" {
					doc.TokenEndpoint = "http://PRIVATE.example"
				}

				return refreshVerificationResponse(r, 200, doc), nil
			})
			err := fixture.client.Revoke(context.Background(), "PRIVATE-access")

			if missing == "invalid endpoint" {
				requireCategory(t, err, sdkerrors.ErrInvalidIssuerEndpoint, "discovery.endpoint", sdkerrors.ErrInvalidIssuer, sdkerrors.ErrInvalidRevocationInput)
			} else {
				requireCategory(t, err, sdkerrors.ErrNoRevocationEndpoint, "revoke.discovery", sdkerrors.ErrInvalidRevocationInput)
			}
		})
	}
}
