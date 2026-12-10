package oidc

import (
	"context"
	"time"
)

// SessionRegistry 持续维护应用会话，并原子性地执行签发方注销操作
type SessionRegistry interface {
	// Register 记录已验证的声明，除非已经有一个匹配的注销操作终止了身份验证
	Register(ctx context.Context, id string, claims *Claims, expires time.Time) error
	// Active 将失败的存储查找与活跃的会话分开报告
	Active(ctx context.Context, id string) (bool, error)
	// Remove 在不破坏签发方注销记录的情况下删除一个应用会话
	Remove(ctx context.Context, id string) error
	// ApplyLogout 原子性地记录经过验证的签发方事件，并结束每个匹配的会话
	ApplyLogout(ctx context.Context, event *LogoutEvent) error
	// ApplyFrontchannelLogout 终止与选定应用 Cookie 匹配的签发方会话
	ApplyFrontchannelLogout(ctx context.Context, cookieID, issuer, sid string) error
}
