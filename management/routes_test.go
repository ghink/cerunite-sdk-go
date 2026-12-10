package management

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// routeExample 用允许的参数值填充已注册的路由模板
func routeExample(item route) string {
	segments := strings.Split(item.path, "/")

	for index, segment := range segments {
		switch {
		case segment == ":kind":
			segments[index] = factorKinds[item.path][0]
		case strings.HasPrefix(segment, ":"):
			segments[index] = "abc123456789"
		}
	}

	return strings.Join(segments, "/")
}

// TestRegisteredRoutesAreAccepted 允许所有已注册的后端操作，且仅允许其自身的方法
func TestRegisteredRoutesAreAccepted(t *testing.T) {
	registered := map[string]bool{}

	for _, item := range routes {
		registered[strings.Join([]string{item.method, routeExample(item)}, " ")] = true
	}

	if len(routes) == 0 || len(registered) != len(routes) {
		t.Fatal("registered management routes are missing or ambiguous")
	}

	for _, item := range routes {
		example := routeExample(item)

		for _, method := range []string{"GET", "POST", "PATCH", "DELETE", "PUT"} {
			if (validateManagementPath(method, example) == nil) != registered[strings.Join([]string{method, example}, " ")] {
				t.Fatal("allow-list disagrees with the registered routes", method, example)
			}
		}
	}
}

// TestRouteParameterConstraints 在已注册的路由中维护验证因素类型和列表查询
func TestRouteParameterConstraints(t *testing.T) {
	for template := range factorKinds {
		found := false

		for _, item := range routes {
			found = found || item.path == template && item.method == "DELETE"
		}

		if !found {
			t.Fatal("factor constraint refers to an unregistered route", template)
		}
	}

	for template := range listQueries {
		path := routeExample(route{path: template})
		if validateManagementPath("GET", fmt.Sprintf("%s?page=1", path)) != nil || validateManagementPath("POST", fmt.Sprintf("%s?page=1", path)) == nil {
			t.Fatal("list query constraint refers to an unregistered collection", template)
		}
	}

	for _, path := range []string{"/users/abc123456789/factors/passkey", "/users/abc123456789/factors/totp/key", "/users/abc123456789/factors/sms"} {
		if validateManagementPath("DELETE", path) == nil {
			t.Fatal("factor kind escaped its route", path)
		}
	}
}

// TestPagedAdministrativeQueries 允许在自己的路由内使用资源清单页面和精确的连接器选择
func TestPagedAdministrativeQueries(t *testing.T) {
	for _, path := range []string{"/users/abc123456789/sessions", "/users/abc123456789/apps", "/users/abc123456789/identities"} {
		if validateManagementPath("GET", fmt.Sprintf("%s?page=2", path)) != nil {
			t.Fatal("account inventory rejected a page selection", path)
		}
		if validateManagementPath("GET", fmt.Sprintf("%s?ids=sender000026", path)) == nil ||
			validateManagementPath("GET", fmt.Sprintf("%s?page=1&page=2", path)) == nil {
			t.Fatal("account inventory accepted an unsupported query", path)
		}
	}
	query := url.Values{"ids": {"sender000026,retired00001"}, "page_size": {"100"}}
	if validateManagementPath("GET", fmt.Sprintf("/connectors?%s", query.Encode())) != nil {
		t.Fatal("connector catalogue rejected an exact selection")
	}
	if validateManagementPath("GET", "/users/abc123456789?page=2") == nil {
		t.Fatal("account detail accepted inventory pagination")
	}
}

// TestPasskeyIdentifierLength 仅在通行密钥路由中允许使用编码最长的凭据标识符
func TestPasskeyIdentifierLength(t *testing.T) {
	longest := strings.Repeat("A", passkeyIDLimit)

	if validateManagementPath("DELETE", fmt.Sprintf("/users/abc123456789/factors/passkey/%s", longest)) != nil {
		t.Fatal("longest passkey identifier was rejected")
	}

	if validateManagementPath("DELETE", fmt.Sprintf("/users/abc123456789/factors/passkey/%sA", longest)) == nil {
		t.Fatal("overlong passkey identifier was accepted")
	}

	for _, path := range []string{
		fmt.Sprintf("/users/abc123456789/sessions/%s", strings.Repeat("A", segmentLimit+1)),
		fmt.Sprintf("/users/%s/factors/passkey/key", strings.Repeat("A", segmentLimit+1)),
		fmt.Sprintf("/clients/%s", strings.Repeat("A", segmentLimit+1)),
	} {
		if validateManagementPath("DELETE", path) == nil {
			t.Fatal("ordinary parameter exceeded its limit", path)
		}
	}
}
