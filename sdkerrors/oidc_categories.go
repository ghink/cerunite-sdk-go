package sdkerrors

// ErrSigningKeysThrottled 在签发方刷新间隔期间识别一个未知密钥
var ErrSigningKeysThrottled = newFault("signing key refresh temporarily throttled")

// ErrInvalidClientID 标识无效的客户端标识符配置
var ErrInvalidClientID = newFault("invalid client identifier")

// ErrInvalidIssuerEndpoint 标识签发方返回的无效端点元数据
var ErrInvalidIssuerEndpoint = newFault("invalid issuer endpoint")

// ErrInvalidRefreshInput 标识缺失的刷新凭据或预期的身份
var ErrInvalidRefreshInput = newFault("invalid refresh input")

// ErrInvalidUserInfoInput 标识无效的访问凭据或调用者提供的预期身份
var ErrInvalidUserInfoInput = newFault("invalid user information input")

// ErrInvalidUserInfoResponse 标识与验证身份不符的签发方用户信息
var ErrInvalidUserInfoResponse = newFault("invalid user information response")

// ErrInvalidRevocationInput 标识用于撤销的缺失凭据
var ErrInvalidRevocationInput = newFault("invalid revocation input")

// ErrNoRevocationEndpoint 标识无撤销支持的签发方元数据
var ErrNoRevocationEndpoint = newFault("revocation endpoint unavailable")

// ErrInvalidDeviceConfig 标识不支持的客户端身份验证或缺少可信账号来源
var ErrInvalidDeviceConfig = newFault("invalid device login configuration")

// ErrInvalidDeviceScopes 标识不支持或重复的设备登录权限
var ErrInvalidDeviceScopes = newFault("invalid device login scopes")

// ErrNoDeviceAuthorisationEndpoint 在无需设备授权的情况下识别签发方元数据
var ErrNoDeviceAuthorisationEndpoint = newFault("device authorisation endpoint unavailable")

// ErrInvalidDeviceResponse 标识违反预期协议绑定的签发方设备指令
var ErrInvalidDeviceResponse = newFault("invalid device authorisation response")

// ErrInvalidMiniInteractionInput 标识不支持的本地关联输入或编码失败的输入
var ErrInvalidMiniInteractionInput = newFault("invalid native interaction input")

// ErrInvalidImpersonationInput 标识无效的调用方提供的身份冒充选项或凭证格式
var ErrInvalidImpersonationInput = newFault("invalid impersonation input")

// ErrInvalidImpersonationResponse 标识违反预期绑定的签发方访问元数据或操作者归属信息
var ErrInvalidImpersonationResponse = newFault("invalid impersonation response")

// ErrTransactionStoreUnavailable 标识失败的应用凭证存储操作
var ErrTransactionStoreUnavailable = newFault("transaction store unavailable")

// ErrInvalidLoginRedirect 标识一个无效的调用方提供的浏览器登录目标
var ErrInvalidLoginRedirect = newFault("invalid login redirect")

// ErrInvalidLogoutOptions 标识浏览器注销凭证或目标是否无效
var ErrInvalidLogoutOptions = newFault("invalid logout options")

// ErrInvalidMiniBackendRedirect 标识无效的业务后端回调配置
var ErrInvalidMiniBackendRedirect = newFault("invalid native business callback")
