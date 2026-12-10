package oidc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// ImpersonationOptions 包含预期的操作者、主体和冒充事务凭证
type ImpersonationOptions struct {
	// Subject 设置预期的目标账号标识符
	Subject string
	// Actor 设置预期的管理员标识符
	Actor string
	// Scopes 选择允许的身份信息
	Scopes []string
	// BrowserBinding 绑定发起应用的会话
	BrowserBinding string
}

// ImpersonationRequest 包含用于创建票证的公共凭证元数据
type ImpersonationRequest struct {
	// State 标识待处理的本地事务
	State string
	// ClientID 标识依赖的应用程序
	ClientID string
	// Subject 标识预期的目标账号
	Subject string
	// Actor 标识预期的管理员
	Actor string
	// Scopes 列出请求的身份权限
	Scopes []string
	// CodeChallenge 将私有的凭证与颁发的票证绑定
	CodeChallenge string
	// ExpiresAt 限制待处理事务的生命周期
	ExpiresAt time.Time
}

// ImpersonationInfo 包含身份 impersonation 事务的公开凭证元数据
type ImpersonationInfo struct {
	// Subject 标识被冒充的账号
	Subject string
	// Actor 标识执行操作的管理员
	Actor string
	// Scopes 列出已授予的身份权限
	Scopes []string
	// ExpiresAt 限制本地访问生命周期
	ExpiresAt time.Time
}

// ImpersonationSession 持有有界模拟访问凭据
type ImpersonationSession struct {
	mu      sync.Mutex
	client  *Client
	info    ImpersonationInfo
	access  string
	ending  atomic.Bool
	closed  bool
	revoked bool
}

// impersonationUID 验证公共账号标识符
func impersonationUID(s string) bool {
	if len(s) < 1 || len(s) > 256 {
		return false
	}

	for _, ch := range s {
		if ch <= 32 || ch >= 127 {
			return false
		}
	}

	return true
}

// impersonationScopes 验证允许的身份扮演作用域
func impersonationScopes(scopes []string) bool {
	return validIdentityScopes(scopes, false)
}

// opaque32 验证一个规范的不透明事务凭证
func opaque32(s string) bool {
	b, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(b) == 32 && base64.RawURLEncoding.EncodeToString(b) == s
}

// BeginImpersonation 创建与应用绑定的身份 impersonation 事务
func (c *Client) BeginImpersonation(ctx context.Context, options ImpersonationOptions) (*ImpersonationRequest, error) {
	if !impersonationUID(options.Subject) ||
		!impersonationUID(options.Actor) ||
		options.Subject == options.Actor ||
		len(options.BrowserBinding) < 32 ||
		len(options.BrowserBinding) > 1024 {
		return nil, sdkerrors.ErrInvalidImpersonationInput.WithContext("impersonation.input")
	}

	scopes := append([]string(nil), options.Scopes...)

	if len(scopes) == 0 {
		scopes = []string{"openid"}
	}

	if !impersonationScopes(scopes) {
		return nil, sdkerrors.ErrInvalidImpersonationInput.WithContext("impersonation.input")
	}

	state, err := randomValue()

	if err != nil {
		return nil, err
	}

	verifier, err := randomValue()

	if err != nil {
		return nil, err
	}

	// 在返回票据元数据之前，先存储私有凭证
	expires := time.Now().Add(10 * time.Minute)
	tx := Transaction{
		Purpose:     "impersonation",
		Issuer:      c.config.Issuer,
		ClientID:    c.config.ClientID,
		Subject:     options.Subject,
		Actor:       options.Actor,
		Scopes:      scopes,
		Verifier:    verifier,
		BindingHash: sha256.Sum256([]byte(options.BrowserBinding)),
		ExpiresAt:   expires,
	}

	if err = c.putTransaction(ctx, c.transactionKey("impersonation", state), tx, "impersonation_begin.store"); err != nil {
		return nil, err
	}

	hash := sha256.Sum256([]byte(verifier))
	return &ImpersonationRequest{
		State:         state,
		ClientID:      c.config.ClientID,
		Subject:       options.Subject,
		Actor:         options.Actor,
		Scopes:        append([]string(nil), scopes...),
		CodeChallenge: base64.RawURLEncoding.EncodeToString(hash[:]),
		ExpiresAt:     expires,
	}, nil
}

