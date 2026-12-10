package personal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestPersonalAcceptsProxyResponseHeaders 当代理添加 Cookie 或更改位置时，保持执行操作的成功
func TestPersonalAcceptsProxyResponseHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "AWSALB=proxy-fixture; Path=/")
		w.Header().Set("Location", "/personal/v1/me")

		if r.Header.Get("Cookie") != "" {
			t.Error("proxy cookie was returned to the server")
		}

		if r.Method == http.MethodDelete {
			w.Write([]byte(`{"ok":true}`))
			return
		}

		w.Write([]byte(`{"uid":"abc123456789","created_at":"2026-01-01T00:00:00Z"}`))
	}))
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: fmt.Sprintf("pat_%s", strings.Repeat("a", 43)), AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	if profile, err := client.Me(context.Background()); err != nil || profile.UID != "abc123456789" {
		t.Fatal("answered profile request was reported as failed", err)
	}

	if err = client.RevokeSession(context.Background(), "device"); err != nil {
		t.Fatal("executed revocation was reported as failed", err)
	}

	if _, err = client.Me(context.Background()); err != nil {
		t.Fatal("proxy cookie changed a later request", err)
	}
}

// TestPersonalDecodeFailureContext 保持解码原因，不暴露响应文本
func TestPersonalDecodeFailureContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"uid":12,"private":"DO_NOT_ECHO"}`))
	}))
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: fmt.Sprintf("pat_%s", strings.Repeat("a", 43)), AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Me(context.Background())
	var details *sdkerrors.ContextError
	var cause *json.UnmarshalTypeError

	if !errors.Is(err, sdkerrors.ErrInvalidPersonalAPIJSON) || !errors.As(err, &details) || details.Operation != "response_data" || !errors.As(err, &cause) {
		t.Fatal("personal decoding failure lost its stage or cause", err)
	}

	if strings.Contains(err.Error(), "DO_NOT_ECHO") {
		t.Fatal("personal decoding failure exposed response text")
	}
}
