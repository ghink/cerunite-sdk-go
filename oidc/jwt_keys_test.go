package oidc

import (
	"encoding/base64"
	"errors"
	"math/big"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestIssuerRSAKeyBounds 检查支持的模数范围及其相邻大小
func TestIssuerRSAKeyBounds(t *testing.T) {
	for _, bits := range []int{2047, 2048, 2049, 8192, 8193} {
		n := new(big.Int).SetBit(big.NewInt(1), bits-1, 1)
		key := issuerSigningKey{Type: "RSA", ID: "overlap", Modulus: base64.RawURLEncoding.EncodeToString(n.Bytes()), Exponent: "AQAB"}
		_, err := validateIssuerSigningKeys([]issuerSigningKey{key})
		if bits >= 2048 && bits <= 8192 && err != nil || (bits < 2048 || bits > 8192) && !errors.Is(err, sdkerrors.ErrInvalidRSAKey) {
			t.Fatal("unexpected issuer key decision", bits, err)
		}
	}
}
