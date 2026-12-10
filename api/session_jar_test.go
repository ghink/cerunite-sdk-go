package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// jarFixture 为固定来源创建带有可控时钟的 jar 文件
func jarFixture(t *testing.T) (*sessionJar, *url.URL, *time.Time) {
	t.Helper()
	origin, err := url.Parse("https://api.example.com/api/v1/auth/login")

	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	jar := newSessionJar(origin)
	jar.now = func() time.Time { return now }
	return jar, origin, &now
}

// cookieNames 为单个请求地址选择名称的列表
func cookieNames(t *testing.T, jar *sessionJar, raw string) []string {
	t.Helper()
	target, err := url.Parse(raw)

	if err != nil {
		t.Fatal(err)
	}

	names := []string{}

	for _, cookie := range jar.Cookies(target) {
		names = append(names, cookie.Name)
	}

	return names
}

// TestSessionJarScope 仅向匹配的路径、方案以及绑定的源发送 Cookie
func TestSessionJarScope(t *testing.T) {
	jar, origin, _ := jarFixture(t)
	jar.SetCookies(origin, []*http.Cookie{
		{Name: "root", Value: "1", Path: "/"}, {Name: "scoped", Value: "2", Path: "/api/v1/admin"},
		{Name: "implicit", Value: "3"}, {Name: "secure", Value: "4", Path: "/", Secure: true},
		{Name: "parent", Value: "5", Path: "/", Domain: "example.com"}, {Name: "foreign", Value: "6", Path: "/", Domain: "other.test"},
	})
	foreign, _ := url.Parse("https://other.test/")
	jar.SetCookies(foreign, []*http.Cookie{{Name: "injected", Value: "7", Path: "/"}})

	for address, want := range map[string]string{
		"https://api.example.com/api/v1/admin/users":  "scoped parent root secure",
		"https://api.example.com/api/v1/auth/session": "implicit parent root secure",
		"https://api.example.com/api/v1/administer":   "parent root secure",
		"http://api.example.com/api/v1/user/me":       "parent root",
		"https://other.test/api/v1/admin/users":       "",
	} {
		if got := strings.Join(cookieNames(t, jar, address), " "); got != want {
			t.Fatal("unexpected cookie selection or order", address, got)
		}
	}
}

// TestSessionJarLifetime 根据服务器的指示，替换、过期并删除 cookies
func TestSessionJarLifetime(t *testing.T) {
	jar, origin, now := jarFixture(t)
	jar.SetCookies(origin, []*http.Cookie{
		{Name: "session", Value: "old", Path: "/"}, {Name: "short", Value: "1", Path: "/", MaxAge: 60},
		{Name: "dated", Value: "2", Path: "/", Expires: now.Add(2 * time.Minute)}, {Name: "stale", Value: "3", Path: "/", Expires: now.Add(-time.Second)},
	})
	jar.SetCookies(origin, []*http.Cookie{{Name: "session", Value: "new", Path: "/"}})

	if live := jar.live(); len(live) != 3 || live[1].Name != "session" || live[1].Value != "new" {
		t.Fatal("cookie replacement or initial expiry failed")
	}

	*now = now.Add(90 * time.Second)

	if live := jar.live(); len(live) != 2 || live[0].Name != "dated" {
		t.Fatal("elapsed lifetime was not applied")
	}

	jar.SetCookies(origin, []*http.Cookie{{Name: "session", Value: "", Path: "/", MaxAge: -1}})
	*now = now.Add(time.Hour)

	if live := jar.live(); len(live) != 0 {
		t.Fatal("removed or expired cookies remained")
	}
}

// TestSessionJarBounds 忽略过大的 Cookie，并停止超出其限制的增长
func TestSessionJarBounds(t *testing.T) {
	jar, origin, _ := jarFixture(t)
	jar.SetCookies(origin, []*http.Cookie{{Name: "large", Value: string(make([]byte, sessionCookieSize)), Path: "/"}})

	for index := 0; index < sessionCookieLimit+8; index++ {
		jar.SetCookies(origin, []*http.Cookie{{Name: "cookie", Value: "v", Path: fmt.Sprintf("/%s%s", string(rune('a'+index%26)), string(rune('a'+index/26)))}})
	}

	if live := jar.live(); len(live) != sessionCookieLimit {
		t.Fatal("cookie bounds were not applied", len(live))
	}
}
