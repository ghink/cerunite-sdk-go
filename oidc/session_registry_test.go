package oidc

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestFullRegistryUpdatesExistingSessions 验证更新会话时是否使用了现有的槽位
func TestFullRegistryUpdatesExistingSessions(t *testing.T) {
	client, err := New(Config{Issuer: "https://issuer.example.test", ClientID: "client"})
	if err != nil {
		t.Fatal(err)
	}
	store := client.NewMemorySessionRegistry()
	now := time.Now()
	for index := range 10000 {
		store.sessions[strconv.Itoa(index)] = registeredSession{expires: now.Add(time.Minute)}
	}

	claims := &Claims{Issuer: client.config.Issuer, Subject: "account", SessionID: "session", Audience: []byte(`"client"`),
		IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix()}
	expires := now.Add(2 * time.Hour)
	if err := store.Register(context.Background(), "0", claims, expires); err != nil || !store.sessions["0"].expires.Equal(expires) {
		t.Fatal("existing session was not updated", err)
	}
	if err := store.Register(context.Background(), "new", claims, expires); !errors.Is(err, sdkerrors.ErrSessionRegistryFull) {
		t.Fatal("full registry accepted a new session", err)
	}
}

// TestMemorySessionRegistryCancellation 在每次存储操作被取消时，都能保留会话状态
func TestMemorySessionRegistryCancellation(t *testing.T) {
	fixture := newIssuerFixture(t)
	raw := fixture.baseClaims()
	raw["sid"] = "session"
	claims, err := fixture.client.VerifyIDTokenWithoutNonce(context.Background(), fixture.sign(raw), "access-secret")

	if err != nil {
		t.Fatal(err)
	}

	var store SessionRegistry = fixture.client.NewMemorySessionRegistry()

	if err = store.Register(context.Background(), "cookie", claims, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	event := &LogoutEvent{Issuer: fixture.server.URL, ClientID: "server-client", Subject: "user-uid", SessionID: "session", ID: "event",
		IssuedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute)}
	cases := []struct {
		name      string
		operation func() error
	}{
		{"register", func() error { return store.Register(ctx, "cancelled-cookie", claims, time.Now().Add(time.Hour)) }},
		{"active", func() error {
			active, err := store.Active(ctx, "cookie")

			if active {
				t.Error("cancelled lookup authenticated a session")
			}

			return err
		}},
		{"remove", func() error { return store.Remove(ctx, "cookie") }},
		{"logout", func() error { return store.ApplyLogout(ctx, event) }},
		{"frontchannel", func() error { return store.ApplyFrontchannelLogout(ctx, "cookie", fixture.server.URL, "session") }},
	}

	// 每场被取消的通话都会保留其原因，并且不会改变实时会话的状态
	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			err := scenario.operation()
			var detail *sdkerrors.ContextError

			if !errors.Is(err, context.Canceled) || !errors.As(err, &detail) || detail.Operation != fmt.Sprintf("session_registry.%s", scenario.name) {
				t.Fatal("cancelled store operation lost its cause or context", err)
			}

			if !registryActive(t, store, "cookie") || registryActive(t, store, "cancelled-cookie") {
				t.Fatal("cancelled operation changed session state")
			}
		})
	}

	if err = store.Remove(context.Background(), "cookie"); err != nil || registryActive(t, store, "cookie") {
		t.Fatal("live removal failed", err)
	}
}

// TestMemorySessionRegistryInputCategories 将无效的存储输入与签名令牌验证分离
func TestMemorySessionRegistryInputCategories(t *testing.T) {
	fixture := newIssuerFixture(t)
	store := fixture.client.NewMemorySessionRegistry()
	raw := fixture.baseClaims()
	raw["sid"] = "session"
	claims, err := fixture.client.VerifyIDTokenWithoutNonce(context.Background(), fixture.sign(raw), "access-secret")

	if err != nil {
		t.Fatal(err)
	}

	claims.Audience = []byte(`"another-application"`)
	err = store.Register(context.Background(), "cookie", claims, time.Now().Add(time.Hour))

	if !errors.Is(err, sdkerrors.ErrInvalidSessionRegistration) || errors.Is(err, sdkerrors.ErrInvalidToken) {
		t.Fatal("invalid registration was conflated with a signed-token failure", err)
	}

	err = store.ApplyLogout(context.Background(), nil)

	if !errors.Is(err, sdkerrors.ErrInvalidLogoutEvent) || errors.Is(err, sdkerrors.ErrInvalidToken) {
		t.Fatal("invalid store event was conflated with a signed-token failure", err)
	}
}
