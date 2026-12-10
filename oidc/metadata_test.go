package oidc

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestDiscoveryFollowsIssuerCachePolicy 读取新启用的功能并保留可缓存的元数据
func TestDiscoveryFollowsIssuerCachePolicy(t *testing.T) {
	const issuer = "https://issuer.example"
	doc := Discovery{Issuer: issuer, AuthorizationEndpoint: fmt.Sprintf("%s/authorize", issuer), TokenEndpoint: fmt.Sprintf("%s/token", issuer),
		JWKSURI: fmt.Sprintf("%s/keys", issuer), UserInfoEndpoint: fmt.Sprintf("%s/userinfo", issuer)}
	policy, reads := "no-store", 0
	transport := deviceRoundTrip(func(r *http.Request) (*http.Response, error) {
		reads++
		res := refreshVerificationResponse(r, http.StatusOK, doc)
		res.Header.Set("Cache-Control", policy)
		return res, nil
	})
	client, err := New(Config{Issuer: issuer, ClientID: "application", HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	first, err := client.Discover(ctx)
	if err != nil || first.DeviceAuthorizationEndpoint != "" {
		t.Fatal("unexpected initial device capability", err)
	}

	policy, doc.DeviceAuthorizationEndpoint = "max-age=30", fmt.Sprintf("%s/device_authorization", issuer)
	for range 2 {
		current, err := client.Discover(ctx)
		if err != nil || current.DeviceAuthorizationEndpoint != doc.DeviceAuthorizationEndpoint {
			t.Fatal("discovery retained the disabled capability", err)
		}
	}
	if reads != 2 {
		t.Fatal("unexpected discovery request count", reads)
	}
}

// TestMetadataExpiryDiscountsResponseAge 验证代理的年龄、源日期以及模糊的年龄值
func TestMetadataExpiryDiscountsResponseAge(t *testing.T) {
	started := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	headers := http.Header{"Cache-Control": {"max-age=60"}, "Age": {"55"}}
	if got := metadataExpiry(headers, started); !got.Equal(started.Add(5 * time.Second)) {
		t.Fatal("proxy age extended the expiry", got)
	}
	headers.Set("Date", started.Add(-58*time.Second).Format(http.TimeFormat))
	if got := metadataExpiry(headers, started); !got.Equal(started.Add(2 * time.Second)) {
		t.Fatal("origin date extended the expiry", got)
	}
	headers.Add("Age", "0")
	if !metadataExpiry(headers, started).IsZero() {
		t.Fatal("ambiguous age retained metadata")
	}
}

// TestMetadataExplicitExpiry 检查绝对缓存截止时间的优先级和界限
func TestMetadataExplicitExpiry(t *testing.T) {
	started := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		expires, control string
		want             time.Duration
	}{
		{started.Format(http.TimeFormat), "", 0},
		{started.Format(http.TimeFormat), "max-age=invalid", 0},
		{started.Format(http.TimeFormat), "max-age=60", time.Minute},
		{started.Add(2 * time.Hour).Format(http.TimeFormat), "public", time.Hour},
		{"invalid", "", 0}, {"", "", 15 * time.Minute},
	} {
		headers := http.Header{"Date": {started.Format(http.TimeFormat)}}
		if test.expires != "" {
			headers.Set("Expires", test.expires)
		}
		if test.control != "" {
			headers.Set("Cache-Control", test.control)
		}

		got := metadataExpiry(headers, started)
		if test.want == 0 && !got.IsZero() || test.want != 0 && !got.Equal(started.Add(test.want)) {
			t.Errorf("unexpected metadata expiry %v for %v", got, test)
		}
	}
}

// TestMetadataCallbackRequiresIssuer 验证元数据，回调需要签发方
func TestMetadataCallbackRequiresIssuer(t *testing.T) {
	ctx := context.Background()
	for _, issuer := range []string{"", "https://wrong.example", "https://issuer.example"} {
		client, err := New(Config{Issuer: "https://issuer.example", ClientID: "https://client.example/metadata"})
		if err != nil {
			t.Fatal(err)
		}
		state, binding := strings.Repeat("s", 43), strings.Repeat("b", 43)
		digest := sha256.Sum256([]byte(binding))
		client.store.Put(ctx, client.transactionKey("login", state), Transaction{Issuer: client.config.Issuer, ClientID: client.config.ClientID,
			RedirectURI: "https://app.example/cb", BindingHash: digest, ExpiresAt: time.Now().Add(time.Minute), Purpose: "login",
			Nonce: strings.Repeat("A", 43), Verifier: strings.Repeat("A", 43)})

		q := url.Values{"state": {state}, "code": {"code"}}
		if issuer != "" {
			q.Set("iss", issuer)
		}
		callback := &url.URL{Scheme: "https", Host: "app.example", Path: "/cb"}
		_, err = client.consumeBoundCallback(ctx, q, binding, "login", callback)
		if (err == nil) != (issuer == "https://issuer.example") {
			t.Fatal("dynamic callback issuer boundary", issuer, err)
		}
	}
}
