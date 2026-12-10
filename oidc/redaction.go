package oidc

// String 返回一个无凭据的客户端描述
func (c *Client) String() string { return "oidc.Client" }

// GoString 返回一个无凭据的 Go 表示形式
func (c *Client) GoString() string { return c.String() }

// String 返回一个无凭据的配置描述
func (c Config) String() string { return "oidc.Config" }

// GoString 返回一个无凭据的 Go 表示形式
func (c Config) GoString() string { return c.String() }

// String 返回一个无凭据的令牌描述
func (t TokenSet) String() string { return "oidc.TokenSet" }

// GoString 返回一个无凭据的 Go 表示形式
func (t TokenSet) GoString() string { return t.String() }

// String 返回无凭据的事务描述
func (t Transaction) String() string { return "oidc.Transaction" }

// GoString 返回一个无凭据的 Go 表示形式
func (t Transaction) GoString() string { return t.String() }

// String 返回无凭据的小程序流程描述
func (f *MiniLogin) String() string { return "oidc.MiniLogin" }

// GoString 返回一个无凭据的 Go 表示形式
func (f *MiniLogin) GoString() string { return f.String() }

// String 返回无凭据的设备授权流程描述
func (f *DeviceLogin) String() string { return "oidc.DeviceLogin" }

// GoString 返回一个无凭据的 Go 表示形式
func (f *DeviceLogin) GoString() string { return f.String() }

// String 返回一个无凭据的支持会话描述
func (s *ImpersonationSession) String() string { return "oidc.ImpersonationSession" }

// GoString 返回一个无凭据的 Go 表示形式
func (s *ImpersonationSession) GoString() string { return s.String() }

// String 返回一个无凭据的事务存储描述
func (s *MemoryTransactionStore) String() string { return "oidc.MemoryTransactionStore" }

// GoString 返回一个无凭据的 Go 表示形式
func (s *MemoryTransactionStore) GoString() string { return s.String() }

// String 返回一个无凭据的 MiniLoginOptions 描述
func (v MiniLoginOptions) String() string { return "oidc.MiniLoginOptions" }

// GoString 返回一个无凭据的 MiniLoginOptions 表示形式
func (v MiniLoginOptions) GoString() string { return v.String() }

// String 返回一个无凭据的 MiniInteractionInput 描述
func (v MiniInteractionInput) String() string { return "oidc.MiniInteractionInput" }

// GoString 返回一个无凭据的 MiniInteractionInput 表示形式
func (v MiniInteractionInput) GoString() string { return v.String() }

// String 返回一个无凭据的 MiniInteraction 描述
func (v MiniInteraction) String() string { return "oidc.MiniInteraction" }

// GoString 返回一个无凭据的 MiniInteraction 表示
func (v MiniInteraction) GoString() string { return v.String() }

// String 返回一个无凭据的 LoginResult 描述
func (v LoginResult) String() string { return "oidc.LoginResult" }

// GoString 返回一个无凭据的 LoginResult 表示形式
func (v LoginResult) GoString() string { return v.String() }

// String 返回描述，不包含已验证的声明值
func (v Claims) String() string { return "oidc.Claims" }

// GoString 返回 Go 语言表示形式，不包含已验证的声明值
func (v Claims) GoString() string { return v.String() }

// String 返回描述，不包含凭据或声明值
func (v TokenVerificationResult) String() string { return "oidc.TokenVerificationResult" }

// GoString 返回一个不包含凭据或声明值的 Go 表示形式
func (v TokenVerificationResult) GoString() string { return v.String() }

// String 返回描述，无需设备验证代码
func (v DeviceLoginInfo) String() string { return "oidc.DeviceLoginInfo" }

// GoString 返回不含设备验证码的 Go 语言表示形式
func (v DeviceLoginInfo) GoString() string { return v.String() }

// String 返回小程序登录状态类型
func (v MiniLoginInfo) String() string { return "oidc.MiniLoginInfo" }

// GoString 返回 Go 语言格式的小程序登录状态类型
func (v MiniLoginInfo) GoString() string { return v.String() }

// String 返回描述，不包含浏览器绑定或账号详细信息
func (v ImpersonationOptions) String() string { return "oidc.ImpersonationOptions" }

// GoString 返回一个不包含浏览器绑定或账号详情的 Go 表示形式
func (v ImpersonationOptions) GoString() string { return v.String() }

// String 返回描述，不包含事务凭证或账号详细信息
func (v ImpersonationRequest) String() string { return "oidc.ImpersonationRequest" }

// GoString 返回 Go 语言表示形式，但不包含事务凭证或账号详细信息
func (v ImpersonationRequest) GoString() string { return v.String() }

// String 返回描述时无需添加角色扮演说明
func (v ImpersonationInfo) String() string { return "oidc.ImpersonationInfo" }

// GoString 返回一个没有冒充属性的 Go 表示形式
func (v ImpersonationInfo) GoString() string { return v.String() }