// ForgetImpersonation 消耗一个待处理的本地模拟事务
func (c *Client) ForgetImpersonation(ctx context.Context, state string) error {
	if !opaque32(state) {
		return sdkerrors.ErrInvalidImpersonationInput.WithContext("impersonation.input")
	}

	_, err := c.consumeTransaction(ctx, c.transactionKey("impersonation", state), "impersonation.consume")

	if errors.Is(err, sdkerrors.ErrInvalidCallback) {
		return nil
	}

	return err
}

// CompleteImpersonation 消费已绑定的工单凭证，并验证被代为操作的用户身份
// 验证和清理均失败时，ImpersonationCleanupError 保留访问凭据以供撤销
func (c *Client) CompleteImpersonation(ctx context.Context, state, subjectToken, browserBinding string) (*ImpersonationSession, error) {
	tx, err := c.consumeImpersonation(ctx, state, subjectToken, browserBinding)
	if err != nil {
		return nil, err
	}

	session, err := c.exchangeImpersonation(ctx, tx, subjectToken)
	if err != nil {
		return nil, err
	}

	// 完成兑换后立即核对操作者和目标身份，二者通过才返回临时会话
	if _, err = session.UserInfo(ctx); err != nil {
		if cleanup := session.Close(ctx); cleanup != nil {
			return nil, &ImpersonationCleanupError{
				cause:   sdkerrors.WithContext(errors.Join(err, cleanup), "impersonation_complete.profile"),
				session: session,
			}
		}
		return nil, err
	}

	return session, nil
}

// consumeImpersonation 消耗并验证绑定的一次性事务
func (c *Client) consumeImpersonation(ctx context.Context, state, subjectToken, browserBinding string) (Transaction, error) {
	if !opaque32(state) || !opaque32(subjectToken) || len(browserBinding) < 32 || len(browserBinding) > 1024 {
		return Transaction{}, sdkerrors.ErrInvalidImpersonationInput.WithContext("impersonation_complete.input")
	}

	// 先取出并消费模拟访问事务，再核对来源浏览器、目标身份和时限
	tx, err := c.consumeTransaction(ctx, c.transactionKey("impersonation", state), "impersonation.consume")

	if err != nil {
		if errors.Is(err, sdkerrors.ErrInvalidCallback) {
			return Transaction{}, sdkerrors.ErrInvalidImpersonation.WithContext("impersonation_complete.state").WithCause(err)
		}
		return Transaction{}, err
	}

	now := time.Now()
	binding := sha256.Sum256([]byte(browserBinding))

	if tx.Purpose != "impersonation" ||
		tx.Issuer != c.config.Issuer ||
		tx.ClientID != c.config.ClientID ||
		!now.Before(tx.ExpiresAt) ||
		tx.ExpiresAt.After(now.Add(10*time.Minute)) ||
		subtle.ConstantTimeCompare(binding[:], tx.BindingHash[:]) != 1 ||
		!opaque32(tx.Verifier) ||
		!impersonationUID(tx.Subject) ||
		!impersonationUID(tx.Actor) ||
		tx.Subject == tx.Actor ||
		!impersonationScopes(tx.Scopes) {
		return Transaction{}, sdkerrors.ErrInvalidImpersonation
	}

	return tx, nil
}

// impersonationTokenResponse 包含有界票据交换响应
type impersonationTokenResponse struct {
	// Access 包含冒充访问凭据
	Access string `json:"access_token"`
	// Type 标识凭据方案
	Type string `json:"token_type"`
	// IssuedType 标识交换的令牌类别
	IssuedType string `json:"issued_token_type"`
	// Expires 限制访问生命周期（以秒为单位）
	Expires int64 `json:"expires_in"`
	// Scope 列出已授予的身份权限
	Scope string `json:"scope"`
	// IDToken 检测到禁止的身份令牌
	IDToken json.RawMessage `json:"id_token"`
	// RefreshToken 检测到禁止的刷新凭据
	RefreshToken json.RawMessage `json:"refresh_token"`
}

