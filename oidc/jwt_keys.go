package oidc

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// issuerSigningKey 包含用于签名验证的公共 JWK 参数
type issuerSigningKey struct {
	// Type 标识 JWK 密钥类型
	Type string `json:"kty"`
	// ID 选择由令牌标头引用的密钥
	ID string `json:"kid"`
	// Algorithm 在提供时限制签名算法
	Algorithm string `json:"alg"`
	// Use 在提供时限制预期的密钥使用
	Use string `json:"use"`
	// Modulus 包含编码的 RSA 模数
	Modulus string `json:"n"`
	// Exponent 包含编码的 RSA 公钥指数
	Exponent string `json:"e"`
	// Operations 在提供时列出允许的关键操作
	Operations []string `json:"key_ops"`
}

// fetchKeys 检索并验证签发方的 RSA 签名密钥
func (c *Client) fetchKeys(ctx context.Context, endpoint string) (keySet, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if e != nil {
		return keySet{}, sdkerrors.ErrIssuerRequestFailed.WithContext("signing_keys.request").WithCause(e)
	}
	var set struct {
		Keys []issuerSigningKey `json:"keys"`
	}
	started := time.Now()
	headers, e := c.requestMetadata(req, &set, "signing_keys.response")
	if e != nil {
		return keySet{}, e
	}

	// 先验证返回的公钥集合，再按响应头计算这份缓存的有效期
	keys, e := validateIssuerSigningKeys(set.Keys)
	if e != nil {
		return keySet{}, e
	}
	return keySet{keys: keys, expires: metadataExpiry(headers, started)}, nil
}

// validateIssuerSigningKeys 选择支持的 RSA 签名密钥并验证其参数
func validateIssuerSigningKeys(items []issuerSigningKey) (map[string]keyEntry, error) {
	if len(items) == 0 || len(items) > 32 {
		return nil, sdkerrors.ErrInvalidJWKS
	}

	keys := make(map[string]keyEntry)
	for _, item := range items {
		if item.Type != "RSA" || item.Use != "" && item.Use != "sig" || item.Algorithm != "" && item.Algorithm != "RS256" {
			continue
		}
		if len(item.Operations) > 0 && (len(item.Operations) != 1 || item.Operations[0] != "verify") {
			continue
		}
		if item.ID == "" || len(item.ID) > 256 {
			return nil, sdkerrors.ErrInvalidJWKID
		}

		// 拒绝重复密钥标识，使令牌头指定的密钥可以唯一确定
		if _, duplicate := keys[item.ID]; duplicate {
			return nil, sdkerrors.ErrDuplicateJWKID
		}

		n, ne := base64.RawURLEncoding.DecodeString(item.Modulus)
		eb, ee := base64.RawURLEncoding.DecodeString(item.Exponent)
		if ne != nil || ee != nil || len(n) < 256 || len(n) > 1024 || n[0] == 0 || len(eb) == 0 || len(eb) > 4 {
			return nil, sdkerrors.ErrInvalidRSAKey.WithContext("jwks.rsa_key").WithCause(errors.Join(ne, ee))
		}
		exponent := new(big.Int).SetBytes(eb).Int64()
		modulus := new(big.Int).SetBytes(n)
		if modulus.BitLen() < 2048 || modulus.Bit(0) != 1 || exponent < 3 || exponent > 2147483647 || exponent%2 == 0 {
			return nil, sdkerrors.ErrInvalidRSAKey
		}
		keys[item.ID] = keyEntry{public: &rsa.PublicKey{N: modulus, E: int(exponent)}}
	}

	if len(keys) == 0 {
		return nil, sdkerrors.ErrNoSigningKeys
	}
	return keys, nil
}

// metadataExpiry 计算代理的年龄、明显的来源年龄以及接收元数据所花费的时间
func metadataExpiry(headers http.Header, started time.Time) time.Time {
	date, err := http.ParseTime(headers.Get("Date"))
	if err != nil {
		date = started
	}
	lifetime := metadataLifetime(headers, date)
	if lifetime == 0 {
		return time.Time{}
	}

	// 验证较明显的源年龄和代际年龄中的较大者
	origin := started
	if ages := headers.Values("Age"); len(ages) != 0 {
		value := strings.TrimSpace(ages[0])
		age, valid := metadataMaxAge(value)
		if len(ages) != 1 || !valid || strings.HasPrefix(value, "\"") {
			return time.Time{}
		}
		origin = started.Add(-age)
	}
	if date.Before(origin) {
		origin = date
	}
	return origin.Add(lifetime)
}

// metadataLifetime 读取签发方元数据的有限缓存生命周期
func metadataLifetime(headers http.Header, date time.Time) time.Duration {
	lifetime := time.Duration(0)
	seen := false

	for _, line := range headers.Values("Cache-Control") {
		for line != "" {
			var directive string
			directive, line = nextCacheDirective(line)
			key, value, _ := strings.Cut(directive, "=")

			switch strings.ToLower(strings.TrimSpace(key)) {
			case "no-store", "no-cache":
				return 0
			case "max-age":
				if seen {
					return 0
				}
				seen = true
				age, valid := metadataMaxAge(value)
				if !valid {
					return 0
				}
				lifetime = age
			}
		}
	}

	// 在响应没有相对生命周期时，使用明确的截止日期
	if seen {
		return lifetime
	}
	if values := headers.Values("Expires"); len(values) != 0 {
		expires, err := http.ParseTime(values[0])
		if err != nil || len(values) != 1 {
			return 0
		}
		return min(time.Hour, max(0, expires.Sub(date)))
	}
	return 15 * time.Minute
}

// nextCacheDirective 在第一个未加引号的逗号处拆分字段线
func nextCacheDirective(line string) (string, string) {
	quoted := false

	// 按分隔符扫描缓存指令，带引号的值作为一个整体处理
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\\':
			if quoted {
				i++
			}
		case '"':
			quoted = !quoted
		case ',':
			if !quoted {
				return line[:i], line[i+1:]
			}
		}
	}
	return line, ""
}

// metadataMaxAge 读取一个十进制生命周期，直到签发方元数据缓存的上限
func metadataMaxAge(value string) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}
	seconds := 0
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return 0, false
		}
		seconds = min(3600, 10*seconds+int(digit-'0'))
	}
	return time.Duration(seconds) * time.Second, value != ""
}
