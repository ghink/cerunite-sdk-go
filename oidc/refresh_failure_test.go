package oidc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

type refreshFailureTransport struct {
	path   string
	status int
}

// RoundTrip 中断所选的签发方依赖关系，并转发其他请求
func (f refreshFailureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path != f.path {
		return http.DefaultTransport.RoundTrip(r)
	}

	if f.status == 0 {
		return nil, context.DeadlineExceeded
	}

	return &http.Response{
		StatusCode: f.status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":"temporarily_unavailable"}`)),
		Request:    r,
	}, nil
}

// TestRefreshDependencyFailures 在无需凭据诊断的情况下，保留传输层和协议设置
func TestRefreshDependencyFailures(t *testing.T) {
	for _, path := range []string{"/.well-known/openid-configuration", "/keys"} {
		for _, status := range []int{0, http.StatusServiceUnavailable} {
			t.Run(fmt.Sprintf("%s/%d", path, status), func(t *testing.T) {
				fixture := newIssuerFixture(t)
				fixture.client.http.Transport = refreshFailureTransport{path: path, status: status}
				_, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "user-uid")

				if err == nil || errors.Is(err, sdkerrors.ErrInvalidToken) {
					t.Fatal("dependency failure became invalid token", err)
				}

				if status == 0 {
					var transport *url.Error

					if !errors.Is(err, sdkerrors.ErrIssuerRequestFailed) || !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &transport) {
						t.Fatal("transport failure chain lost", err)
					}
				} else {
					var metadata *sdkerrors.IssuerMetadataError

					if !errors.Is(err, sdkerrors.ErrIssuerMetadataRejected) || !errors.As(err, &metadata) || metadata.Status != status {
						t.Fatal("metadata failure chain lost", err)
					}
				}

				if path == "/keys" {
					var detail *sdkerrors.ContextError

					if !errors.As(err, &detail) || detail.Operation != "refresh_preparation" {
						t.Fatal("refresh preparation context missing", err)
					}
				}

				if fixture.tokenCalls.Load() != 0 || !IsRefreshRetryable(err) {
					t.Fatal("dependency failure consumed the refresh credential")
				}
				// 验证保存的凭证在诊断过程中不会暴露
				for _, secret := range []string{"private-refresh-credential", "access-secret", "special:secret+&"} {
					if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), secret) {
						t.Fatal("credential escaped into failure diagnostics")
					}
				}
			})
		}
	}

	fixture := newIssuerFixture(t)

	if _, err := fixture.client.Refresh(context.Background(), "private-refresh-credential", "different-subject"); !errors.Is(err, sdkerrors.ErrInvalidToken) {
		t.Fatal("subject substitution lost its stable category", err)
	}
}
