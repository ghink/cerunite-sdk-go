package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// SessionCookie 携带一个导出浏览器会话的 Cookie
type SessionCookie struct {
	// Name 标识该 Cookie
	Name string `json:"name"`
	// Value 包含私有 Cookie 值
	Value string `json:"value"`
	// Path 限制接收该 cookie 的请求路径
	Path string `json:"path"`
	// Secure 将 cookie 限制于 HTTPS 请求
	Secure bool `json:"secure,omitempty"`
	// Expires 终止 cookie 的生命周期，对于没有期限的 cookie 来说，这相当于将其生命周期置为 0
	Expires time.Time `json:"expires"`
}

// expired 报告 cookie 的生命周期是否已结束
func (cookie SessionCookie) expired(now time.Time) bool {
	return !cookie.Expires.IsZero() && !cookie.Expires.After(now)
}

// String 返回一个无凭据的 Cookie 描述
func (cookie SessionCookie) String() string { return "api.SessionCookie" }

// GoString 返回一个无凭据的 Cookie 表示形式
func (cookie SessionCookie) GoString() string { return cookie.String() }

// SessionState 负责存储一个浏览器会话的 Cookie 和 CSRF 凭证，以便存储在客户端之外
type SessionState struct {
	// Origin 标识签发该会话的 API 源
	Origin string `json:"origin"`
	// Cookies 列出未过期的会话 Cookie
	Cookies []SessionCookie `json:"cookies"`
	// CSRFTokens 将每个会话的受众映射到其最新的凭证
	CSRFTokens map[Audience]string `json:"csrf_tokens"`
}

// String 返回一个无凭据的会话描述
func (state SessionState) String() string { return "api.SessionState" }

// GoString 返回一个无凭据的会话表示形式
func (state SessionState) GoString() string { return state.String() }

// validProof 接受一种受限制的、符合安全标准的 CSRF 凭证
func validProof(token string) bool {
	if token == "" || len(token) > 512 {
		return false
	}

	for _, char := range token {
		if char < 0x21 || char > 0x7e {
			return false
		}
	}

	return true
}

// sessionRoute 标识用于选择凭证和记录注销的路由路径
func sessionRoute(path string) string {
	base, _, _ := strings.Cut(path, "?")
	return strings.TrimRight(base, "/")
}

// issuedAudience 将会话命名为路由，建立或报告
func issuedAudience(base string) Audience {
	if strings.HasPrefix(base, "/admin/") || strings.HasPrefix(base, "/admin-auth/") {
		return Admin
	}

	return Account
}

// Session 导出当前的 Cookie 和 CSRF 凭证，以便存储在客户端之外
func (c *Client) Session() SessionState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := SessionState{Origin: c.config.Origin, Cookies: c.jar.live(), CSRFTokens: map[Audience]string{}}

	for selected, token := range c.proofs {
		state.CSRFTokens[selected] = token
	}

	return state
}

// restoreSession 加载属于配置来源的导出会话
func (c *Client) restoreSession(state *SessionState) error {
	if state == nil {
		return nil
	}

	if state.Origin != c.config.Origin {
		return sdkerrors.ErrAPIInput.WithContext("session").WithResourceID("origin")
	}

	for selected, token := range state.CSRFTokens {
		if (selected != Account && selected != Admin) || !validProof(token) {
			return sdkerrors.ErrAPIInput.WithContext("session").WithResourceID("csrf_tokens")
		}

		c.proofs[selected] = token
	}

	if !c.jar.restore(state.Cookies) {
		return sdkerrors.ErrAPIInput.WithContext("session").WithResourceID("cookies")
	}

	return nil
}

// sessionReply 保留随 HTTP 响应发送的会话版本
type sessionReply struct {
	*http.Response
	sent    *http.Request
	version uint64
}

// bindSession 抓取选中的凭证和 Cookie，用于一个外出请求
func (c *Client) bindSession(req *http.Request, path string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if token := c.proofs[audience(path)]; token != "" && req.Header.Get("X-CSRF-Token") == "" {
		req.Header.Set("X-CSRF-Token", token)
	}
	for _, cookie := range c.jar.Cookies(req.URL) {
		req.AddCookie(cookie)
	}
	return c.versions[issuedAudience(sessionRoute(path))]
}

// observe 在会话有效期内，同时发布响应 Cookie 和凭证
func (c *Client) observe(path string, reply *sessionReply, data json.RawMessage) {
	base := sessionRoute(path)
	var result struct {
		CSRFToken string `json:"csrf_token"`
	}
	_ = json.Unmarshal(data, &result)
	c.mu.Lock()
	defer c.mu.Unlock()
	selected := issuedAudience(base)

	// 较早发出的会话读取可能晚于登录或退出返回，用版本号丢弃这类旧结果
	if reply.sent.Method == http.MethodGet && c.versions[selected] != reply.version {
		return
	}

	cookies := reply.Cookies()
	c.jar.SetCookies(reply.sent.URL, cookies)
	for _, cookie := range cookies {
		switch strings.TrimPrefix(cookie.Name, "__Host-") {
		case "cerunite-account":
			c.forgetProof(Account)
		case "cerunite-admin":
			c.forgetProof(Admin)
		}
	}

	if data != nil {
		switch base {
		case "/auth/logout", "/account/logout-all":
			c.forgetProof(Account)
			c.forgetProof(Admin)
		case "/admin-auth/logout":
			c.forgetProof(Admin)
		}
	}
	if validProof(result.CSRFToken) && c.proofs[selected] != result.CSRFToken {
		c.proofs[selected] = result.CSRFToken
		c.versions[selected]++
	}
}

// forgetProof 使之前的凭证和该受众的任何未解决读取无效
func (c *Client) forgetProof(selected Audience) {
	delete(c.proofs, selected)
	c.versions[selected]++
}
