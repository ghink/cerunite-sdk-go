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

// TestRefreshResultRedactsTokens 验证通用诊断格式中的嵌套令牌脱敏处理
func TestRefreshResultRedactsTokens(t *testing.T) {
	result := RefreshResult{Tokens: TokenSet{AccessToken: "sample-access", RefreshToken: "sample-refresh", IDToken: "sample-id"}}
	for _, format := range []string{"%v", "%+v", "%#v"} {
		if strings.Contains(fmt.Sprintf(format, result), "sample-") || strings.Contains(fmt.Sprintf(format, &result), "sample-") {
			t.Fatal("refresh result exposed a credential with format", format)
		}
	}
}

// TestTransportErrorChain 验证输入的原因是否正确，以及稳定的无凭据消息是否可靠
func TestTransportErrorChain(t *testing.T) {
	client, err := New(Config{Issuer: "https://issuer.example", ClientID: "client",
		HTTPClient: &http.Client{Transport: businessRoundTrip(func(*http.Request) (*http.Response, error) { return nil, context.Canceled })}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Discover(context.Background())
	if !errors.Is(err, context.Canceled) || !errors.Is(err, sdkerrors.ErrIssuerRequestFailed) {
		t.Fatal("lost transport error chain")
	}
	var detail *sdkerrors.ContextError
	if !errors.As(err, &detail) || detail.Operation != "issuer_request" || strings.Contains(fmt.Sprintf("%#v", err), "issuer.example") {
		t.Fatal("unsafe transport context")
	}
}
