package management

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestManagementInputFailureContext 保持无法发送的请求体的阶段和原因
func TestManagementInputFailureContext(t *testing.T) {
	client, err := New(Config{APIOrigin: "https://issuer.example", ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2)})

	if err != nil {
		t.Fatal(err)
	}

	err = client.Do(context.Background(), "POST", "/users", map[string]any{"unsupported": make(chan int)}, nil)
	var details *sdkerrors.ContextError
	var cause *json.UnsupportedTypeError

	if !errors.Is(err, sdkerrors.ErrInvalidManagementInput) || !errors.As(err, &details) || details.Operation != "body" || !errors.As(err, &cause) {
		t.Fatal("management input that cannot be encoded lost its stage or cause", err)
	}

	err = client.Do(context.Background(), "POST", "/users", map[string]string{"display_name": strings.Repeat("a", 64*1024)}, nil)

	if !errors.Is(err, sdkerrors.ErrInvalidManagementInput) || !errors.As(err, &details) || details.Operation != "body_size" {
		t.Fatal("oversized management input lost its stage", err)
	}
}

// TestManagementDecodeFailureContext 在执行操作之后，保留解码原因
func TestManagementDecodeFailureContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"total":"not-a-number"}`))
	}))
	defer server.Close()
	client, err := New(Config{
		APIOrigin: server.URL, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2), AllowLocalHTTP: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	client.token, client.expires = managementFixtureValue("mgt_", 3), time.Now().Add(time.Hour)
	var output struct {
		Total int `json:"total"`
	}
	err = client.Do(context.Background(), "GET", "/users", nil, &output)
	var details *sdkerrors.ContextError
	var cause *json.UnmarshalTypeError

	if !errors.Is(err, sdkerrors.ErrInvalidManagementJSON) || !errors.As(err, &details) || details.Operation != "response_data" || !errors.As(err, &cause) {
		t.Fatal("management decoding failure lost its stage or cause", err)
	}

	if strings.Contains(err.Error(), "not-a-number") {
		t.Fatal("management decoding failure exposed response text")
	}
}
