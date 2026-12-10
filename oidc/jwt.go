package oidc

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

type keyEntry struct{ public *rsa.PublicKey }

// Claims 包含已验证的标准和额外的 ID 令牌声明
type Claims struct {
	// Issuer 标识可信的令牌签发方
	Issuer string `json:"iss"`
	// Subject 标识已认证的账号
	Subject string `json:"sub"`
	// Audience 包含令牌接收方
	Audience json.RawMessage `json:"aud"`
	// AuthorizedParty 标识授权的应用程序
	AuthorizedParty string `json:"azp"`
	// ExpiresAt 包含以 Unix 秒为单位的令牌有效期
	ExpiresAt int64 `json:"exp"`
	// IssuedAt 包含令牌发布时间，以 Unix 秒为单位
	IssuedAt int64 `json:"iat"`
	// NotBefore 包含最早有效的 Unix 时间戳
	NotBefore int64 `json:"nbf"`
	// Nonce 将令牌与初始登录关联起来
	Nonce string `json:"nonce"`
	// AccessTokenHash 绑定关联的访问凭据
	AccessTokenHash string `json:"at_hash"`
	// AuthTime 包含账号身份验证时间，以 Unix 秒为单位
	AuthTime int64 `json:"auth_time"`
	// SessionID 标识依赖方会话
	SessionID string `json:"sid"`
	// Values 在签名和声明验证后解码的声明集包含内容
	Values map[string]any `json:"-"`
}

// keySet 携带经过验证的签名密钥快照及其缓存有效期
type keySet struct {
	keys    map[string]keyEntry
	expires time.Time
}

// tokenAudiences 读取受众声明的单值形式和列表形式
func tokenAudiences(raw json.RawMessage) ([]string, error) {
	var audience []string
	if err := json.Unmarshal(raw, &audience); err != nil {
		var single string
		if json.Unmarshal(raw, &single) != nil {
			return nil, err
		}
		return []string{single}, nil
	}
	return audience, nil
}

// trustedIDAudience 验证客户端、授权方以及每个额外的 ID 令牌接收方
func trustedIDAudience(raw json.RawMessage, clientID, party string, trusted []string) (bool, error) {
	audience, err := tokenAudiences(raw)
	if err != nil || !slices.Contains(audience, clientID) {
		return false, err
	}
	if (party != "" || len(audience) > 1) && party != clientID {
		return false, nil
	}
	for _, value := range audience {
		if value != clientID && !slices.Contains(trusted, value) {
			return false, nil
		}
	}
	return true, nil
}

// cachedVerificationKey 返回有效的缓存密钥，或表示最近检索失败
func (c *signingKeyCache) cachedVerificationKey(kid string) (*rsa.PublicKey, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 已缓存的密钥只能在有效期内使用，还要区分缓存刷新失败和找不到密钥
	if key, ok := c.keys[kid]; ok && time.Now().Before(c.keysExpire) {
		return key.public, true, nil
	}
	if time.Since(c.keysFetchedAt) < 10*time.Second {
		if c.keysFetchError != nil {
			return nil, true, c.keysFetchError
		}
		if _, known := c.keys[kid]; !known {
			return nil, true, sdkerrors.ErrSigningKeysThrottled
		}
	}
	return nil, false, nil
}

// verificationKey 加载经过验证的 RSA 验证密钥，无需锁定网络请求
func (c *Client) verificationKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, err := c.Discover(ctx)
	if err != nil {
		return nil, err
	}

	cache := c.signingKeys(doc.JWKSURI)
	if key, ready, err := cache.cachedVerificationKey(kid); ready {
		return key, err
	}

	// 合并同一组密钥的并发读取，使多个等待方共享一次加载结果
	snapshot, err := cache.loads.Do(ctx, func(ctx context.Context) (keySet, error) {
		if _, ready, err := cache.cachedVerificationKey(kid); ready {
			cache.mu.Lock()
			defer cache.mu.Unlock()
			return keySet{keys: cache.keys, expires: cache.keysExpire}, err
		}

		return cache.loadSigningKeys(ctx, c)
	}, issuerLoadCancelled)
	if err != nil {
		return nil, err
	}

	if key, ok := snapshot.keys[kid]; ok {
		return key.public, nil
	}
	return nil, sdkerrors.ErrInvalidToken
}

