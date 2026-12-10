package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestUserinfoInvalidTokenCategory 保留真实的拒绝原因类别，但不保留签发方的诊断信息
func TestUserinfoInvalidTokenCategory(t *testing.T) {
	fixture := newIssuerFixture(t)
	fixture.client.http.Transport = failingRefreshTransport(http.DefaultTransport, refreshRecoveryCase{
		path: "/userinfo", status: 401, body: `{"error":"invalid_token","error_description":"PRIVATE credential detail"}`,
	})
	_, err := fixture.client.UserInfo(context.Background(), "PRIVATE-access", "user-uid")
	var failure *OAuthError
	if !errors.Is(err, sdkerrors.ErrOAuthRejected) || !errors.As(err, &failure) || failure.Status != 401 || failure.Code != "invalid_token" {
		t.Fatal("bearer rejection lost its public protocol category")
	}
	if IsRefreshRetryable(err) || strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "PRIVATE") {
		t.Fatal("bearer rejection was retryable or disclosed private information")
	}
}
