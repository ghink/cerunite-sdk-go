package oidc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestMalformedTokenKeepsTypedCause 验证解码器详细信息是否仍然可供明确检查
func TestMalformedTokenKeepsTypedCause(t *testing.T) {
	header := base64.RawURLEncoding.EncodeToString([]byte("{PRIVATE"))
	var client Client
	_, err := client.VerifyIDToken(context.Background(), fmt.Sprintf("%s.payload.signature", header), "nonce", "")
	var syntax *json.SyntaxError
	if !errors.Is(err, sdkerrors.ErrInvalidToken) || !errors.As(err, &syntax) || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("invalid token lost its typed cause or exposed private data")
	}
}

// observedRefreshWait 当并发调用者进入其等待状态时，进行报告
type observedRefreshWait struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

// Done 表明 SDK 已检查并发调用者是否可以等待
func (ctx *observedRefreshWait) Done() <-chan struct{} {
	ctx.once.Do(func() { close(ctx.waiting) })
	return ctx.Context.Done()
}

// TestRefreshSharesRotation 验证等待的调用者无法重放正在传输中的凭据
func TestRefreshSharesRotation(t *testing.T) {
	f := newIssuerFixture(t)
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	transport := f.server.Client().Transport
	f.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth/token" {
			close(started)
			<-release
		}
		return transport.RoundTrip(r)
	})
	ctx := context.Background()
	first := make(chan error, 1)
	go func() {
		_, err := f.client.Refresh(ctx, "refresh-secret", "user-uid")
		first <- err
	}()
	<-started

	// 拒绝另一个主体，让被取消的服务员离开而不进行轮换
	if _, err := f.client.Refresh(ctx, "refresh-secret", "another-user"); !errors.Is(err, sdkerrors.ErrInvalidRefreshInput) {
		t.Fatal("credential accepted for another subject", err)
	}
	waiting, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	if _, err := f.client.Refresh(waiting, "refresh-secret", "user-uid"); !errors.Is(err, context.DeadlineExceeded) || IsRefreshRetryable(err) {
		t.Fatal("waiter lost cancellation or could retry an uncertain exchange", err)
	}

	// 同一个主体的调用者会收到初始交换的结果
	second := make(chan error, 1)
	observed := &observedRefreshWait{Context: ctx, waiting: make(chan struct{})}
	go func() {
		result, err := f.client.Refresh(observed, "refresh-secret", "user-uid")
		if err == nil && result.Tokens.RefreshToken != "rotated-refresh-secret" {
			t.Error("waiter did not receive rotated credential")
		}
		second <- err
	}()
	<-observed.waiting
	release <- struct{}{}
	if err := errors.Join(<-first, <-second); err != nil || f.tokenCalls.Load() != 1 {
		t.Fatal("refresh was not performed once", err)
	}
}

// TestRefreshLeaderCancellationKeepsASharedExchange 让另一个调用者完成相同的轮换
func TestRefreshLeaderCancellationKeepsASharedExchange(t *testing.T) {
	f := newIssuerFixture(t)

	// 在第二个调用者加入时，保持交换进行中
	started, release := make(chan struct{}), make(chan struct{}, 1)
	defer close(release)
	transport := f.server.Client().Transport
	f.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth/token" {
			close(started)
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-release:
			}
		}
		return transport.RoundTrip(r)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := make(chan error, 1)
	go func() {
		_, err := f.client.Refresh(ctx, "refresh-secret", "user-uid")
		first <- err
	}()
	<-started

	second := make(chan error, 1)
	observed := &observedRefreshWait{Context: context.Background(), waiting: make(chan struct{})}
	go func() {
		result, err := f.client.Refresh(observed, "refresh-secret", "user-uid")
		if err == nil && result.Tokens.RefreshToken != "rotated-refresh-secret" {
			t.Error("waiter did not receive the rotated credential")
		}
		second <- err
	}()
	<-observed.waiting

	// 在允许签发方返回结果之前，先撤销领导者角色
	cancel()
	if !errors.Is(<-first, context.Canceled) {
		t.Fatal("leader did not retain its cancellation")
	}
	release <- struct{}{}
	if err := <-second; err != nil || f.tokenCalls.Load() != 1 {
		t.Fatal("leader cancellation interrupted the shared exchange", err)
	}
}

// TestSigningKeyCacheLifetime 检查广告、上限和默认缓存生命周期
func TestSigningKeyCacheLifetime(t *testing.T) {
	for value, want := range map[string]time.Duration{
		"max-age=37": 37 * time.Second, "public, max-age=0": 0,
		"max-age=9999": time.Hour, "max-age=-1": 0,
		"MAX-AGE=0": 0, `max-age="37"`: 37 * time.Second,
		`extension="key,max-age=0,end"`: 15 * time.Minute, "max-age=300, No-Store": 0,
	} {
		if got := metadataLifetime(http.Header{"Cache-Control": {value}}, time.Time{}); got != want {
			t.Errorf("%q returned %v, expected %v", value, got, want)
		}
	}
	if got := metadataLifetime(http.Header{"Cache-Control": {"public", "MAX-AGE=0"}}, time.Time{}); got != 0 {
		t.Errorf("second cache directive line returned %v", got)
	}
}

