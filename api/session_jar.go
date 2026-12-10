package api

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// sessionCookieLimit 限制一个会话可以持有的 Cookie 数量
	sessionCookieLimit = 64
	// sessionCookieSize 限制单个 cookie 的名称和值的总长度
	sessionCookieSize = 4096
)

// sessionJar 为可信的 API 来源保存一个浏览器会话的 Cookie
type sessionJar struct {
	mu      sync.Mutex
	host    string
	now     func() time.Time
	cookies map[string]SessionCookie
}

// newSessionJar 创建一个与 API 来源绑定的空 Cookie 存储
func newSessionJar(origin *url.URL) *sessionJar {
	return &sessionJar{host: origin.Host, now: time.Now, cookies: map[string]SessionCookie{}}
}

// cookieKey 通过名称和路径识别存储的 Cookie
func cookieKey(name, path string) string { return strings.Join([]string{name, path}, "\x00") }

// defaultCookiePath 从请求的路径中派生一个不命名任何 cookie 的 cookie 路径
func defaultCookiePath(requestPath string) string {
	index := strings.LastIndex(requestPath, "/")

	if !strings.HasPrefix(requestPath, "/") || index == 0 {
		return "/"
	}

	return requestPath[:index]
}

// domainMatches 允许一个覆盖请求主机的 cookie 域名
func domainMatches(host, domain string) bool {
	domain = strings.ToLower(strings.TrimPrefix(domain, "."))
	host = strings.ToLower(host)
	return domain == "" || host == domain || strings.HasSuffix(host, fmt.Sprintf(".%s", domain))
}

// pathMatches 检查请求路径是否在指定的 cookie 路径内
func pathMatches(requestPath, cookiePath string) bool {
	if requestPath == cookiePath {
		return true
	}

	if !strings.HasPrefix(requestPath, cookiePath) {
		return false
	}

	return strings.HasSuffix(cookiePath, "/") || requestPath[len(cookiePath)] == '/'
}

// entry 将接收到的 Cookie 进行转换，并报告它是否仍然有效
func (j *sessionJar) entry(source *url.URL, cookie *http.Cookie) (SessionCookie, bool) {
	entry := SessionCookie{Name: cookie.Name, Value: cookie.Value, Path: cookie.Path, Secure: cookie.Secure}

	if !strings.HasPrefix(entry.Path, "/") {
		entry.Path = defaultCookiePath(source.Path)
	}

	if cookie.MaxAge > 0 {
		entry.Expires = j.now().Add(time.Duration(cookie.MaxAge) * time.Second)
	} else if !cookie.Expires.IsZero() {
		entry.Expires = cookie.Expires
	}

	return entry, cookie.MaxAge >= 0 && !entry.expired(j.now())
}

// SetCookies 存储、替换并删除从 API 来源接收到的 Cookie
func (j *sessionJar) SetCookies(source *url.URL, cookies []*http.Cookie) {
	// 只接收指定服务主机设置的 Cookie，再按域和路径更新存储
	if source.Host != j.host {
		return
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	for _, cookie := range cookies {
		if cookie.Name == "" || len(cookie.Name)+len(cookie.Value) > sessionCookieSize || !domainMatches(source.Hostname(), cookie.Domain) {
			continue
		}

		entry, live := j.entry(source, cookie)
		key := cookieKey(entry.Name, entry.Path)
		_, known := j.cookies[key]

		if !live {
			delete(j.cookies, key)
		} else if known || len(j.cookies) < sessionCookieLimit {
			j.cookies[key] = entry
		}
	}
}

// live 以稳定的顺序返回未过期的 Cookie，并删除过期的 Cookie
func (j *sessionJar) live() []SessionCookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	result := make([]SessionCookie, 0, len(j.cookies))

	// 在锁内筛选仍有效的 Cookie，返回前固定顺序
	for key, entry := range j.cookies {
		if entry.expired(j.now()) {
			delete(j.cookies, key)
			continue
		}

		result = append(result, entry)
	}

	sort.Slice(result, func(left, right int) bool {
		if len(result[left].Path) != len(result[right].Path) {
			return len(result[left].Path) > len(result[right].Path)
		}

		return result[left].Name < result[right].Name
	})
	return result
}

// Cookies 选择适用于 API 来源请求的存储的 Cookie
func (j *sessionJar) Cookies(target *url.URL) []*http.Cookie {
	if target.Host != j.host {
		return nil
	}

	var result []*http.Cookie

	for _, entry := range j.live() {
		if pathMatches(target.Path, entry.Path) && (!entry.Secure || target.Scheme == "https") {
			result = append(result, &http.Cookie{Name: entry.Name, Value: entry.Value})
		}
	}

	return result
}

// restore 用之前导出的 Cookie 替换存储的 Cookie
func (j *sessionJar) restore(cookies []SessionCookie) bool {
	restored := map[string]SessionCookie{}

	for _, entry := range cookies {
		probe := http.Cookie{Name: entry.Name, Value: entry.Value, Path: entry.Path}

		if probe.Valid() != nil || !strings.HasPrefix(entry.Path, "/") || len(entry.Name)+len(entry.Value) > sessionCookieSize {
			return false
		}

		if !entry.expired(j.now()) {
			restored[cookieKey(entry.Name, entry.Path)] = entry
		}
	}

	if len(restored) > sessionCookieLimit {
		return false
	}

	// 全部 Cookie 校验通过后才一次替换当前保存的数据
	j.mu.Lock()
	defer j.mu.Unlock()
	j.cookies = restored
	return true
}
