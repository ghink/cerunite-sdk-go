package management

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestManagementWaitersCancelDuringTokenRetrieval 验证被取消的服务员是否仍在进行共享令牌的获取
func TestManagementWaitersCancelDuringTokenRetrieval(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	defer close(release)
	client, err := New(Config{APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2),
		AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	first := make(chan error, 1)
	go func() { _, err := client.access(context.Background()); first <- err }()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	finished := make(chan error, 1)
	go func() { _, err := client.access(ctx); finished <- err }()
	select {
	case err := <-finished:
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, sdkerrors.ErrManagementRequestFailed) {
			t.Fatal("waiting caller lost cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("waiting caller blocked on token retrieval")
	}
	if calls.Load() != 1 {
		t.Fatal("waiting caller sent another token request")
	}
}

// TestManagementCloseDoesNotLockCache 验证撤销操作后系统是否仍处于关闭状态
func TestManagementCloseDoesNotLockCache(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
	}))
	defer server.Close()
	defer close(release)
	client, err := New(Config{APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2),
		AllowLocalHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	client.token = managementFixtureValue("mgt_", 3)
	finished := make(chan error, 1)
	go func() { finished <- client.Close(context.Background()) }()
	<-started

	rejected := make(chan error, 1)
	go func() { rejected <- client.Do(context.Background(), "GET", "/users", nil, nil) }()
	select {
	case err := <-rejected:
		if !errors.Is(err, sdkerrors.ErrManagementClosed) {
			t.Fatal("closed client accepted new work", err)
		}
	case <-time.After(time.Second):
		t.Fatal("revocation blocked a closed-state check")
	}
}
