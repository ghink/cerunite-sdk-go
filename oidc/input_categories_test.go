package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// requireCategory 检查确切的决策类别及其结构化操作
func requireCategory(t *testing.T, err error, want *sdkerrors.Fault, operation string, excluded ...*sdkerrors.Fault) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatal("unexpected failure category", err, want)
	}

	for _, fault := range excluded {
		if errors.Is(err, fault) {
			t.Fatal("failure retained an unrelated decision category", err, fault)
		}
	}

	if operation != "" {
		var detail *sdkerrors.ContextError

		if !errors.As(err, &detail) || detail.Operation != operation {
			t.Fatal("failure lost structured operation context", err)
		}
	}

	encoded, marshalErr := json.Marshal(err)

	if marshalErr != nil {
		t.Fatal(marshalErr)
	}

	if strings.Contains(fmt.Sprintf("%v %+v %#v %s", err, err, err, encoded), "PRIVATE") {
		t.Fatal("failure formatting exposed diagnostic input")
	}
}

// TestOIDCInputCategories 拒绝无效的调用参数，避免发出凭据请求
func TestOIDCInputCategories(t *testing.T) {
	calls := 0
	transport := businessRoundTrip(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, context.DeadlineExceeded
	})
	client, err := New(Config{Issuer: "https://issuer.example", ClientID: "application", HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}

	binding := strings.Repeat("b", 43)
	cases := []struct {
		name      string
		call      func() error
		want      *sdkerrors.Fault
		operation string
	}{
		{
			"refresh credential",
			func() error { _, e := client.Refresh(context.Background(), "", "subject"); return e },
			sdkerrors.ErrInvalidRefreshInput,
			"refresh.input",
		},

		{
			"refresh subject",
			func() error { _, e := client.Refresh(context.Background(), "PRIVATE-refresh", ""); return e },
			sdkerrors.ErrInvalidRefreshInput,
			"refresh.input",
		},

		{
			"identity credential",
			func() error { _, e := client.UserInfo(context.Background(), "PRIVATE\r\n", "subject"); return e },
			sdkerrors.ErrInvalidUserInfoInput,
			"userinfo.input",
		},

		{
			"identity subject",
			func() error { _, e := client.UserInfo(context.Background(), "PRIVATE-access", ""); return e },
			sdkerrors.ErrInvalidUserInfoInput,
			"userinfo.input",
		},

		{"revocation credential", func() error { return client.Revoke(context.Background(), "") }, sdkerrors.ErrInvalidRevocationInput, "revoke.input"},

		{"login redirect", func() error {
			_, e := client.BeginLogin(context.Background(), LoginOptions{BrowserBinding: binding, RedirectURI: "http://PRIVATE.example"})
			return e
		}, sdkerrors.ErrInvalidLoginRedirect, "login_begin.redirect"},

		{"login scopes", func() error {
			_, e := client.BeginLogin(context.Background(), LoginOptions{
				BrowserBinding: binding, RedirectURI: "https://app.example/callback", Scopes: []string{"unavailable"},
			})
			return e
		}, sdkerrors.ErrUnsupportedIdentityScope, "login_begin.scopes"},

		{"logout input", func() error {
			_, e := client.BeginLogout(context.Background(), "", "https://app.example", binding)
			return e
		}, sdkerrors.ErrInvalidLogoutOptions, "logout_begin.input"},

		{"logout redirect", func() error {
			_, e := client.BeginLogout(context.Background(), "PRIVATE-id", "http://PRIVATE.example", binding)
			return e
		}, sdkerrors.ErrInvalidLogoutOptions, "logout_begin.redirect"},

		{"impersonation options", func() error {
			_, e := client.BeginImpersonation(context.Background(), ImpersonationOptions{})
			return e
		}, sdkerrors.ErrInvalidImpersonationInput, "impersonation.input"},

		{"impersonation proof", func() error {
			_, e := client.CompleteImpersonation(context.Background(), "PRIVATE-state", "ticket", binding)
			return e
		}, sdkerrors.ErrInvalidImpersonationInput, "impersonation_complete.input"},

		{
			"forget proof",
			func() error { return client.ForgetImpersonation(context.Background(), "PRIVATE-state") },
			sdkerrors.ErrInvalidImpersonationInput,
			"impersonation.input",
		},
	}

	// 输入错误不应与凭据验证或本地凭证过期混淆
	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			requireCategory(
				t,
				scenario.call(),
				scenario.want,
				scenario.operation,
				sdkerrors.ErrInvalidToken,
				sdkerrors.ErrInvalidCallback,
				sdkerrors.ErrInvalidImpersonation,
			)
		})
	}

	if calls != 0 {
		t.Fatal("invalid input reached the issuer", calls)
	}
}

// TestOIDCConfigurationCategories 保留未声明签发方拒绝令牌的 URL 原因
func TestOIDCConfigurationCategories(t *testing.T) {
	cases := []struct {
		name      string
		config    Config
		want      *sdkerrors.Fault
		operation string
		cause     error
	}{
		{"client", Config{Issuer: "https://issuer.example"}, sdkerrors.ErrInvalidClientID, "client_config.client_id", nil},

		{"issuer", Config{Issuer: "http://PRIVATE.example", ClientID: "client"}, sdkerrors.ErrInvalidIssuer, "client_config.issuer", sdkerrors.ErrHTTPSRequired},
		{"empty host", Config{Issuer: "https://:443", ClientID: "client"}, sdkerrors.ErrInvalidIssuer, "client_config.issuer", sdkerrors.ErrInvalidURL},
		{"empty query", Config{Issuer: "https://issuer.example?", ClientID: "client"}, sdkerrors.ErrInvalidIssuer, "client_config.issuer", sdkerrors.ErrInvalidURL},
		{"empty fragment", Config{Issuer: "https://issuer.example#", ClientID: "client"},
			sdkerrors.ErrInvalidIssuer, "client_config.issuer", sdkerrors.ErrInvalidURL},

		{
			"account",
			Config{Issuer: "https://issuer.example", ClientID: "client", AccountOrigin: "http://PRIVATE.example"},
			sdkerrors.ErrInvalidAccountOrigin,
			"client_config.account_origin",
			sdkerrors.ErrHTTPSRequired,
		},
	}

	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			_, err := New(scenario.config)
			requireCategory(t, err, scenario.want, scenario.operation, sdkerrors.ErrInvalidToken, sdkerrors.ErrInvalidIssuerEndpoint)

			if scenario.cause != nil && !errors.Is(err, scenario.cause) {
				t.Fatal("configuration failure lost its URL cause")
			}
		})
	}
}
