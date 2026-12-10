package oidc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestNativeErrorRejectsUntrustedDetails 保留协议分类，但不接受任意恢复密钥
func TestNativeErrorRejectsUntrustedDetails(t *testing.T) {
	cases := []struct{ name, body, key string }{
		{"valid", `{"code":400,"error_key":"native_login_expired","msg":"PRIVATE"}`, "native_login_expired"},
		{"incorrect_proof", `{"code":400,"error_key":"authentication_verification"}`, "authentication_verification"},
		{"unknown", `{"code":400,"error_key":"PRIVATE","msg":"PRIVATE"}`, ""},
		{"wrong_status", `{"code":400,"error_key":"platform_unavailable"}`, ""},
		{"wrong_code", `{"code":503,"error_key":"native_login_expired"}`, ""},
		{"missing_code", `{"error_key":"native_login_expired"}`, ""},
		{"wrong_type", `{"code":"400","error_key":"native_login_expired"}`, ""},
		{"oauth", `{"error":"invalid_grant","error_description":"PRIVATE"}`, ""},
		{"malformed", `PRIVATE`, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := nativeResponseFailure(&http.Response{StatusCode: 400}, []byte(tc.body))
			requireCategory(t, err, sdkerrors.ErrNativeRejected, "native_response", sdkerrors.ErrOAuthRejected)
			var rejection *NativeError

			if !errors.As(err, &rejection) || rejection.Status != 400 || rejection.Code != 400 || rejection.ErrorKey != tc.key {
				t.Fatal("native response lost its safe category", err)
			}

			encoded, _ := json.Marshal(rejection)

			for _, value := range []string{fmt.Sprintf("%v %+v %#v", err, rejection, *rejection), string(encoded)} {
				if strings.Contains(value, "PRIVATE") {
					t.Fatal("native diagnostics exposed issuer content")
				}
			}
		})
	}
}

// invokeNativeOperation 执行拥有现有原生凭证的每个公共操作
func invokeNativeOperation(flow *MiniLogin, operation string) error {
	switch operation {
	case "poll":
		_, err := flow.Poll(context.Background())
		return err
	case "interaction":
		_, err := flow.Interaction(context.Background(), MiniInteractionInput{Action: "inspect"})
		return err
	default:
		return flow.Cancel(context.Background())
	}
}

// TestNativeFailureControlsProofLifetime 在保留临时且无关的失败情况的同时，终止被拒绝的权限
func TestNativeFailureControlsProofLifetime(t *testing.T) {
	fixture := newMiniFixture(t)
	original := fixture.native

	for _, operation := range []string{"poll", "interaction", "cancel"} {
		for _, tc := range []struct {
			name, key string
			status    int
			closed    bool
		}{
			{"expired", "native_login_expired", 400, true},
			{"transient", "service_unavailable", 503, false},
			{"invalid_contact", "contact_identifier_invalid", 400, false},
			{"incorrect_proof", "authentication_verification", 400, false},
			{"mismatched_expiry", "native_login_expired", 503, false},
		} {
			t.Run(strings.Join([]string{operation, tc.name}, "/"), func(t *testing.T) {
				fixture.native = original
				flow := fixture.begin()

				fixture.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tc.status)
					_ = json.NewEncoder(w).Encode(map[string]any{"code": tc.status, "error_key": tc.key, "msg": "PRIVATE"})
				})
				// 只有确认过期的凭证才能丢弃事务记录
				err := invokeNativeOperation(flow, operation)

				if !errors.Is(err, sdkerrors.ErrNativeRejected) || flow.Closed() != tc.closed {
					t.Fatal("native rejection discarded the wrong proof", err)
				}

				if tc.closed && (flow.verifier != "" || flow.handle != "" || flow.nonce != "") {
					t.Fatal("ended flow retained private proof")
				}

				if !tc.closed {
					fixture.native = original

					if err := flow.Cancel(context.Background()); err != nil {
						t.Fatal("retained flow could not cancel", err)
					}
				}
			})
		}
	}
}

// TestNativeLocalExpiryDiscardsProof 在本地清除过期的权限，无需再次发送签发方请求
func TestNativeLocalExpiryDiscardsProof(t *testing.T) {
	fixture := newMiniFixture(t)

	for _, operation := range []string{"poll", "interaction", "cancel"} {
		t.Run(operation, func(t *testing.T) {
			flow := fixture.begin()
			flow.info.ExpiresAt = time.Now().Add(-time.Second)
			before := fixture.resultCalls.Load() + fixture.cancelCalls.Load()

			if err := invokeNativeOperation(flow, operation); !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) || !flow.Closed() {
				t.Fatal("expired operation retained native authority", err)
			}

			if fixture.resultCalls.Load()+fixture.cancelCalls.Load() != before || flow.verifier != "" {
				t.Fatal("expired operation sent or retained proof")
			}
		})
	}
}