// VerifyIDToken 验证 ID 令牌的签名、受众和声明
func (c *Client) VerifyIDToken(ctx context.Context, raw, expectedNonce, accessToken string) (*Claims, error) {
	if expectedNonce == "" {
		return nil, sdkerrors.ErrInvalidToken.WithContext("id_token.expected_nonce")
	}
	return c.verifyIDToken(ctx, raw, expectedNonce, accessToken)
}

// VerifyIDTokenWithoutNonce 验证那些未使用 nonce 的流程所颁发的令牌
func (c *Client) VerifyIDTokenWithoutNonce(ctx context.Context, raw, accessToken string) (*Claims, error) {
	return c.verifyIDToken(ctx, raw, "", accessToken)
}

// verifyIDToken 验证令牌签名以及发行流程所要求的声明
func (c *Client) verifyIDToken(ctx context.Context, raw, expectedNonce, accessToken string) (*Claims, error) {
	payload, e := c.verifyJWT(ctx, raw, "id")
	if e != nil {
		return nil, e
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("id_token.claims").WithCause(err)
	}

	// 在接受身份凭证之前，需匹配受众和授权方
	matched, err := trustedIDAudience(claims.Audience, c.config.ClientID, claims.AuthorizedParty, c.config.TrustedAudiences)
	if err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("id_token.audience").WithCause(err)
	}

	now := time.Now().Unix()
	if claims.Issuer != c.config.Issuer || claims.Subject == "" || !matched ||
		claims.ExpiresAt <= now-60 ||
		claims.IssuedAt <= 0 || claims.IssuedAt > now+60 || claims.ExpiresAt <= claims.IssuedAt || claims.NotBefore > now+60 {
		return nil, sdkerrors.ErrInvalidToken
	}

	// 以恒定时间比较方式核对两份证明
	if expectedNonce != "" && subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(expectedNonce)) != 1 {
		return nil, sdkerrors.ErrInvalidToken
	}
	if claims.AccessTokenHash != "" {
		if accessToken == "" {
			return nil, sdkerrors.ErrInvalidToken
		}
		accessHash := sha256.Sum256([]byte(accessToken))
		if subtle.ConstantTimeCompare([]byte(claims.AccessTokenHash), []byte(base64.RawURLEncoding.EncodeToString(accessHash[:16]))) != 1 {
			return nil, sdkerrors.ErrInvalidToken
		}
	}

	decoder := json.NewDecoder(strings.NewReader(string(payload)))
	decoder.UseNumber()
	if err := decoder.Decode(&claims.Values); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("id_token.claims").WithCause(err)
	}
	return &claims, nil
}

// verifyJWT 按请求的令牌用途验证已签名的 JWT
func (c *Client) verifyJWT(ctx context.Context, raw, purpose string) ([]byte, error) {
	if len(raw) == 0 || len(raw) > 65536 {
		return nil, sdkerrors.ErrInvalidToken
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, sdkerrors.ErrInvalidToken
	}
	headerBytes, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("jwt.header").WithCause(e)
	}

	// 在解析支持的 JOSE 标头之前，先对其进行验证
	var header struct {
		Algorithm string   `json:"alg"`
		ID        string   `json:"kid"`
		Type      string   `json:"typ"`
		Critical  []string `json:"crit"`
		Base64    *bool    `json:"b64"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("jwt.header").WithCause(err)
	}
	if header.Algorithm != "RS256" ||
		header.ID == "" || len(header.ID) > 256 || len(header.Critical) != 0 || header.Base64 != nil && !*header.Base64 ||
		(purpose == "id" && header.Type != "" && header.Type != "JWT") || purpose == "logout" && header.Type != "logout+jwt" {
		return nil, sdkerrors.ErrInvalidToken
	}

	key, e := c.verificationKey(ctx, header.ID)
	if e != nil {
		return nil, e
	}
	signature, e := base64.RawURLEncoding.DecodeString(parts[2])
	if e != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("jwt.signature").WithCause(e)
	}
	hash := sha256.Sum256([]byte(strings.Join([]string{parts[0], parts[1]}, ".")))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, hash[:], signature); err != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("jwt.signature").WithCause(err)
	}

	payload, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil {
		return nil, sdkerrors.ErrInvalidToken.WithContext("jwt.payload").WithCause(e)
	}
	return payload, nil
}
