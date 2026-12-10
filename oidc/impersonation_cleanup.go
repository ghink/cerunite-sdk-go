package oidc

import (
	"context"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// ImpersonationCleanupError 在初始验证和撤销都失败时，保留已颁发的访问权限
type ImpersonationCleanupError struct {
	cause   error
	session *ImpersonationSession
}

// Error 返回分类的失败信息，但不包含保留的访问凭据
func (e *ImpersonationCleanupError) Error() string {
	if e == nil || e.cause == nil {
		return sdkerrors.ErrInvalidImpersonation.Error()
	}
	return e.cause.Error()
}

// Unwrap 同时暴露验证和撤销失败
func (e *ImpersonationCleanupError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// String 返回无凭据的失败消息
func (e *ImpersonationCleanupError) String() string { return e.Error() }

// GoString 返回无凭据的失败表示形式
func (e *ImpersonationCleanupError) GoString() string { return e.Error() }

// Revoke 重试撤销由交换所颁发的确切访问凭据
func (e *ImpersonationCleanupError) Revoke(ctx context.Context) error {
	if e == nil || e.session == nil {
		return sdkerrors.ErrTokenRecoveryClosed.WithContext("impersonation_cleanup")
	}
	return e.session.Close(ctx)
}

// Forget 在本地清除保留的访问凭据
func (e *ImpersonationCleanupError) Forget() {
	if e != nil && e.session != nil {
		e.session.Forget()
	}
}
