package minibackend

import (
	"crypto/sha256"
	"encoding/hex"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"net/http"
	"strings"
	"time"
)

// businessTokenHash 对业务会话凭据进行哈希处理以便查询
func businessTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// bootstrap 在配置的限制范围内创建一个匿名业务会话
func (b *Backend) bootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "" {
		miniBackendError(w, 400, "unexpected_authorization")
		return
	}
	if !miniBackendBody(w, r, new(struct{})) {
		miniBackendError(w, 400, "invalid_request")
		return
	}
	address, ok := b.clientAddress(r)
	if !ok {
		miniBackendError(w, 400, "invalid_client_address")
		return
	}
	token, err := oidc.NewBrowserBinding()
	if err != nil {
		miniBackendError(w, 500, "session_unavailable")
		return
	}

	// 按来源预留匿名会话额度，服务端保存摘要，原始会话令牌交给客户端
	status, code := b.reserveAnonymous(address, businessTokenHash(token), b.now())
	if code != "" {
		miniBackendError(w, status, code)
		return
	}
	miniBackendJSON(w, http.StatusOK, map[string]any{"session_token": token, "expires_in": int(b.config.AnonymousTTL.Seconds())})
}

// reserveAnonymous 预留地址配额，并在响应写入之前插入会话信息
func (b *Backend) reserveAnonymous(address, key string, now time.Time) (int, string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return http.StatusServiceUnavailable, "backend_closed"
	}
	b.pruneAnonymous(now)

	// 建立匿名会话前清理限流计数并检查可用容量
	for k, v := range b.limits {
		if !now.Before(v.until) {
			delete(b.limits, k)
		}
	}

	limit, exists := b.limits[address]
	if !exists {
		if len(b.limits) >= 1000 {
			return http.StatusTooManyRequests, "rate_limited"
		}
		limit.until = now.Add(time.Minute)
	}
	limit.count++
	b.limits[address] = limit
	if limit.count > 20 {
		return http.StatusTooManyRequests, "rate_limited"
	}

	if len(b.sessions) >= b.config.MaxSessions {
		return http.StatusServiceUnavailable, "session_capacity"
	}
	b.sessions[key] = &miniBusinessSession{
		mu: make(sessionMutex, 1), expires: now.Add(b.config.AnonymousTTL),
	}
	return http.StatusOK, ""
}

// lookup 通过不透明的凭据加载一个实时业务会话
func (b *Backend) lookup(r *http.Request) (string, *miniBusinessSession) {
	header := r.Header.Values("Authorization")
	if len(header) != 1 {
		return "", nil
	}
	scheme, credential, present := strings.Cut(header[0], " ")
	token := strings.TrimLeft(credential, " ")
	if !present || !strings.EqualFold(scheme, "Bearer") || !validSessionToken(token) {
		return "", nil
	}

	// 解析 Bearer 凭据后按摘要查找业务会话
	key := businessTokenHash(token)
	b.mu.Lock()
	s := b.sessions[key]
	b.mu.Unlock()
	return key, s
}

// remove 移除一个业务会话及其未处理的原生登录操作
func (b *Backend) remove(key string, s *miniBusinessSession) {
	b.mu.Lock()
	if b.sessions[key] == s {
		delete(b.sessions, key)
	}
	b.mu.Unlock()
}

// signedIn 构建经过身份验证的商务会话响应
func (b *Backend) signedIn(w http.ResponseWriter, s *miniBusinessSession) {
	b.mu.Lock()
	closed := b.closed
	b.mu.Unlock()
	if closed || !b.now().Before(s.expires) {
		s.closing = true
		miniBackendError(w, 401, "business_session_expired")
		return
	}
	miniBackendJSON(w, 200, map[string]any{"status": "signed_in", "user": map[string]string{"uid": s.login.Claims.Subject}})
}
