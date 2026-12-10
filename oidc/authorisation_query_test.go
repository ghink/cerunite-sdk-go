package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestAuthorisationEndpointQuery 保留固定的路由参数，并拒绝冲突的协议字段
func TestAuthorisationEndpointQuery(t *testing.T) {
	for _, tc := range []struct {
		query string
		valid bool
	}{
		{"?tenant=west%20region&tenant=east", true},
		{"?st%61te=fixed", false},
		{"?tenant=%GG", false},
		{"?tenant=one#", false},
	} {
		f := newIssuerFixture(t)
		f.authorisationQuery = tc.query
		address, err := f.client.BeginLogin(context.Background(), LoginOptions{RedirectURI: f.redirect, BrowserBinding: strings.Repeat("b", 48)})
		if !tc.valid {
			if !errors.Is(err, sdkerrors.ErrInvalidIssuerEndpoint) {
				t.Fatal("invalid fixed query lost its discovery error", err)
			}
			continue
		}

		u, parseErr := url.Parse(address)
		if err != nil || parseErr != nil || !strings.HasPrefix(u.RawQuery, fmt.Sprintf("%s&", tc.query[1:])) || u.Query().Get("state") == "" {
			t.Fatal("authorisation request lost its routing or protocol parameters", err, parseErr)
		}
	}
}
