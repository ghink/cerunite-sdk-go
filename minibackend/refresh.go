package minibackend

import (
	"context"
	"errors"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
)

// refreshSession 在调用者的会话锁下恢复验证或更换凭据
func (b *Backend) refreshSession(ctx context.Context, s *miniBusinessSession) error {
	var result *oidc.RefreshResult
	var err error
	if s.verification != nil {
		result, err = s.verification.Retry(ctx)
	} else {
		result, err = b.config.Client.Refresh(ctx, s.login.Tokens.RefreshToken, s.login.Claims.Subject)
	}
	if err != nil {
		var pending *oidc.RefreshVerificationError

		// 若令牌已发放但仍待验证，保存验证状态以便重试
		if errors.As(err, &pending) {
			s.verification = pending
			s.closing = false
		} else {
			s.closing = !oidc.IsRefreshRetryable(err)
		}
		return err
	}

	s.login.Tokens = result.Tokens
	if result.Claims != nil {
		s.login.Claims = result.Claims
	}
	s.accessDeadline = result.ExpiresAt
	s.verification = nil
	s.closing = false
	return nil
}

// revokeSession 在丢弃会话状态之前，撤销最新颁发的凭据
func (b *Backend) revokeSession(ctx context.Context, s *miniBusinessSession) error {
	var err error
	if s.verification != nil {
		err = s.verification.Revoke(ctx)
	} else {
		err = b.config.Client.Revoke(ctx, miniBusinessCredential(s))
	}
	if err != nil {
		return err
	}
	s.verification = nil
	s.login = nil
	return nil
}
