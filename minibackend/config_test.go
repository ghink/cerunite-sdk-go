package minibackend

import (
	"errors"
	"fmt"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestIndependentLocalHTTPPolicy 需要业务后端自身的开发传输许可
func TestIndependentLocalHTTPPolicy(t *testing.T) {
	fixture := newMiniFixture(t)
	config := Config{
		Client: fixture.client, ConnectionID: "connection",
		Origin: "http://localhost:4005", RedirectURI: "http://localhost:4000/callback",
	}
	if backend, err := New(config); backend != nil || !errors.Is(err, sdkerrors.ErrInvalidBusinessAPIOrigin) {
		t.Fatal("issuer transport permission authorised a business HTTP origin", err)
	}
	config.Origin = "https://business.example"
	if backend, err := New(config); backend != nil || !errors.Is(err, sdkerrors.ErrInvalidMiniBackendRedirect) || !errors.Is(err, sdkerrors.ErrHTTPSRequired) {
		t.Fatal("business HTTP callback did not require explicit permission")
	}

	config.AllowLocalHTTP = true
	config.RedirectURI = fmt.Sprintf("%s?tenant=blue", config.RedirectURI)
	if _, err := New(config); err != nil {
		t.Fatal(err)
	}
	config.Origin = "http://remote.example"
	if backend, err := New(config); backend != nil || !errors.Is(err, sdkerrors.ErrInvalidBusinessAPIOrigin) {
		t.Fatal("development permission accepted a remote HTTP origin", err)
	}
}

// TestBackendRejectsUninitialisedClients 在创建会话状态之前，拒绝缺少参数和零值的协议客户端
func TestBackendRejectsUninitialisedClients(t *testing.T) {
	for _, client := range []*oidc.Client{nil, new(oidc.Client)} {
		backend, err := New(Config{
			Client: client, ConnectionID: "connection", Origin: "https://business.example", RedirectURI: "https://business.example/callback",
		})
		if backend != nil || !errors.Is(err, sdkerrors.ErrInvalidMiniBackendConfig) {
			t.Fatal("uninitialised protocol client accepted", err)
		}
	}
}
