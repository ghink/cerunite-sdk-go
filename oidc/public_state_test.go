package oidc

import (
	"context"
	"testing"
	"time"
)

// TestClientPublicAuthentication 仅暴露构造好的客户端的身份验证模式
func TestClientPublicAuthentication(t *testing.T) {
	var absent *Client
	if absent.IsPublic() || new(Client).IsPublic() {
		t.Fatal("uninitialised client reported public authentication")
	}
	confidential := newIssuerFixture(t)
	if confidential.client.IsPublic() {
		t.Fatal("confidential client reported public authentication")
	}
	public := newMiniFixture(t)
	if !public.client.IsPublic() {
		t.Fatal("public client authentication was not exposed")
	}
}

// TestMiniLoginClosedState 即使流程到期或取消失败，也会独立报告被丢弃的凭证
func TestMiniLoginClosedState(t *testing.T) {
	var absent *MiniLogin
	if !absent.Closed() || !new(MiniLogin).Closed() {
		t.Fatal("absent proof reported an open flow")
	}
	fixture := newMiniFixture(t)
	flow := fixture.begin()
	if flow.Closed() {
		t.Fatal("fresh login reported discarded proof")
	}
	fixture.cancelFail = true
	if flow.Cancel(context.Background()) == nil || flow.Closed() {
		t.Fatal("failed cancellation discarded the proof")
	}
	fixture.cancelFail = false
	if err := flow.Cancel(context.Background()); err != nil || !flow.Closed() {
		t.Fatal("confirmed cancellation retained proof", err)
	}

	// 流程过期后应单独检查本地凭据是否已被丢弃
	flow = fixture.begin()
	flow.info.ExpiresAt = time.Now().Add(-time.Second)
	if flow.Closed() {
		t.Fatal("expired login claimed discarded proof")
	}
	flow.Forget()
	if !flow.Closed() {
		t.Fatal("forgotten login reported retained proof")
	}
}
