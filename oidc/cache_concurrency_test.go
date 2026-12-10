package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestIssuerLoadsHonourWaitingCancellation 在不取消共享发现或密钥检索的情况下进行取消操作
func TestIssuerLoadsHonourWaitingCancellation(t *testing.T) {
	for _, endpoint := range []string{"/.well-known/openid-configuration", "/keys"} {
		t.Run(endpoint, func(t *testing.T) {
			f := newIssuerFixture(t)
			if endpoint == "/keys" {
				if _, err := f.client.Discover(context.Background()); err != nil {
					t.Fatal(err)
				}
			}

			started, release := make(chan struct{}), make(chan struct{})
			var requests atomic.Int32
			original := f.client.http.Transport
			if original == nil {
				original = http.DefaultTransport
			}
			f.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == endpoint {
					if requests.Add(1) == 1 {
						close(started)
					}
					<-release
				}
				return original.RoundTrip(r)
			})

			// 使用调用者上下文加载签名密钥
			load := func(ctx context.Context) error {
				if endpoint == "/keys" {
					_, err := f.client.verificationKey(ctx, "current")
					return err
				}
				_, err := f.client.Discover(ctx)
				return err
			}

			first := make(chan error, 1)
			go func() { first <- load(context.Background()) }()
			defer func() {
				close(release)
				if err := <-first; err != nil {
					t.Error("shared load failed after another caller cancelled", err)
				}
			}()
			<-started

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer cancel()
			finished := make(chan error, 1)
			go func() { finished <- load(ctx) }()
			select {
			case err := <-finished:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal("waiting caller lost cancellation", err)
				}
			case <-time.After(time.Second):
				t.Fatal("waiting caller blocked on the shared load")
			}
			if requests.Load() != 1 {
				t.Fatal("waiting caller started another request")
			}

			if endpoint == "/keys" {
				cached := make(chan error, 1)
				go func() { _, err := f.client.Discover(context.Background()); cached <- err }()
				select {
				case err := <-cached:
					if err != nil {
						t.Fatal(err)
					}
				case <-time.After(time.Second):
					t.Fatal("key retrieval blocked cached discovery")
				}
			}
		})
	}
}

// TestExpiredSigningKeyFailureIsThrottled 验证已知已过期的密钥是否都产生了失败的刷新结果
func TestExpiredSigningKeyFailureIsThrottled(t *testing.T) {
	f := newIssuerFixture(t)
	if _, err := f.client.VerifyIDTokenWithoutNonce(context.Background(), f.sign(f.baseClaims()), "access-secret"); err != nil {
		t.Fatal(err)
	}
	f.client.signing.keysExpire = time.Time{}
	var requests atomic.Int32
	f.client.http.Transport = businessRoundTrip(func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, context.DeadlineExceeded
	})
	for range 3 {
		_, err := f.client.VerifyIDTokenWithoutNonce(context.Background(), f.sign(f.baseClaims()), "access-secret")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("key retrieval failure lost its cause", err)
		}
	}
	if requests.Load() != 1 {
		t.Fatal("expired key repeatedly fetched during failure throttle")
	}
}

// TestChangedKeyAddressSeparatesConcurrentLoads 保留早期响应和退避策略，不将其包含在当前密钥集中
func TestChangedKeyAddressSeparatesConcurrentLoads(t *testing.T) {
	f := newIssuerFixture(t)
	started, release := make(chan struct{}), make(chan struct{})
	original := f.client.http.Transport
	if original == nil {
		original = http.DefaultTransport
	}
	f.client.http.Transport = businessRoundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/previous":
			close(started)
			<-release
		case "/unavailable":
			return nil, context.DeadlineExceeded
		}
		request := r.Clone(r.Context())
		request.URL.Path = "/keys"
		return original.RoundTrip(request)
	})

	// 在选定新地址之前，保持之前的请求处于待处理状态
	read := func(ctx context.Context, path string) error {
		return f.client.prepareSigningKeys(ctx, Discovery{JWKSURI: fmt.Sprint(f.server.URL, path)})
	}
	first := make(chan error, 1)
	go func() { first <- read(context.Background(), "/previous") }()
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	finishPrevious := sync.OnceFunc(func() {
		close(release)
		if err := <-first; err != nil {
			t.Error(err)
		}
	})
	defer finishPrevious()

	// 在新的地址恢复后，完成之前的加载任务
	if err := read(ctx, "/unavailable"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if err := read(ctx, "/current"); err != nil {
		t.Fatal(err)
	}
	finishPrevious()
	if err := read(ctx, "/current"); err != nil || f.keyCalls.Load() != 2 {
		t.Fatal("current key retrieval was not shared", err)
	}
}

// expireKeyBackoff 使现有密钥检索再次可行
func (f *issuerFixture) expireKeyBackoff() {
	if cache := f.client.signing; cache != nil {
		cache.mu.Lock()
		cache.keysFetchedAt = time.Time{}
		cache.mu.Unlock()
	}
}
