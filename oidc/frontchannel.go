package oidc

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// FrontchannelLogoutHandler 应用与会话 cookie 绑定的浏览器注销通知
func (c *Client) FrontchannelLogoutHandler(registry SessionRegistry, cookieID func(*http.Request) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		issuer, _ := url.Parse(c.config.Issuer)

		if strings.ContainsAny(issuer.Host, ";,\"' \t\r\n") {
			http.Error(w, sdkerrors.ErrInvalidIssuer.Error(), http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Security-Policy", fmt.Sprintf("default-src 'none'; frame-ancestors %s://%s; base-uri 'none'", issuer.Scheme, issuer.Host))
		w.Header().Del("X-Frame-Options")

		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			w.WriteHeader(405)
			return
		}

		// 将无符号通知绑定到浏览器会话 Cookie 中
		q, err := url.ParseQuery(r.URL.RawQuery)

		if err != nil || len(q["iss"]) != 1 || len(q["sid"]) != 1 || q.Get("sid") == "" || len(q.Get("sid")) > 256 {
			http.Error(w, sdkerrors.ErrInvalidLogoutRequest.Error(), http.StatusBadRequest)
			return
		}

		if !registryConfigured(registry) || cookieID == nil {
			http.Error(w, sdkerrors.ErrLogoutUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}

		binding := cookieID(r)
		if binding == "" || q.Get("iss") != c.config.Issuer {
			w.WriteHeader(http.StatusOK)
			return
		}
		if err = registry.ApplyFrontchannelLogout(r.Context(), binding, q.Get("iss"), q.Get("sid")); err != nil {
			http.Error(w, sdkerrors.ErrLogoutUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(200)
	})
}

// registryConfigured 在请求分发之前拒绝缺失的存储实现
func registryConfigured(registry SessionRegistry) bool {
	if registry == nil {
		return false
	}

	// 接口本身有值时，内部仍可能保存空指针，使用注册表前还要检查其具体值
	value := reflect.ValueOf(registry)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !value.IsNil()
	default:
		return true
	}
}
