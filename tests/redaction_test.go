package sdk_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/api"
	"git.ghink.net/ghink/cerunite-sdk-go/management"
	"git.ghink.net/ghink/cerunite-sdk-go/minibackend"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/personal"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestCredentialFormatting 检查私有 SDK 状态的意外格式问题
func TestCredentialFormatting(t *testing.T) {
	const secret = "private-fixture-value"
	client, err := oidc.New(oidc.Config{Issuer: "https://issuer.example", ClientID: "client", ClientSecret: secret})
	if err != nil {
		t.Fatal(err)
	}

	claims := oidc.Claims{Subject: secret, Nonce: secret, SessionID: secret, Values: map[string]any{"claim": secret}}
	for _, value := range []interface {
		fmt.Stringer
		fmt.GoStringer
	}{
		oidc.Config{ClientSecret: secret}, oidc.TokenSet{AccessToken: secret, RefreshToken: secret},
		oidc.Transaction{Verifier: secret}, management.Config{ClientSecret: secret}, personal.Config{Token: secret},
		oidc.MiniInteractionInput{Code: secret}, oidc.MiniLoginOptions{PlatformCode: secret},
		oidc.LoginResult{Tokens: oidc.TokenSet{AccessToken: secret}}, client,
		claims, &claims, oidc.TokenVerificationResult{Claims: &claims}, &oidc.RefreshResult{Claims: &claims},
		oidc.DeviceLoginInfo{UserCode: secret}, oidc.MiniLoginInfo{},
		oidc.ImpersonationOptions{BrowserBinding: secret}, oidc.ImpersonationRequest{State: secret},
		oidc.ImpersonationInfo{Subject: secret}, minibackend.Config{ConnectionID: secret},
	} {
		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			if strings.Contains(fmt.Sprintf(format, value), secret) {
				t.Fatalf("formatting leaked private state from %T", value)
			}
		}
	}
}

// apiCredentialValues 列出生成的 API 载荷、结果以及包含私有值的会话状态
func apiCredentialValues(secret string) []any {
	issued := api.PostAccountPersonalTokensResponse{Token: secret}
	return []any{
		api.PostAuthLoginBody{Identifier: secret, Password: secret}, api.PostAuthLoginInput{Body: api.PostAuthLoginBody{Password: secret}},
		api.VerificationInput{Code: secret}, &api.VerificationInput{Code: secret}, issued, &issued,
		api.PostAdminUsersResponse{InitialPassword: secret}, api.PostAdminClientsResponse{ClientSecret: &secret},
		api.PostAdminClientsByIDRotateSecretResponse{ClientSecret: secret}, api.ConnectorInput{Secrets: map[string]string{"key": secret}},
		api.DirectMiniProgramInput{AppSecret: &secret, PrivateKey: &secret}, api.PostAdminUsersByUIDImpersonationsResponse{SubjectToken: secret},
		api.PostAccountTOTPBeginResponse{Secret: secret}, api.PostAccountRecoveryCodesResponse{RecoveryCodes: []string{secret}},
		api.SessionResult{CSRFToken: secret}, api.Page[api.AdminUser]{Items: []api.AdminUser{{UID: secret}}},
		[]api.AccountApplication{{ClientID: secret}}, api.PasskeyJSON{"response": api.JSONValue(fmt.Sprintf("\"%s\"", secret))},
		api.GetAdminUsersQuery{Q: &secret}, api.SessionCookie{Value: secret},
		api.SessionState{Cookies: []api.SessionCookie{{Value: secret}}, CSRFTokens: map[api.Audience]string{api.Account: secret}},
		&api.Error{PublicMessage: secret, ErrorKey: "reauthentication_required"},
	}
}

// TestAPIValueFormatting 验证生成的 API 值和会话状态的意外格式问题
func TestAPIValueFormatting(t *testing.T) {
	const secret = "private-fixture-value"

	for _, value := range apiCredentialValues(secret) {
		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			if strings.Contains(fmt.Sprintf(format, value), secret) {
				t.Fatalf("formatting leaked private state from %T", value)
			}
		}
	}
}

// TestProtocolErrorCategories 检查功能包之间的公共错误链
func TestProtocolErrorCategories(t *testing.T) {
	for _, value := range []error{&oidc.OAuthError{}, &management.Error{}, &personal.Error{}, &api.Error{}} {
		var fault *sdkerrors.Fault

		if !errors.As(value, &fault) || value.Error() != fault.Error() {
			t.Fatal("protocol category lost")
		}
	}

	constructed := &api.Error{Status: 403, ErrorKey: "reauthentication_required"}

	if !errors.Is(constructed, sdkerrors.ErrAPIRejected) || constructed.Error() != sdkerrors.ErrAPIRejected.Error() {
		t.Fatal("constructed API error lost its rejection category")
	}
}
