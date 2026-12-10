package minibackend

import (
	"context"
	"mime"
	"net/http"
	"time"
)

// ServeHTTP 将经过验证的商务 API 请求路由到其会话操作
func (b *Backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	b.mu.Lock()
	closed := b.closed
	b.mu.Unlock()
	if closed {
		miniBackendError(w, 503, "backend_closed")
		return
	}
	if !b.validNativeRequest(w, r) {
		return
	}

	// 区分建立业务会话的入口与需要既有会话凭据的请求
	if r.URL.Path == "/session" {
		b.bootstrap(w, r)
		return
	}
	b.serveSession(w, r)
}

// validNativeRequest 验证可信的业务来源、原生传输层和操作路径
func (b *Backend) validNativeRequest(w http.ResponseWriter, r *http.Request) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if r.Host != b.host || r.Method != "POST" || r.URL.RawQuery != "" ||
		r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" ||
		r.Header.Get("X-Cerunite-Mini") != "1" || err != nil || media != "application/json" {
		miniBackendError(w, 403, "native_request_required")
		return false
	}

	// 确认请求来自允许的原生调用方式后，再按路径分派业务动作
	switch r.URL.Path {
	case "/session", "/login", "/status", "/cancel", "/me", "/logout", "/interaction":
	default:
		miniBackendError(w, 404, "not_found")
		return false
	}
	return true
}

// serveSession 锁定当前业务会话以执行单一操作
func (b *Backend) serveSession(w http.ResponseWriter, r *http.Request) {
	key, s := b.lookup(r)
	if s == nil {
		miniBackendError(w, 401, "business_session_required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if !s.mu.acquire(ctx) {
		if r.Context().Err() == nil {
			w.Header().Set("Retry-After", "1")
			miniBackendError(w, 409, "session_busy")
		}
		return
	}
	defer s.mu.unlock()

	// 在等待之前的操作后，重新检查会话所有权并关闭进程
	b.mu.Lock()
	current := b.sessions[key] == s
	closed := b.closed
	b.mu.Unlock()
	if closed {
		miniBackendError(w, 503, "backend_closed")
		return
	}
	if !current {
		miniBackendError(w, 401, "business_session_required")
		return
	}
	if s.closing || !b.now().Before(s.expires) {
		if r.URL.Path != "/logout" {
			miniBackendError(w, 401, "business_session_expired")
			return
		}
	}

	b.clearInactiveFlow(s)

	switch r.URL.Path {
	case "/login":
		b.beginSessionLogin(w, r, s)
		return
	case "/interaction":
		b.associateSession(w, r, s)
		return
	}
	b.routeSession(w, r, key, s)
}
