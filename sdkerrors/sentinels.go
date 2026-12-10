package sdkerrors

// ErrBrowserBindingRequired 需要识别一个随机的浏览器-会话绑定
var ErrBrowserBindingRequired = newFault("a random browser-session binding is required")

// ErrInvalidAccountOrigin 标识账号来源必须是精确的 https 来源
var ErrInvalidAccountOrigin = newFault("account origin must be an exact https origin")

// ErrDevicePending 设备授权尚未确定
var ErrDevicePending = newFault("device authorisation is pending")

// ErrDiscoveryIssuerMismatch 标识发现签发方不匹配
var ErrDiscoveryIssuerMismatch = newFault("discovery issuer mismatch")

// ErrDuplicateJWKID 标识重复的 JWT 密钥 ID
var ErrDuplicateJWKID = newFault("duplicate jwk id")

// ErrDuplicateLoginState 标识重复的登录状态
var ErrDuplicateLoginState = newFault("duplicate login state")

// ErrUntrustedEndpoint 标识端点是否位于配置的签发方范围之外
var ErrUntrustedEndpoint = newFault("endpoint is outside the configured issuer origin")

// ErrUnexpectedManagementInput 标识获取功能不能包含管理输入
var ErrUnexpectedManagementInput = newFault("get cannot have management input")

// ErrHTTPSRequired 标识需要 https
var ErrHTTPSRequired = newFault("https required")

// ErrInvalidBusinessAPIOrigin 标识无效的商业 API 来源
var ErrInvalidBusinessAPIOrigin = newFault("invalid business api origin")

// ErrInvalidCallback 标识无效的、过期的或已被使用的登录回调
var ErrInvalidCallback = newFault("invalid, expired or already used login callback")

// ErrInvalidDeviceLogin 标识无效、过期或已完成的设备登录
var ErrInvalidDeviceLogin = newFault("invalid, expired or completed device login")

// ErrInvalidImpersonation 标识无效的、过期的或已结束的冒充行为
var ErrInvalidImpersonation = newFault("invalid, expired or ended impersonation")

// ErrInvalidIssuerJSON 标识无效的签发方 JSON 数据
var ErrInvalidIssuerJSON = newFault("invalid issuer json")

// ErrInvalidIssuerResponseSize 检测无效的签发方响应大小
var ErrInvalidIssuerResponseSize = newFault("invalid issuer response size")

// ErrInvalidJWKID 标识无效的 JWK ID
var ErrInvalidJWKID = newFault("invalid jwk id")

// ErrInvalidJWKS 标识无效的 JWT 密钥
var ErrInvalidJWKS = newFault("invalid jwks")

// ErrInvalidManagementCredential 标识无效的管理凭据
var ErrInvalidManagementCredential = newFault("invalid management credential")

// ErrInvalidManagementInput 标识无效的管理输入
var ErrInvalidManagementInput = newFault("invalid management input")

// ErrInvalidManagementJSON 标识无效的管理 JSON
var ErrInvalidManagementJSON = newFault("invalid management json")

// ErrInvalidManagementRequest 标识无效的管理请求
var ErrInvalidManagementRequest = newFault("invalid management request")

// ErrInvalidManagementResponse 标识无效的管理响应
var ErrInvalidManagementResponse = newFault("invalid management response")

// ErrInvalidManagementResponseSize 检测无效的管理响应大小
var ErrInvalidManagementResponseSize = newFault("invalid management response size")

// ErrInvalidManagementTokenResponse 标识无效的管理令牌响应
var ErrInvalidManagementTokenResponse = newFault("invalid management token response")

// ErrInvalidMiniBackendLimits 标识无效的迷你后端限制
var ErrInvalidMiniBackendLimits = newFault("invalid mini backend limits")

// ErrInvalidMiniLogin 标识无效、过期或已完成的迷你登录
var ErrInvalidMiniLogin = newFault("invalid, expired or completed mini login")

// ErrInvalidMiniLoginOptions 标识无效的迷你登录选项
var ErrInvalidMiniLoginOptions = newFault("invalid mini login options")

// ErrInvalidMiniRequest 标识无效的迷你请求
var ErrInvalidMiniRequest = newFault("invalid mini request")

// ErrInvalidMiniResponse 标识无效的迷你响应
var ErrInvalidMiniResponse = newFault("invalid mini response")

// ErrInvalidPage 标识无效的页面
var ErrInvalidPage = newFault("invalid page")

// ErrInvalidPersonalAPIJSON 标识无效的个人 API JSON
var ErrInvalidPersonalAPIJSON = newFault("invalid personal api json")

// ErrInvalidPersonalAPIRequest 标识无效的个人 API 请求
var ErrInvalidPersonalAPIRequest = newFault("invalid personal api request")

// ErrInvalidPersonalAPIResponse 标识无效的个人 API 响应
var ErrInvalidPersonalAPIResponse = newFault("invalid personal api response")

