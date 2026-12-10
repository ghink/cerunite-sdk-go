package minibackend

import (
	"net"
	"net/http"
	"net/netip"
	"time"
)

// directClientAddress 选择连接对端，但不信任转发地址标头
func directClientAddress(r *http.Request) string {
	address, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return address
}

// clientAddress 在获取锁之前，验证并规范应用提供的配额地址
func (b *Backend) clientAddress(r *http.Request) (string, bool) {
	raw := b.config.ClientAddress(r)
	if len(raw) == 0 || len(raw) > 256 {
		return "", false
	}
	address, err := netip.ParseAddr(raw)
	if err != nil || address.Zone() != "" {
		return "", false
	}
	return address.Unmap().String(), true
}

// pruneAnonymous 在调用者持有后端锁期间，恢复过期的空闲会话
func (b *Backend) pruneAnonymous(now time.Time) {
	for key, session := range b.sessions {
		if !session.mu.tryLock() {
			continue
		}
		if !now.Before(session.expires) && session.flow == nil && session.login == nil && session.verification == nil {
			session.closing = true
			delete(b.sessions, key)
		}
		session.mu.unlock()
	}
}

// clearInactiveFlow 在调用者的会话锁下，丢弃已结束或过期的本地凭证
func (b *Backend) clearInactiveFlow(session *miniBusinessSession) {
	if session.flow == nil || session.login != nil {
		return
	}
	if session.flow.Closed() || !b.now().Before(session.flow.Info().ExpiresAt) {
		session.flow.Forget()
		session.flow = nil
	}
}
