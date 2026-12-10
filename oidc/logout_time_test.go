package oidc

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestSubjectLogoutPreservesLaterAuthentication 验证主体注销的时间范围以及幂等的重放行为
func TestSubjectLogoutPreservesLaterAuthentication(t *testing.T) {
	f := newIssuerFixture(t)
	ctx := context.Background()
	endedAt := time.Now().Truncate(time.Second).Add(-20 * time.Second)
	event := &LogoutEvent{Issuer: f.server.URL, ClientID: "server-client", Subject: "user-uid", ID: "subject-logout", IssuedAt: endedAt,
		ExpiresAt: endedAt.Add(2 * time.Minute)}
	registry := f.client.NewMemorySessionRegistry()
	// 在延迟注销发生之前，注册新旧身份验证信息
	register := func(id, sid string, issued, authenticated time.Time) error {
		raw := f.baseClaims()
		raw["sid"], raw["iat"] = sid, issued.Unix()
		if !authenticated.IsZero() {
			raw["auth_time"] = authenticated.Unix()
		}
		claims, err := f.client.VerifyIDTokenWithoutNonce(ctx, f.sign(raw), "access-secret")
		if err != nil {
			t.Fatal(err)
		}
		return registry.Register(context.Background(), id, claims, time.Now().Add(time.Hour))
	}

	if err := register("old", "old-sid", endedAt.Add(-time.Second), time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := register("new-before-delivery", "new-sid", endedAt.Add(time.Second), time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := registry.ApplyLogout(ctx, event); err != nil {
		t.Fatal(err)
	}
	if registryActive(t, registry, "old") || !registryActive(t, registry, "new-before-delivery") {
		t.Fatal("subject logout did not preserve the authentication time boundary")
	}

	// 仅接受在注销后建立的身份验证
	if err := register("new-after-delivery", "later-sid", endedAt.Add(2*time.Second), endedAt.Add(time.Second)); err != nil {
		t.Fatal("later authentication rejected", err)
	}
	if err := register("delayed-old", "delayed-sid", endedAt, time.Time{}); !errors.Is(err, sdkerrors.ErrSessionWasLoggedOut) {
		t.Fatal("old callback accepted", err)
	}
	if err := register("refreshed-old", "refreshed-sid", endedAt.Add(2*time.Second), endedAt.Add(-time.Second)); !errors.Is(err,
		sdkerrors.ErrSessionWasLoggedOut) {
		t.Fatal("refresh resurrected an old authentication", err)
	}

	if err := registry.ApplyLogout(ctx, event); err != nil {
		t.Fatal(err)
	}
	if !registryActive(t, registry, "new-after-delivery") || !registryActive(t, registry, "new-before-delivery") {
		t.Fatal("replayed logout ended a later authentication")
	}

	// 在重试旧请求之前，先应用新的注销操作
	later := *event
	later.ID, later.IssuedAt = "later-logout", endedAt.Add(5*time.Second)
	if err := registry.ApplyLogout(ctx, &later); err != nil {
		t.Fatal(err)
	}
	if registryActive(t, registry, "new-after-delivery") || registryActive(t, registry, "new-before-delivery") {
		t.Fatal("later logout failed to terminate matching authentications")
	}

	if err := registry.ApplyLogout(ctx, event); err != nil {
		t.Fatal(err)
	}
	if err := register("out-of-order", "out-of-order-sid", endedAt.Add(3*time.Second), time.Time{}); !errors.Is(err, sdkerrors.ErrSessionWasLoggedOut) {
		t.Fatal("out-of-order event weakened the logout time", err)
	}
}

// TestSessionLogoutRejectsLaterTokensForEndedSID 验证会话，注销无法通过重新发放令牌来绕过
func TestSessionLogoutRejectsLaterTokensForEndedSID(t *testing.T) {
	f := newIssuerFixture(t)
	endedAt := time.Now().Truncate(time.Second).Add(-20 * time.Second)
	event := &LogoutEvent{Issuer: f.server.URL, ClientID: "server-client", Subject: "user-uid", SessionID: "ended-sid", ID: "sid-logout",
		IssuedAt: endedAt, ExpiresAt: endedAt.Add(2 * time.Minute)}
	registry := f.client.NewMemorySessionRegistry()
	if err := registry.ApplyLogout(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	raw := f.baseClaims()
	raw["sid"], raw["iat"] = "ended-sid", endedAt.Add(time.Second).Unix()
	claims, err := f.client.VerifyIDTokenWithoutNonce(context.Background(), f.sign(raw), "access-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err = registry.Register(context.Background(), "ended-cookie", claims, time.Now().Add(time.Hour)); !errors.Is(err, sdkerrors.ErrSessionWasLoggedOut) {
		t.Fatal("ended session identifier accepted", err)
	}
}