// ErrInvalidPersonalAPIResponseSize 标识无效的个人 API 响应大小
var ErrInvalidPersonalAPIResponseSize = newFault("invalid personal api response size")

// ErrInvalidPersonalPage 标识无效的个人页面
var ErrInvalidPersonalPage = newFault("invalid personal page")

// ErrInvalidPersonalProfile 标识无效的个人资料
var ErrInvalidPersonalProfile = newFault("invalid personal profile")

// ErrInvalidPersonalResourceID 标识无效的个人资源 ID
var ErrInvalidPersonalResourceID = newFault("invalid personal resource id")

// ErrInvalidPersonalToken 标识无效的个人令牌
var ErrInvalidPersonalToken = newFault("invalid personal token")

// ErrInvalidRSAKey 标识无效的 RSA 密钥
var ErrInvalidRSAKey = newFault("invalid rsa key")

// ErrInvalidSessionRegistration 标识无效的会话注册
var ErrInvalidSessionRegistration = newFault("invalid session registration")

// ErrInvalidToken 标识无效的签名身份或注销令牌
var ErrInvalidToken = newFault("invalid signed token")

// ErrInvalidTokenResponse 标识无效的令牌响应
var ErrInvalidTokenResponse = newFault("invalid token response")

// ErrInvalidURL 标识无效的 URL
var ErrInvalidURL = newFault("invalid url")

// ErrIssuerRequestFailed 标识签发方请求失败
var ErrIssuerRequestFailed = newFault("issuer request failed")

// ErrNoSigningKeys 标识 JWKS 密钥库中没有可用的签名密钥
var ErrNoSigningKeys = newFault("jwks has no usable signing keys")

// ErrLogoutRegistryFull 标识注销注册表完整信息
var ErrLogoutRegistryFull = newFault("logout registry full")

// ErrInvalidManagementOrigin 标识管理 API 需要精确的 https 来源
var ErrInvalidManagementOrigin = newFault("management api requires an exact https origin")

// ErrManagementClosed 标识管理客户端已关闭
var ErrManagementClosed = newFault("management client is closed")

// ErrManagementRequestFailed 标识管理请求失败
var ErrManagementRequestFailed = newFault("management request failed")

// ErrManagementRevocationNotConfirmed 未确认的管理撤销操作
var ErrManagementRevocationNotConfirmed = newFault("management revocation not confirmed")

// ErrManagementTokenExpiredDuringRequest 在请求过程中，管理令牌已过期
var ErrManagementTokenExpiredDuringRequest = newFault("management token expired during request")

// ErrMiniBackendCleanupRequiresRetry 确认小型后端清理需要重试
var ErrMiniBackendCleanupRequiresRetry = newFault("mini backend cleanup requires retry")

// ErrMiniBackendCloseRequiresRetry 标识小型后端关闭需要重试
var ErrMiniBackendCloseRequiresRetry = newFault("mini backend close requires retry")

// ErrInvalidMiniBackendConfig 需要公共客户端和连接的 mini 后端才能识别
var ErrInvalidMiniBackendConfig = newFault("mini backend requires a public client and connection")

// ErrMiniPublicClientRequired 确认迷你登录需要一个公共客户端
var ErrMiniPublicClientRequired = newFault("mini login requires a public client")

// ErrMiniOpenIDRequired 标识迷你登录需要开放 ID 作用域
var ErrMiniOpenIDRequired = newFault("mini login requires openid scope")

// ErrNoEndSessionEndpoint 未识别到会话端点
var ErrNoEndSessionEndpoint = newFault("no end-session endpoint")

// ErrPersonalAPIRequestFailed 个人 API 请求失败
var ErrPersonalAPIRequestFailed = newFault("personal api request failed")

// ErrInvalidPersonalOrigin 个人 API 的识别需要精确的 https 来源
var ErrInvalidPersonalOrigin = newFault("personal api requires an exact https origin")

// ErrPersonalRevocationNotConfirmed 未确认的个人撤销信息
var ErrPersonalRevocationNotConfirmed = newFault("personal revocation not confirmed")

// ErrSessionRegistryFull 标识会话注册器完整信息
var ErrSessionRegistryFull = newFault("session registry full")

// ErrSessionWasLoggedOut 确认会话已注销
var ErrSessionWasLoggedOut = newFault("session was logged out")

// ErrTooManyPendingLogins 标识的待处理登录次数过多
var ErrTooManyPendingLogins = newFault("too many pending logins")

// ErrUnsupportedIdentityScope 标识不支持的身份作用域
var ErrUnsupportedIdentityScope = newFault("unsupported identity scope")

// ErrUnsupportedManagementOperation 标识不支持的管理操作
var ErrUnsupportedManagementOperation = newFault("unsupported management operation")

// ErrInvalidIssuer 标识无效的签发方格式
var ErrInvalidIssuer = newFault("invalid issuer format")
