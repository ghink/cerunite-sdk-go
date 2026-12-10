package oidc

// validIdentityScopes 验证签发方流程支持的不同的身份作用域
func validIdentityScopes(scopes []string, allowOffline bool) bool {
	seen := make(map[string]bool, 6)
	for _, scope := range scopes {
		switch scope {
		case "openid", "profile", "email", "phone", "address":
		case "offline_access":
			if !allowOffline {
				return false
			}
		default:
			return false
		}

		// 每项身份作用域只能出现一次，重复项不计作一次有效请求
		if seen[scope] {
			return false
		}
		seen[scope] = true
	}
	return seen["openid"]
}
