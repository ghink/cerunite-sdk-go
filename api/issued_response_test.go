package api

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestIssuedPersonalTokenResponse 需要已颁发的密钥及其凭据身份
func TestIssuedPersonalTokenResponse(t *testing.T) {
	for _, raw := range []string{"null", "{}", `{"credential":{"id":"entry"}}`, `{"token":"issued","credential":{}}`} {
		client := envelopeClient(t, 201, fmt.Sprintf("{\"code\":200,\"data\":%s}", raw))
		result, err := client.PostAccountPersonalTokens(context.Background(), PostAccountPersonalTokensInput{})
		var failure *Error
		if !errors.Is(err, sdkerrors.ErrAPIResponse) || !errors.As(err, &failure) || failure.Status != 201 || result.Token != "" {
			t.Fatal("incomplete credential reported as issued", err)
		}
	}
	client := envelopeClient(t, 201, `{"code":200,"data":{"token":"issued","credential":{"id":"entry"}}}`)
	result, err := client.PostAccountPersonalTokens(context.Background(), PostAccountPersonalTokensInput{})
	if err != nil || result.Token != "issued" || result.Credential.ID != "entry" {
		t.Fatal("complete credential was rejected", err)
	}
}

// TestCredentialDeliveryFields 区分公共客户端，并检查每个恢复代码
func TestCredentialDeliveryFields(t *testing.T) {
	for _, tc := range []struct {
		operation Operation
		raw       string
		valid     bool
	}{
		{OpPostAdminClients, `{"kind":"public"}`, false},
		{OpPostAdminClients, `{"client_id":"app","kind":"public"}`, true},
		{OpPostAdminClients, `{"client_id":"app","kind":"confidential"}`, false},
		{OpPostAdminClients, `{"client_id":"app","kind":"confidential","client_secret":"issued"}`, true},
		{OpPostAccountRecoveryCodes, `{"recovery_codes":[]}`, false},
		{OpPostAccountRecoveryCodes, `{"recovery_codes":["first"," "]}`, false},
		{OpPostAccountRecoveryCodes, `{"recovery_codes":["first","second"]}`, true},
	} {
		if validIssuedResponse(tc.operation, []byte(tc.raw)) != tc.valid {
			t.Fatal("incorrect credential delivery classification", tc.operation)
		}
	}
}
