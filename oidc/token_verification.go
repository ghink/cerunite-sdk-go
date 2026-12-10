package oidc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TokenVerificationError 保留已颁发的凭据以进行验证重试或显式清理
type TokenVerificationError struct {
	cause    error
	recovery *tokenVerification
}

// RefreshVerificationError 为现有的刷新调用者指定验证恢复错误
type RefreshVerificationError = TokenVerificationError

// Error 返回稳定的 SDK 失败，且不保留凭据
func (e *TokenVerificationError) Error() string {
	if e == nil || e.cause == nil {
		return sdkerrors.ErrTokenRecoveryClosed.Error()
	}
	return e.cause.Error()
}

// Unwrap 保留原始的验证或清理失败链
func (e *TokenVerificationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// String 返回无凭据的失败消息
func (e *TokenVerificationError) String() string { return e.Error() }

// GoString 返回无凭据的失败表示形式
func (e *TokenVerificationError) GoString() string { return e.Error() }

// Retry 验证保留的响应，无需再次交换令牌
func (e *TokenVerificationError) Retry(ctx context.Context) (*TokenVerificationResult, error) {
	if e == nil || e.recovery == nil {
		return nil, sdkerrors.ErrTokenRecoveryClosed.WithContext("token_recovery")
	}
	return e.recovery.retry(ctx)
}

// Revoke 阻止发布并撤销最新的保留的刷新或访问凭据
func (e *TokenVerificationError) Revoke(ctx context.Context) error {
	if e == nil || e.recovery == nil {
		return sdkerrors.ErrTokenRecoveryClosed.WithContext("token_recovery")
	}
	return e.recovery.revoke(ctx)
}

// Forget 丢弃本地保留的凭据，并防止在传输过程中重试操作导致再次发布
func (e *TokenVerificationError) Forget() {
	if e == nil || e.recovery == nil {
		return
	}
	e.recovery.mu.Lock()
	defer e.recovery.mu.Unlock()
	e.recovery.ending = true
	e.recovery.tokens = nil
}

// TokenVerificationResult 包含已验证的凭据及其原始访问期限
type TokenVerificationResult struct {
	// Tokens 包含已验证的响应凭据
	Tokens TokenSet
	// Claims 在刷新时，如果包含经过验证的身份声明或为 null，则省略 ID 令牌
	Claims *Claims
	// ExpiresAt 从令牌请求开始就限制访问有效性
	ExpiresAt time.Time
}

// tokenVerification 在发布或明确清理之前，拥有已发行的响应
type tokenVerification struct {
	mu        sync.Mutex
	client    *Client
	tokens    *TokenSet
	subject   string
	nonce     string
	operation string
	expiresAt time.Time
	busy      bool
	ending    bool
	revoked   bool
}

// tokenDeadline 在保留原始请求开始时间的同时，进行限定的持续时间计算
func tokenDeadline(started time.Time, seconds int64) time.Time {
	if seconds <= 0 || seconds > int64((1<<63-1)/time.Second) {
		return time.Time{}
	}
	return started.Add(time.Duration(seconds) * time.Second)
}

// begin 保留一个恢复操作，并复制其不可变的响应
func (s *tokenVerification) begin(revoke bool) (TokenSet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if revoke {
		s.ending = true
		if s.revoked {
			return TokenSet{}, nil
		}
	}

	// 验证与撤销不能同时操作这组令牌，开始前先核对恢复状态
	if s.busy {
		return TokenSet{}, sdkerrors.ErrTokenRecoveryBusy.WithContext(fmt.Sprintf("%s_recovery", s.operation))
	}
	if s.tokens == nil || s.ending && !revoke {
		return TokenSet{}, sdkerrors.ErrTokenRecoveryClosed.WithContext(fmt.Sprintf("%s_recovery", s.operation))
	}
	s.busy = true
	return *s.tokens, nil
}

// verify 验证凭证是否与原始 nonce 或账号绑定一致
func (s *tokenVerification) verify(ctx context.Context, tokens TokenSet) (*Claims, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !tokens.validBearer() || s.expiresAt.IsZero() {
		return nil, sdkerrors.ErrInvalidTokenResponse
	}
	if s.operation == "login" || s.operation == "mini" {
		return s.client.VerifyIDToken(ctx, tokens.IDToken, s.nonce, tokens.AccessToken)
	}

	// 刷新场景可以沿用已验证的主体，首次登录仍需核对本次登录的 nonce
	if s.subject != "" && tokens.IDToken == "" {
		return nil, nil
	}
	claims, err := s.client.VerifyIDTokenWithoutNonce(ctx, tokens.IDToken, tokens.AccessToken)
	if err != nil {
		return nil, err
	}
	if s.subject != "" && claims.Subject != s.subject || s.operation == "device" && claims.Nonce != "" {
		return nil, sdkerrors.ErrInvalidToken
	}
	return claims, nil
}

// retry 在状态锁之外进行验证，并且仅在恢复状态仍然有效时发布信息
func (s *tokenVerification) retry(ctx context.Context) (*TokenVerificationResult, error) {
	tokens, err := s.begin(false)
	if err != nil {
		return nil, err
	}
	claims, err := s.verify(ctx, tokens)
	if err == nil {
		err = ctx.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	operation := fmt.Sprintf("%s_verification", s.operation)

	// 验证期间可能已发生关闭或撤销，在发布令牌前重新检查恢复状态
	if s.tokens == nil || s.ending {
		return nil, sdkerrors.ErrTokenRecoveryClosed.WithContext(operation).WithCause(err)
	}
	if err != nil {
		return nil, &TokenVerificationError{cause: sdkerrors.WithContext(err, operation), recovery: s}
	}
	s.tokens = nil
	return &TokenVerificationResult{Tokens: tokens, Claims: claims, ExpiresAt: s.expiresAt}, nil
}

// revoke 保留失败的清理操作，并使已确认的撤销操作具有幂等性
func (s *tokenVerification) revoke(ctx context.Context) error {
	tokens, err := s.begin(true)
	if err != nil {
		return err
	}
	if tokens.AccessToken == "" && tokens.RefreshToken == "" {
		return nil
	}
	credential := tokens.RefreshToken
	if credential == "" {
		credential = tokens.AccessToken
	}
	err = s.client.Revoke(ctx, credential)

	// 保留失败的清理操作，除非本地遗忘已经丢弃了响应
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	if err != nil {
		operation := fmt.Sprintf("%s_revoke", s.operation)
		if s.tokens == nil {
			return sdkerrors.ErrTokenRecoveryClosed.WithContext(operation).WithCause(err)
		}
		return &TokenVerificationError{cause: sdkerrors.WithContext(err, operation), recovery: s}
	}
	s.tokens = nil
	s.revoked = true
	return nil
}

// cleanupMalformedTokens 在收到格式错误的成功响应后，仅保留已解码的凭据用于撤销操作
func (c *Client) cleanupMalformedTokens(tokens TokenSet, cause error) *TokenVerificationError {
	credentials := &TokenSet{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken}
	recovery := &tokenVerification{client: c, tokens: credentials, operation: "token"}
	return &TokenVerificationError{cause: cause, recovery: recovery}
}

// verifyLoginTokens 验证已颁发的登录响应，并在失败时保留该响应
func (c *Client) verifyLoginTokens(ctx context.Context, tokens TokenSet, started time.Time, nonce, operation string) (*LoginResult, error) {
	recovery := &tokenVerification{
		client: c, tokens: &tokens, nonce: nonce, operation: operation, expiresAt: tokenDeadline(started, tokens.ExpiresIn),
	}
	result, err := recovery.retry(ctx)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Tokens: result.Tokens, Claims: result.Claims}, nil
}
