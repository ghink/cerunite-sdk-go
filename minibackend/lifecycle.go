package minibackend

import (
	"context"
	"errors"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Cleanup 在关闭时，移除过期的或即将关闭的会话，并释放所有会话资源
func (b *Backend) Cleanup(ctx context.Context) error {
	b.mu.Lock()
	closed := b.closed
	copy := make(map[string]*miniBusinessSession, len(b.sessions))
	for k, s := range b.sessions {
		copy[k] = s
	}
	b.mu.Unlock()

	// 分别独立尝试每个过期的或即将结束的会话
	var failures []error
	for key, s := range copy {
		if err := b.cleanupSession(ctx, key, s, closed); err != nil {
			failures = append(failures, err)
			if cancelled := ctx.Err(); cancelled != nil {
				if !errors.Is(err, cancelled) {
					failures = append(failures, cancelled)
				}
				break
			}
		}
	}
	return sdkerrors.WithCause(sdkerrors.ErrMiniBackendCleanupRequiresRetry, errors.Join(failures...))
}

// cleanupSession 在删除之前，取消并撤销一个已过期或即将关闭的会话
func (b *Backend) cleanupSession(ctx context.Context, key string, s *miniBusinessSession, closed bool) error {
	if closed {
		if !s.mu.acquire(ctx) {
			return ctx.Err()
		}
	} else if !s.mu.tryLock() {
		return nil
	}
	defer s.mu.unlock()
	if !closed && !s.closing && b.now().Before(s.expires) {
		return nil
	}

	s.closing = true

	// 清理未完成的登录流程并撤销已有凭据，再从业务会话表中移除
	if s.flow != nil {
		if err := s.flow.Cancel(ctx); err != nil && !errors.Is(err, sdkerrors.ErrInvalidMiniLogin) && !s.flow.Closed() {
			return err
		}
		s.flow.Forget()
		s.flow = nil
	}
	if s.login != nil || s.verification != nil {
		if err := b.revokeSession(ctx, s); err != nil {
			return err
		}
	}
	b.remove(key, s)
	return nil
}

// miniBusinessCredential 选择用于会话撤销的刷新令牌或访问令牌
func miniBusinessCredential(s *miniBusinessSession) string {
	if s.login.Tokens.RefreshToken != "" {
		return s.login.Tokens.RefreshToken
	}
	return s.login.Tokens.AccessToken
}

// Close 拒绝新的请求并撤销剩余的会话
func (b *Backend) Close(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()

	err := b.Cleanup(ctx)
	if err != nil && ctx.Err() != nil {
		return sdkerrors.WithCause(sdkerrors.ErrMiniBackendCloseRequiresRetry, err)
	}
	return err
}