// TestTransactionCapacityIsolatesPurposes 验证有效期和独立能力
func TestTransactionCapacityIsolatesPurposes(t *testing.T) {
	store := NewMemoryTransactionStore()
	now := time.Now()
	store.now = func() time.Time { return now }
	ctx := context.Background()
	tx := Transaction{Purpose: "login", ExpiresAt: now.Add(time.Minute)}
	for index := range 2500 {
		if err := store.Put(ctx, time.Unix(int64(index), 0).String(), tx); err != nil {
			t.Fatal(err)
		}
	}

	// 在登录次数达到限制时，保留其他事务目的使用权
	if err := store.Put(ctx, "overflow", tx); !errors.Is(err, sdkerrors.ErrTooManyPendingLogins) {
		t.Fatal("login allowance not enforced", err)
	}
	if err := store.Put(ctx, "logout", Transaction{Purpose: "logout", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal("login allowance exhausted logout capacity", err)
	}

	// 仅释放过期的容量，保留有效的事务记录
	now = tx.ExpiresAt
	if err := store.Put(ctx, "renewed", Transaction{Purpose: "login", ExpiresAt: now.Add(time.Minute)}); err != nil {
		t.Fatal("expired capacity was not released", err)
	}
	if _, err := store.Consume(ctx, "logout"); err != nil {
		t.Fatal("pruning discarded live transaction", err)
	}
}

// TestFixedCallbackQuery 在回调入口点绑定已注册的值
func TestFixedCallbackQuery(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	binding := strings.Repeat("b", 32)
	const registered = "http://localhost:4000/callback?tenant=blue&tag=first&tag=second"

	for _, fixed := range []string{"tenant=blue&tag=first&tag=second", "tenant=red", "tenant=blue&tag=second&tag=first", ""} {
		for _, queryOnly := range []bool{false, true} {
			checkFixedCallback(t, f.client, registered, binding, fixed, queryOnly)
		}
	}
	_, err := f.client.BeginLogin(ctx, LoginOptions{BrowserBinding: binding, RedirectURI: fmt.Sprintf("%s&state=fixed", registered)})
	if !errors.Is(err, sdkerrors.ErrInvalidLoginRedirect) {
		t.Fatal("reserved response parameter accepted", err)
	}
}

// checkFixedCallback 通过选定的回调入口点验证一笔新的事务
func checkFixedCallback(t *testing.T, client *Client, registered, binding, fixed string, queryOnly bool) {
	t.Helper()
	ctx := context.Background()
	raw, err := client.BeginLogin(ctx, LoginOptions{BrowserBinding: binding, RedirectURI: registered})
	if err != nil {
		t.Fatal(err)
	}
	request, _ := url.Parse(raw)
	if request.Query().Get("redirect_uri") != registered {
		t.Fatal("registered address changed")
	}

	callback, _ := url.Parse(registered)
	query, _ := url.ParseQuery(fixed)
	query.Set("state", request.Query().Get("state"))
	query.Set("error", "access_denied")
	callback.RawQuery = query.Encode()
	if queryOnly {
		_, err = client.CompleteLoginQuery(ctx, query, binding)
	} else {
		_, err = client.CompleteLogin(ctx, callback.String(), binding)
	}

	var rejection *OAuthError
	if fixed == "tenant=blue&tag=first&tag=second" {
		if !errors.As(err, &rejection) || rejection.Code != OAuthCodeAccessDenied {
			t.Fatal("registered callback lost its response", err)
		}
	} else if !errors.Is(err, sdkerrors.ErrInvalidCallback) {
		t.Fatal("changed fixed parameters accepted", err)
	}
}

// TestCallbackQueryRetainsKnownRejections 验证回调绑定和安全的协议错误代码
func TestCallbackQueryRetainsKnownRejections(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	binding := strings.Repeat("b", 43)
	loginURL := f.begin(binding)
	start, err := url.Parse(loginURL)
	if err != nil {
		t.Fatal(err)
	}
	query := url.Values{"state": {start.Query().Get("state")}, "error": {OAuthCodeInteractionRequired}}
	if _, err := f.client.CompleteLogin(ctx, fmt.Sprintf("/callback?%s", query.Encode()), binding); !errors.Is(err, sdkerrors.ErrInvalidCallback) {
		t.Fatal("relative callback accepted", err)
	}
	_, err = f.client.CompleteLoginQuery(ctx, query, binding)
	var rejection *OAuthError
	if !errors.As(err, &rejection) || rejection.Code != OAuthCodeInteractionRequired || rejection.Source != OAuthSourceCallback || f.tokenCalls.Load() != 0 {
		t.Fatal("callback rejection lost its protocol code", err)
	}

	if code := callbackFailure("request_uri_not_supported").Code; code != OAuthCodeRequestURIUnsupported {
		t.Fatal("callback lost the unsupported request URI code")
	}
	if code := callbackFailure("private arbitrary error").Code; code != OAuthCodeRequestFailed {
		t.Fatal("callback exposed an unrecognised value")
	}
}
