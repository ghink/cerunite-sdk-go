package oidc

import (
	"context"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// registeredSession 存储会话身份和认证时间
type registeredSession struct {
	subject, sid  string
	authenticated time.Time
	expires       time.Time
}

// logoutTombstone 保留已结束的会话或主体身份验证时间边界
type logoutTombstone struct {
	subject, sid string
	endedAt      time.Time
	expires      time.Time
}

// logoutKey 选择与签发方绑定的会话或主体注销记录
type logoutKey struct{ subject, sid string }

// MemorySessionRegistry 在一个进程中维护有界应用会话和注销记录
type MemorySessionRegistry struct {
	mu               sync.Mutex
	issuer, client   string
	trustedAudiences []string
	sessions         map[string]registeredSession
	tombstones       map[logoutKey]logoutTombstone
}

// NewMemorySessionRegistry 为配置的签发方和应用创建一个有界注册表
func (c *Client) NewMemorySessionRegistry() *MemorySessionRegistry {
	return &MemorySessionRegistry{
		issuer:           c.config.Issuer,
		client:           c.config.ClientID,
		trustedAudiences: c.config.TrustedAudiences,
		sessions:         map[string]registeredSession{},
		tombstones:       map[logoutKey]logoutTombstone{},
	}
}

// clean 删除过期的应用会话和注销重放记录
func (s *MemorySessionRegistry) clean(now time.Time) {
	for id, v := range s.sessions {
		if !v.expires.After(now) {
			delete(s.sessions, id)
		}
	}

	for id, v := range s.tombstones {
		if !v.expires.After(now) {
			delete(s.tombstones, id)
		}
	}
}

// Register 注册一个应用会话及其签发方和依赖方会话标识符
func (s *MemorySessionRegistry) Register(ctx context.Context, id string, claims *Claims, expires time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return sdkerrors.WithContext(err, "session_registry.register")
	}
	now := time.Now()
	s.clean(now)

	// 将注册请求与已有退出记录对照，迟到的注册不能恢复已退出的会话
	authenticated, err := s.checkRegistration(id, claims, expires, now)

	if err != nil {
		return sdkerrors.WithContext(err, "session_registry.register")
	}

	for _, ended := range s.tombstones {
		if ended.matches(claims.Subject, claims.SessionID, authenticated) {
			return sdkerrors.ErrSessionWasLoggedOut.WithContext("session_registry.register")
		}
	}

	if _, exists := s.sessions[id]; !exists && len(s.sessions) >= 10000 {
		return sdkerrors.ErrSessionRegistryFull.WithContext("session_registry.register")
	}

	s.sessions[id] = registeredSession{claims.Subject, claims.SessionID, authenticated, expires}
	return nil
}

// Active 验证已注册的应用会话是否仍处于活跃状态
func (s *MemorySessionRegistry) Active(ctx context.Context, id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return false, sdkerrors.WithContext(err, "session_registry.active")
	}
	now := time.Now()
	v, ok := s.sessions[id]

	if ok && !v.expires.After(now) {
		delete(s.sessions, id)
		return false, nil
	}

	return ok, nil
}

// Remove 移除选定的应用会话
func (s *MemorySessionRegistry) Remove(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return sdkerrors.WithContext(err, "session_registry.remove")
	}
	delete(s.sessions, id)
	return nil
}

// ApplyLogout 验证签发方的绑定，并触发经过验证的回传通道注销事件
func (s *MemorySessionRegistry) ApplyLogout(ctx context.Context, event *LogoutEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return sdkerrors.WithContext(err, "session_registry.logout")
	}
	now := time.Now()
	s.clean(now)
	return s.applyLogoutLocked(event, now)
}

// applyLogoutLocked 在注册表锁定下，使匹配的应用会话失效
func (s *MemorySessionRegistry) applyLogoutLocked(event *LogoutEvent, now time.Time) error {
	if event == nil ||
		event.Issuer != s.issuer ||
		event.ClientID != s.client ||
		event.Subject == "" &&
			event.SessionID == "" ||
		event.ID == "" ||
		len(event.Subject) > 256 ||
		len(event.SessionID) > 256 ||
		event.IssuedAt.Before(now.Add(-5*time.Minute)) ||
		event.IssuedAt.After(now.Add(time.Minute)) ||
		!event.ExpiresAt.After(now.Add(-30*time.Second)) {
		return sdkerrors.ErrInvalidLogoutEvent.WithContext("session_registry.logout")
	}

	key := logoutKey{event.Subject, event.SessionID}

	if _, exists := s.tombstones[key]; !exists && len(s.tombstones) >= 10000 {
		return sdkerrors.ErrLogoutRegistryFull.WithContext("session_registry.logout")
	}
	// 在重复和顺序混乱的事件中保留最新的注销时间
	endedAt := event.IssuedAt

	if previous, exists := s.tombstones[key]; exists && previous.endedAt.After(endedAt) {
		endedAt = previous.endedAt
	}

	ended := logoutTombstone{event.Subject, event.SessionID, endedAt, endedAt.Add(2 * time.Hour)}
	s.tombstones[key] = ended

	for id, v := range s.sessions {
		if ended.matches(v.subject, v.sid, v.authenticated) {
			delete(s.sessions, id)
		}
	}

	return nil
}

// matches 选择由会话注销或主体身份验证时间边界结束的会话
func (t logoutTombstone) matches(subject, sid string, authenticated time.Time) bool {
	if t.subject != "" && t.subject != subject {
		return false
	}

	if t.sid != "" {
		return t.sid == sid
	}

	return !authenticated.After(t.endedAt)
}

// ApplyFrontchannelLogout 验证并应用前端注销通知
func (s *MemorySessionRegistry) ApplyFrontchannelLogout(ctx context.Context, cookieID, issuer, sid string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return sdkerrors.WithContext(err, "session_registry.frontchannel")
	}
	now := time.Now()
	s.clean(now)
	current, exists := s.sessions[cookieID]

	// 只有颁发方和会话标识都匹配时，才把前通道通知应用到本地会话
	if !exists || issuer != s.issuer || current.sid != sid {
		return nil
	}

	event := &LogoutEvent{
		Issuer:    issuer,
		ClientID:  s.client,
		Subject:   current.subject,
		SessionID: sid,
		ID:        "frontchannel",
		IssuedAt:  now,
		ExpiresAt: now.Add(2 * time.Minute),
	}
	return s.applyLogoutLocked(event, now)
}
