package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// envelopeClient 返回一个客户端，其服务器会对每个请求都使用给定的信封进行响应
func envelopeClient(t *testing.T, status int, body string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	return client
}

// TestRejectionCarriesFailureCode 验证稳定故障代码是否保留且匹配，无需响应文本
func TestRejectionCarriesFailureCode(t *testing.T) {
	client := envelopeClient(t, 409, `{"code":409,"error_code":"username_taken","msg":"Username is already in use","data":null}`)
	err := client.Request(context.Background(), "PATCH", "/account/profile", struct{}{}, nil)
	var failure *Error

	if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) || failure.ErrorCode != CodeUsernameTaken {
		t.Fatal("rejection lost its failure code", err)
	}

	if !errors.Is(err, CodeError(CodeUsernameTaken)) || errors.Is(err, CodeError(CodeSettingsChanged)) {
		t.Fatal("failure code comparison is wrong")
	}

	if strings.Contains(err.Error(), "username") || strings.Contains(err.Error(), "Username") {
		t.Fatal("failure code or message entered the error text")
	}

	if detail, known := failure.ErrorCode.Detail(); !known || detail.Kind != "conflict" || detail.Status != 409 {
		t.Fatal("published failure detail is wrong")
	}
}

// TestUnknownAndMalformedFailureCodes 验证更新的代码是否被保留，并丢弃损坏的代码
func TestUnknownAndMalformedFailureCodes(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		want      ErrorCode
	}{
		{"code this SDK does not know", `"future_failure_2"`, "future_failure_2"},
		{"framework status", `"http_404"`, "http_404"},
		{"upper case", `"Username_Taken"`, ""},
		{"too long", fmt.Sprintf("\"%s\"", strings.Repeat("a", 65)), ""},
		{"not text", `409`, ""},
		{"absent", `null`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := envelopeClient(t, 400, fmt.Sprintf("{\"code\":400,\"error_code\":%s,\"msg\":\"rejected\",\"data\":null}", tc.raw))
			err := client.Request(context.Background(), "GET", "/account/sessions", nil, nil)
			var failure *Error

			if !errors.As(err, &failure) || failure.ErrorCode != tc.want {
				t.Fatalf("failure code %q, want %q", failure.ErrorCode, tc.want)
			}

			if _, known := failure.ErrorCode.Detail(); known {
				t.Fatal("unpublished failure code reported as known")
			}

			if errors.Is(err, CodeError("")) {
				t.Fatal("empty failure code matched a rejection")
			}
		})
	}
}

// TestPublishedFailureCodesAreConsistent 验证每个生成的常量都有一个状态合理的具体细节
func TestPublishedFailureCodesAreConsistent(t *testing.T) {
	if len(errorCodeDetails) < 200 {
		t.Fatalf("only %d failure codes are published", len(errorCodeDetails))
	}

	for code, detail := range errorCodeDetails {
		if code == "" || detail.Kind == "" || detail.Status < 400 || detail.Status > 599 {
			t.Fatalf("failure code %q has detail %+v", code, detail)
		}
	}

	if detail, known := CodeInternalError.Detail(); !known || detail.Status != 500 {
		t.Fatal("internal failure code is missing")
	}
}
