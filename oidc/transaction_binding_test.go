package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestLoginRetriesDiscoveryBeforeExchange 同时验证两种回调形式，使用共享的事务存储
func TestLoginRetriesDiscoveryBeforeExchange(t *testing.T) {
	for _, route := range []string{"address", "query"} {
		t.Run(route, func(t *testing.T) {
			f := newIssuerFixture(t)
			binding := strings.Repeat("fixture-binding-", 3)
			address := f.begin(binding)
			callback, err := url.Parse(address)
			if err != nil {
				t.Fatal(err)
			}

			// 在发现服务暂时不可用时，处理新客户端的回调请求
			cfg := f.client.config
			cfg.Transactions = f.client.store
			var unavailable atomic.Bool
			unavailable.Store(true)
			cfg.HTTPClient = &http.Client{Transport: businessRoundTrip(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/.well-known/openid-configuration" && unavailable.Swap(false) {
					return refreshVerificationResponse(r, http.StatusServiceUnavailable, nil), nil
				}
				return f.server.Client().Transport.RoundTrip(r)
			})}

			replica, err := New(cfg)
			if err != nil {
				t.Fatal(err)
			}
			// 完成操作会将相同的回调提交到选定的入口点
			complete := func() error {
				if route == "query" {
					_, err := replica.CompleteLoginQuery(context.Background(), callback.Query(), binding)
					return err
				}
				_, err := replica.CompleteLogin(context.Background(), address, binding)
				return err
			}

			if err := complete(); err == nil || f.tokenCalls.Load() != 0 {
				t.Fatal("discovery failure reached token exchange")
			}
			if err := complete(); err != nil {
				t.Fatal("callback did not recover after discovery", err)
			}
			if err := complete(); !errors.Is(err, sdkerrors.ErrInvalidCallback) || f.tokenCalls.Load() != 1 {
				t.Fatal("callback was not consumed once")
			}
		})
	}
}

// TestSharedTransactionsRejectForeignClients 验证隔离性，同时不消耗所有者的凭证
func TestSharedTransactionsRejectForeignClients(t *testing.T) {
	for _, foreignIssuer := range []bool{true, false} {
		t.Run(map[bool]string{true: "issuer", false: "client"}[foreignIssuer], func(t *testing.T) {
			a, b := newIssuerFixture(t), newIssuerFixture(t)
			store := NewMemoryTransactionStore()
			a.client.store, b.client.store = store, store
			if !foreignIssuer {
				b.client.config.Issuer = a.client.config.Issuer
				b.client.config.ClientID = "other-client"
			}

			binding := strings.Repeat("fixture-binding-", 3)
			callback := a.begin(binding)
			u, _ := url.Parse(callback)
			q := u.Query()
			q.Set("iss", b.client.config.Issuer)
			u.RawQuery = q.Encode()

			if _, err := b.client.CompleteLogin(context.Background(), u.String(), binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) {
				t.Fatal("foreign client accepted a transaction", err)
			}
			if b.tokenCalls.Load() != 0 || a.tokenCalls.Load() != 0 {
				t.Fatal("foreign callback sent a proof to a token endpoint")
			}
			if _, err := a.client.CompleteLogin(context.Background(), callback, binding); err != nil {
				t.Fatal("foreign attempt consumed the owner's transaction", err)
			}
		})
	}
}

// TestLogoutTransactionsKeepClientAndPurpose 验证注销证明与登录及其他签发方的隔离性
func TestLogoutTransactionsKeepClientAndPurpose(t *testing.T) {
	a, b := newIssuerFixture(t), newIssuerFixture(t)
	store := NewMemoryTransactionStore()
	a.client.store, b.client.store = store, store
	binding := strings.Repeat("fixture-binding-", 3)
	location, err := a.client.BeginLogout(context.Background(), "fixture-id-token", "http://localhost:4000/callback", binding)
	if err != nil {
		t.Fatal(err)
	}

	u, _ := url.Parse(location)
	callback := fmt.Sprintf("http://localhost:4000/callback?state=%s", u.Query().Get("state"))
	if err = b.client.CompleteLogout(context.Background(), callback, binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) {
		t.Fatal("foreign logout transaction accepted", err)
	}
	if _, err = a.client.CompleteLogin(context.Background(), callback, binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) {
		t.Fatal("logout accepted as a login transaction", err)
	}

	if err = a.client.CompleteLogout(context.Background(), callback, binding); err != nil {
		t.Fatal("wrong purpose consumed the logout transaction", err)
	}
	if err = a.client.CompleteLogout(context.Background(), callback, binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) {
		t.Fatal("logout callback replay accepted", err)
	}
}

// TestStoredTransactionOwnershipIsValidated 验证存储的内容以及命名空间
func TestStoredTransactionOwnershipIsValidated(t *testing.T) {
	for _, field := range []string{"issuer", "client", "purpose"} {
		t.Run(field, func(t *testing.T) {
			f := newIssuerFixture(t)
			binding := strings.Repeat("fixture-binding-", 3)
			callback := f.begin(binding)
			u, _ := url.Parse(callback)
			store := f.client.store.(*MemoryTransactionStore)
			key := f.client.transactionKey("login", u.Query().Get("state"))
			tx := store.entries[key]

			switch field {
			case "issuer":
				tx.Issuer = "https://foreign.test"
			case "client":
				tx.ClientID = "foreign-client"
			case "purpose":
				tx.Purpose = "logout"
			}
			store.entries[key] = tx

			if _, err := f.client.CompleteLogin(context.Background(), callback, binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) || f.tokenCalls.Load() != 0 {
				t.Fatal("stored ownership mismatch did not fail before exchange", err)
			}
		})
	}
}
