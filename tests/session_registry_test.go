package sdk_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// externalRegistry 通过公共会话接口独立适应提供的存储
type externalRegistry struct {
	store   oidc.SessionRegistry
	failure error
	seen    context.Context
	calls   int
}

// Register 将验证后的身份注册委托给提供的存储库
func (s *externalRegistry) Register(ctx context.Context, id string, claims *oidc.Claims, expires time.Time) error {
	return s.store.Register(ctx, id, claims, expires)
}

// Active 将失败的查找结果与缺失的会话分别保存
func (s *externalRegistry) Active(ctx context.Context, id string) (bool, error) {
	if s.failure != nil {
		return false, s.failure
	}

	return s.store.Active(ctx, id)
}

// Remove 委托一个应用会话的移除
func (s *externalRegistry) Remove(ctx context.Context, id string) error {
	return s.store.Remove(ctx, id)
}

// ApplyLogout 将验证后的终止权委托给共享存储事务
func (s *externalRegistry) ApplyLogout(ctx context.Context, event *oidc.LogoutEvent) error {
	return s.store.ApplyLogout(ctx, event)
}

// ApplyFrontchannelLogout 捕获请求取消操作，并保留存储失败的信息
func (s *externalRegistry) ApplyFrontchannelLogout(ctx context.Context, cookie, issuer, sid string) error {
	s.seen, s.calls = ctx, s.calls+1

	if s.failure != nil {
		return s.failure
	}

	return s.store.ApplyFrontchannelLogout(ctx, cookie, issuer, sid)
}

// registryClient 创建一个与签发方绑定的客户端，但不使用私有 SDK 成员
func registryClient(t *testing.T) *oidc.Client {
	t.Helper()
	client, err := oidc.New(oidc.Config{Issuer: "https://issuer.example.test", ClientID: "application"})

	if err != nil {
		t.Fatal(err)
	}

	return client
}

// registryClaims 仅为公共存储契约测试数据提供一个身份
func registryClaims(sid string) *oidc.Claims {
	return &oidc.Claims{
		Issuer: "https://issuer.example.test", Subject: "account", SessionID: sid,
		Audience: json.RawMessage(`"application"`), IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Add(time.Minute).Unix(),
	}
}

// registryCookie 仅选择应用的浏览器 cookie
func registryCookie(r *http.Request) string {
	cookie, err := r.Cookie("application_session")

	if err != nil {
		return ""
	}

	return cookie.Value
}

// registryNotification 发送带有精确请求上下文的浏览器通知
func registryNotification(handler http.Handler, ctx context.Context, cookie, issuer, sid string) *httptest.ResponseRecorder {
	request := httptest.NewRequest("GET", fmt.Sprintf("/logout?%s", url.Values{"iss": {issuer}, "sid": {sid}}.Encode()), nil).WithContext(ctx)

	if cookie != "" {
		request.AddCookie(&http.Cookie{Name: "application_session", Value: cookie})
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

// TestExternalSessionRegistrySharesReceiverState 注入不同的适配器，这些适配器由一个共享的注册表支持
func TestExternalSessionRegistrySharesReceiverState(t *testing.T) {
	first, second := registryClient(t), registryClient(t)
	var storage oidc.SessionRegistry = first.NewMemorySessionRegistry()
	ctx := context.Background()

	for id, sid := range map[string]string{"first-cookie": "shared-session", "second-cookie": "shared-session", "other-cookie": "other-session"} {
		if err := storage.Register(ctx, id, registryClaims(sid), time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}

	firstStore, secondStore := &externalRegistry{store: storage}, &externalRegistry{store: storage}
	receivers := []http.Handler{
		first.FrontchannelLogoutHandler(firstStore, registryCookie), second.FrontchannelLogoutHandler(secondStore, registryCookie),
	}

	for _, receiver := range receivers {
		response := registryNotification(receiver, ctx, "first-cookie", "https://untrusted.example.test", "shared-session")

		if response.Code != 200 {
			t.Fatal("unrelated issuer notification was not idempotent")
		}
	}

	if firstStore.calls != 0 || secondStore.calls != 0 {
		t.Fatal("foreign issuer reached application storage")
	}

	// 通过不同的接收者实例结束共享签发方会话
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	response := registryNotification(receivers[1], ctx, "first-cookie", "https://issuer.example.test", "shared-session")

	if response.Code != 200 || secondStore.seen != ctx || secondStore.calls != 1 {
		t.Fatal("injected storage did not receive request context")
	}

	for id, want := range map[string]bool{"first-cookie": false, "second-cookie": false, "other-cookie": true} {
		active, err := firstStore.Active(ctx, id)

		if err != nil || active != want {
			t.Fatal("shared logout state was not visible", err)
		}
	}

	if err := firstStore.Register(
		ctx,
		"delayed-cookie",
		registryClaims("shared-session"),
		time.Now().Add(time.Hour),
	); !errors.Is(err, sdkerrors.ErrSessionWasLoggedOut) {
		t.Fatal("delayed registration bypassed the shared logout record", err)
	}

	response = registryNotification(receivers[0], ctx, "first-cookie", "https://issuer.example.test", "shared-session")

	if response.Code != 200 {
		t.Fatal("another receiver could not replay the logout safely")
	}
}

// TestExternalSessionRegistryFailureIsRetryable 在不泄露依赖诊断信息的情况下，拒绝使用不可用的存储
func TestExternalSessionRegistryFailureIsRetryable(t *testing.T) {
	client := registryClient(t)
	storage := client.NewMemorySessionRegistry()
	ctx := context.Background()

	if err := storage.Register(ctx, "cookie", registryClaims("issuer-session"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	cause := &url.Error{Op: "GET", URL: "https://user:private-store-detail@store.example.test", Err: context.DeadlineExceeded}
	adapter := &externalRegistry{store: storage, failure: cause}
	handler := client.FrontchannelLogoutHandler(adapter, registryCookie)
	response := registryNotification(handler, ctx, "cookie", "https://issuer.example.test", "issuer-session")

	if response.Code != 503 || strings.Contains(response.Body.String(), "private-store-detail") || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("storage failure was not retryable and sanitised")
	}

	active, err := adapter.Active(ctx, "cookie")

	if active || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("failed storage lookup became a live or absent session", err)
	}

	adapter.failure = nil
	active, err = adapter.Active(ctx, "cookie")

	if err != nil || !active {
		t.Fatal("failed operation changed stored session state", err)
	}

	response = registryNotification(handler, ctx, "cookie", "https://issuer.example.test", "issuer-session")

	if response.Code != 200 {
		t.Fatal("storage recovery could not apply the same notification")
	}
}

// TestFrontchannelRejectsMissingRegistry 防止缺失和类型化空存储导致系统崩溃
func TestFrontchannelRejectsMissingRegistry(t *testing.T) {
	client := registryClient(t)
	var empty *externalRegistry

	for _, registry := range []oidc.SessionRegistry{nil, empty} {
		handler := client.FrontchannelLogoutHandler(registry, registryCookie)
		response := registryNotification(handler, context.Background(), "cookie", "https://issuer.example.test", "sid")

		if response.Code != 503 {
			t.Fatal("missing store did not fail closed")
		}
	}
}
