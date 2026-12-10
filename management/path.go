package management

import (
	"net/url"
	"slices"
	"strings"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

const (
	// segmentLimit 限制普通路径参数
	segmentLimit = 128
	// passkeyIDLimit 允许最长的编码 WebAuthn 凭据标识符
	passkeyIDLimit = 1364
)

// listQueries 指定查询参数，每个已注册的集合模板都接受这些参数
var listQueries = map[string][]string{
	"/users":                 {"page", "q", "admin", "disabled"},
	"/users/:uid/sessions":   {"page"},
	"/users/:uid/apps":       {"page"},
	"/users/:uid/identities": {"page"},
	"/dynamic-clients":       {"page"},
	"/invitations":           {"page"},
	"/clients":               {"page", "page_size", "q", "sort", "application_type", "disabled", "allow_impersonation"},
	"/mini-programs":         {"page", "page_size", "q", "sort", "platform"},
	"/connectors":            {"page", "page_size", "q", "sort", "category", "capability", "enabled", "ids"},
}

// factorKinds 命名每个移除路由所接受的身份验证因素
var factorKinds = map[string][]string{
	"/users/:uid/factors/:kind":     {"totp", "recovery"},
	"/users/:uid/factors/:kind/:id": {"passkey"},
}

// validateManagementPath 验证资源路径是否与已注册的管理操作相匹配
func validateManagementPath(method, raw string) error {
	if len(raw) > 4096 || strings.ContainsAny(raw, "\\\r\n\x00") || !strings.HasPrefix(raw, "/") {
		return sdkerrors.ErrUnsupportedManagementOperation
	}
	u, err := url.Parse(raw)
	if err != nil {
		return sdkerrors.ErrUnsupportedManagementOperation.WithContext("management.path").WithCause(err)
	}
	if u.IsAbs() || u.Host != "" || u.Fragment != "" || u.User != nil {
		return sdkerrors.ErrUnsupportedManagementOperation
	}

	// 按公开的管理路由匹配方法、路径段和查询规则，再允许发出请求
	parts := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	for _, item := range routes {
		if item.method == method && matchesRoute(item.path, parts) {
			return validateManagementQuery(item.method, item.path, u)
		}
	}
	return sdkerrors.ErrUnsupportedManagementOperation
}

// matchesRoute 将转义后的路径段与已注册的路由模板进行比较
func matchesRoute(template string, parts []string) bool {
	segments := strings.Split(strings.TrimPrefix(template, "/"), "/")
	if len(segments) != len(parts) {
		return false
	}

	for index, segment := range segments {
		if !strings.HasPrefix(segment, ":") {
			if parts[index] != segment {
				return false
			}
			continue
		}
		if !validParameter(template, segment[1:], parts[index]) {
			return false
		}
	}
	return true
}

// validParameter 验证一个路由参数是否符合其路由允许的值
func validParameter(template, name, value string) bool {
	switch {
	case name == "kind":
		return slices.Contains(factorKinds[template], value)
	case name == "id" && template == "/users/:uid/factors/:kind/:id":
		return plainSegment(value, passkeyIDLimit)
	case name == "id" && template == "/users/:uid/apps/:id":
		if id, err := url.PathUnescape(value); err == nil && trustedurl.MetadataClientID(id) {
			return true
		}
	}
	return plainSegment(value, segmentLimit)
}

// plainSegment 接受一个不受路径转义的有限标识符
func plainSegment(value string, limit int) bool {
	if value == "" || value == "." || value == ".." || len(value) > limit {
		return false
	}

	for _, ch := range value {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-' || ch == '.') {
			return false
		}
	}
	return true
}

// validateManagementQuery 限制查询参数只适用于支持的集合操作
func validateManagementQuery(method, template string, u *url.URL) error {
	if u.RawQuery == "" {
		return nil
	}

	permitted, listed := listQueries[template]
	if method != "GET" || !listed {
		return sdkerrors.ErrUnsupportedManagementOperation
	}

	// 按这条管理路由允许的查询字段逐项检查，每个字段最多出现一次
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return sdkerrors.ErrUnsupportedManagementOperation.WithContext("management.query").WithCause(err)
	}

	for key, values := range query {
		if len(values) != 1 || !slices.Contains(permitted, key) {
			return sdkerrors.ErrUnsupportedManagementOperation
		}
	}
	return nil
}