// validate 验证访问凭据和授予的扮演作用域
func (response impersonationTokenResponse) validate(tx Transaction) error {
	returnedScopes := strings.Split(response.Scope, " ")

	if len(response.Access) == 0 ||
		len(response.Access) > 65536 ||
		strings.IndexFunc(response.Access, func(ch rune) bool {
			return ch <= 32 ||
				ch == 127
		}) >= 0 ||
		!strings.EqualFold(response.Type, "Bearer") ||
		response.IssuedType != "urn:ietf:params:oauth:token-type:access_token" ||
		response.Expires < 1 ||
		response.Expires > 300 ||
		len(response.IDToken) > 0 ||
		len(response.RefreshToken) > 0 ||
		!impersonationScopes(returnedScopes) ||
		len(returnedScopes) != len(tx.Scopes) {
		return sdkerrors.ErrInvalidImpersonationResponse.WithContext("impersonation_exchange.response")
	}

	// 核对返回的每项作用域均在该次模拟访问所申请的范围内
	for _, scope := range returnedScopes {
		if !slices.Contains(tx.Scopes, scope) {
			return sdkerrors.ErrInvalidImpersonationResponse.WithContext("impersonation_exchange.response")
		}
	}

	return nil
}

// exchangeImpersonation 用消耗的票券换取有界访问元数据
func (c *Client) exchangeImpersonation(ctx context.Context, tx Transaction, subjectToken string) (*ImpersonationSession, error) {
	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, err := c.Discover(ctx)

	if err != nil {
		return nil, err
	}

	form := url.Values{
		"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token_type":   {"urn:cerunite:token-type:impersonation_token"},
		"requested_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
		"subject_token":        {subjectToken},
		"code_verifier":        {tx.Verifier},
	}

	var response impersonationTokenResponse
	started := time.Now()
	if err := c.postIssuerForm(ctx, doc.TokenEndpoint, form, &response, OAuthSourceTokenEndpoint); err != nil {
		return nil, err
	}

	// 在构建本地会话之前，验证已颁发的访问权限
	if err = response.validate(tx); err != nil {
		return nil, err
	}

	session := &ImpersonationSession{
		client: c,
		access: response.Access,
		info: ImpersonationInfo{
			Subject:   tx.Subject,
			Actor:     tx.Actor,
			Scopes:    append([]string(nil), tx.Scopes...),
			ExpiresAt: started.Add(time.Duration(response.Expires) * time.Second),
		},
	}

	return session, nil
}

// Info 返回代为操作的归属信息副本和本地截止时间
// 可能需要等待正在执行的 UserInfo 或 Close 请求结束
func (s *ImpersonationSession) Info() ImpersonationInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	info := s.info
	info.Scopes = append([]string(nil), info.Scopes...)
	return info
}

// UserInfo 加载经过验证的模拟账号信息
func (s *ImpersonationSession) UserInfo(ctx context.Context) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || s.ending.Load() || s.client == nil || !time.Now().Before(s.info.ExpiresAt) {
		return nil, sdkerrors.ErrInvalidImpersonation
	}

	info, err := s.client.UserInfo(ctx, s.access, s.info.Subject)

	if err == nil {
		actor, ok := info["act"].(map[string]any)

		if !ok || len(actor) != 1 || actor["sub"] != s.info.Actor {
			err = sdkerrors.ErrInvalidImpersonationResponse.WithContext("impersonation_userinfo.actor")
		}

		// 远端读取期间会话可能已经结束，交付资料前再次检查有效期和关闭状态
		if s.ending.Load() || !time.Now().Before(s.info.ExpiresAt) {
			err = sdkerrors.ErrInvalidImpersonation
		}
	}

	if err != nil {
		s.ending.Store(true)
		return nil, err
	}

	return info, nil
}

// Close 阻止进一步的使用，并撤销该精确冒充访问令牌
func (s *ImpersonationSession) Close(ctx context.Context) error {
	s.ending.Store(true)
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		if !s.revoked {
			return sdkerrors.ErrInvalidImpersonation
		}

		return nil
	}

	if s.client == nil || s.access == "" {
		return sdkerrors.ErrInvalidImpersonation
	}

	// 撤销请求成功后再结束本地会话，保留失败时所需的清理状态
	if err := s.client.Revoke(ctx, s.access); err != nil {
		return err
	}

	s.closed = true
	s.revoked = true
	s.access = ""
	return nil
}

// Forget 清除本地模拟凭据
func (s *ImpersonationSession) Forget() {
	s.ending.Store(true)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.access = ""
}
