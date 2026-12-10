package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// categoryStore 将依赖项失败注入到公共事务存储契约中
type categoryStore struct {
	TransactionStore
	failure error
}

// Put 在不发布凭证的情况下返回配置的存储失败信息
func (s *categoryStore) Put(context.Context, string, Transaction) error { return s.failure }

// Consume 返回配置的存储失败信息，但不声明缺乏凭证
func (s *categoryStore) Consume(context.Context, string) (Transaction, error) {
	return Transaction{}, s.failure
}

// TestTransactionDependencyCategories 在浏览器和冒充操作之间保持类型化原因的一致性
func TestTransactionDependencyCategories(t *testing.T) {
	fixture := newIssuerFixture(t)
	cause := &url.Error{Op: "store", URL: "PRIVATE-database", Err: context.Canceled}
	store := &categoryStore{failure: cause}
	client, err := New(Config{
		Issuer: fixture.server.URL, ClientID: "server-client", AllowLocalHTTP: true, Transactions: store,
	})

	if err != nil {
		t.Fatal(err)
	}

	state, binding := strings.Repeat("A", 43), strings.Repeat("b", 43)
	callback := fmt.Sprintf("http://localhost:4000/callback?state=%s&code=private-code", state)
	cases := []struct {
		name      string
		operation string
		call      func() error
	}{
		{"login store", "login_begin.store", func() error {
			_, e := client.BeginLogin(context.Background(), LoginOptions{RedirectURI: "http://localhost:4000/callback", BrowserBinding: binding})
			return e
		}},

		{"logout store", "logout_begin.store", func() error {
			_, e := client.BeginLogout(context.Background(), "PRIVATE-token", "http://localhost:4000/callback", binding)
			return e
		}},

		{"impersonation store", "impersonation_begin.store", func() error {
			_, e := client.BeginImpersonation(context.Background(), ImpersonationOptions{Subject: "subject", Actor: "actor", BrowserBinding: binding})
			return e
		}},

		{"login consume", "callback.consume", func() error { _, e := client.CompleteLogin(context.Background(), callback, binding); return e }},

		{"logout consume", "callback.consume", func() error { return client.CompleteLogout(context.Background(), callback, binding) }},

		{"impersonation consume", "impersonation.consume", func() error {
			_, e := client.CompleteImpersonation(context.Background(), state, state, binding)
			return e
		}},

		{"impersonation forget", "impersonation.consume", func() error { return client.ForgetImpersonation(context.Background(), state) }},
	}

	// 依赖项失败仍然可供检查，不会导致无效的证明决策
	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			err := scenario.call()
			requireCategory(t, err, sdkerrors.ErrTransactionStoreUnavailable, scenario.operation, sdkerrors.ErrInvalidCallback, sdkerrors.ErrInvalidImpersonation)
			var transport *url.Error

			if !errors.Is(err, context.Canceled) || !errors.As(err, &transport) || transport != cause {
				t.Fatal("storage failure chain lost", err)
			}
		})
	}

	if fixture.tokenCalls.Load() != 0 {
		t.Fatal("failed proof storage reached token exchange")
	}
}

// TestTransactionStateCategories 保留没有凭证和有限制容量的决策
func TestTransactionStateCategories(t *testing.T) {
	for _, fault := range []*sdkerrors.Fault{sdkerrors.ErrInvalidCallback, sdkerrors.ErrDuplicateLoginState, sdkerrors.ErrTooManyPendingLogins} {
		requireCategory(t, transactionStoreFailure(fault, "test.store"), fault, "test.store", sdkerrors.ErrTransactionStoreUnavailable)
	}

	fixture := newIssuerFixture(t)
	fixture.client.store = &categoryStore{failure: sdkerrors.ErrInvalidCallback}
	state, binding := strings.Repeat("A", 43), strings.Repeat("b", 43)
	_, err := fixture.client.CompleteImpersonation(context.Background(), state, state, binding)
	requireCategory(
		t,
		err,
		sdkerrors.ErrInvalidImpersonation,
		"impersonation_complete.state",
		sdkerrors.ErrTransactionStoreUnavailable,
		sdkerrors.ErrInvalidImpersonationInput,
	)

	if err = fixture.client.ForgetImpersonation(context.Background(), state); err != nil {
		t.Fatal("absent impersonation cleanup ceased to be idempotent", err)
	}
}

// TestImpersonationResponseCategories 区分畸形签发方授权和操作者归属的本地凭证状态
func TestImpersonationResponseCategories(t *testing.T) {
	for _, mode := range []string{"grant", "actor"} {
		t.Run(mode, func(t *testing.T) {
			fixture := newImpersonationFixture(t, false)
			request, binding := fixture.begin()

			if mode == "grant" {
				fixture.responseChange = func(response map[string]any) { response["expires_in"] = 999 }
			} else {
				fixture.profileChange = func(response map[string]any) { response["act"] = map[string]any{"sub": "PRIVATE-other-actor"} }
			}

			_, err := fixture.complete(request, binding)
			operation := "impersonation_exchange.response"

			if mode == "actor" {
				operation = "impersonation_userinfo.actor"
			}

			requireCategory(t, err, sdkerrors.ErrInvalidImpersonationResponse, operation, sdkerrors.ErrInvalidImpersonation, sdkerrors.ErrInvalidImpersonationInput)

			if fixture.tokenCalls.Load() != 1 {
				t.Fatal("response validation changed the ticket exchange count")
			}

			if mode == "actor" && fixture.revokeCalls.Load() != 1 {
				t.Fatal("invalid actor response lost its issued credential cleanup")
			}

			_, err = fixture.complete(request, binding)
			requireCategory(t, err, sdkerrors.ErrInvalidImpersonation, "impersonation_complete.state", sdkerrors.ErrInvalidImpersonationResponse)
		})
	}
}
