// Code generated from the API contract. DO NOT EDIT.

// 以下定义与 TypeScript SDK 的 JSON 模型保持一致

package api

import (
	"encoding/json"
)

// AccountUser 描述公共账号资料
type AccountUser struct {
	// Username 包含可选的账号登录名称
	Username *string `json:"username"`
	// Profile 包含公共自定义个人资料字段
	Profile map[string]json.RawMessage `json:"profile"`
	// UID 使用其公共标识符来识别账号
	UID string `json:"uid"`
	// Email 包含账号电子邮件地址
	Email *string `json:"email"`
	// Phone 包含账号电话号码
	Phone *string `json:"phone"`
	// AvatarURL 查找账号头像图片
	AvatarURL string `json:"avatar_url"`
	// DisplayName 包含界面中显示的名称
	DisplayName string `json:"display_name"`
	// Disabled 报告访问是否被禁用
	Disabled bool `json:"disabled"`
	// Admin 报告该账号是否拥有管理员权限
	Admin bool `json:"admin"`
	// TOTPEnabled 报告是否注册了基于时间的第二因素
	TOTPEnabled bool `json:"totp_enabled"`
	// HasPassword 是否账号有永久密码
	HasPassword bool `json:"has_password"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// UpdatedAt 标识个人资料的最新版本
	UpdatedAt *string `json:"updated_at,omitempty"`
}

// String 返回省略字段值的类型描述
func (value AccountUser) String() string { return "api.AccountUser" }

// GoString 返回省略字段值的 Go 格式表示
func (value AccountUser) GoString() string { return value.String() }

// SessionResult 描述一个浏览器会话及其 CSRF 令牌
type SessionResult struct {
	// User 包含由此操作建立的账号资料
	User *AccountUser `json:"user"`
	// CSRFToken 携带用于受保护操作的浏览器令牌
	CSRFToken string `json:"csrf_token"`
	// Session 描述当前浏览器的身份验证权限
	Session *SessionSummary `json:"session,omitempty"`
}

// String 返回省略字段值的类型描述
func (value SessionResult) String() string { return "api.SessionResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value SessionResult) GoString() string { return value.String() }

// LoginResult 描述下一个身份验证步骤
type LoginResult struct {
	// User 包含由此操作建立的账号资料
	User *AccountUser `json:"user,omitempty"`
	// CSRFToken 携带用于受保护操作的浏览器令牌
	CSRFToken *string `json:"csrf_token,omitempty"`
	// PasswordChangeRequired 报告是否需要更改密码以完成登录
	PasswordChangeRequired *bool `json:"password_change_required,omitempty"`
	// MFARequired 表示是否必须核验额外的身份验证因素
	MFARequired *bool `json:"mfa_required,omitempty"`
	// ChallengeID 标识需要完成的验证质询
	ChallengeID *string `json:"challenge_id,omitempty"`
	// Session 描述当前浏览器的身份验证权限
	Session *SessionSummary `json:"session,omitempty"`
}

// String 返回省略字段值的类型描述
func (value LoginResult) String() string { return "api.LoginResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value LoginResult) GoString() string { return value.String() }

// LinkCompletionResult 完成身份验证电子邮件链接的结果
type LinkCompletionResult struct {
	// PasswordReset 报告称，链接取代了密码，导致浏览器处于注销状态
	PasswordReset *bool `json:"password_reset,omitempty"`
	// User 包含由此操作建立的账号资料
	User *AccountUser `json:"user,omitempty"`
	// CSRFToken 携带用于受保护操作的浏览器令牌
	CSRFToken *string `json:"csrf_token,omitempty"`
	// PasswordChangeRequired 报告是否需要更改密码以完成登录
	PasswordChangeRequired *bool `json:"password_change_required,omitempty"`
	// MFARequired 表示是否必须核验额外的身份验证因素
	MFARequired *bool `json:"mfa_required,omitempty"`
	// ChallengeID 标识需要完成的验证质询
	ChallengeID *string `json:"challenge_id,omitempty"`
	// Session 描述当前浏览器的身份验证权限
	Session *SessionSummary `json:"session,omitempty"`
}

// String 返回省略字段值的类型描述
func (value LinkCompletionResult) String() string { return "api.LinkCompletionResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value LinkCompletionResult) GoString() string { return value.String() }

// CaptchaConfig 描述一个已配置的验证提供程序
type CaptchaConfig struct {
	// Provider 选择配置的人类验证提供程序
	Provider string `json:"provider"`
	// PublicKey 包含公共验证提供程序标识符
	PublicKey string `json:"public_key"`
}

// String 返回省略字段值的类型描述
func (value CaptchaConfig) String() string { return "api.CaptchaConfig" }

// GoString 返回省略字段值的 Go 格式表示
func (value CaptchaConfig) GoString() string { return value.String() }

// CaptchaProof 携带身份验证请求的验证凭证
type CaptchaProof struct {
	// Provider 选择配置的人类验证提供程序
	Provider string `json:"provider"`
	// Token 携带此操作的秘密凭证令牌
	Token *string `json:"token,omitempty"`
	// LotNumber 携带 GeeTest 质询标识符
	LotNumber *string `json:"lot_number,omitempty"`
	// CaptchaOutput 携带 GeeTest 验证结果
	CaptchaOutput *string `json:"captcha_output,omitempty"`
	// PassToken 携带 GeeTest 签名的验证令牌
	PassToken *string `json:"pass_token,omitempty"`
	// GenTime 记录 GeeTest 凭证生成时间
	GenTime *string `json:"gen_time,omitempty"`
}

// String 返回省略字段值的类型描述
func (value CaptchaProof) String() string { return "api.CaptchaProof" }

// GoString 返回省略字段值的 Go 格式表示
func (value CaptchaProof) GoString() string { return value.String() }

// PublicConfig 描述公共品牌和身份验证设置
type PublicConfig struct {
	// MessageDelivery 描述了可用的联系验证投递目的
	MessageDelivery *MessageDeliveryAvailability `json:"message_delivery,omitempty"`
	// AvatarUploadEnabled 报告已管理的头像上传是否可用
	AvatarUploadEnabled bool `json:"avatar_upload_enabled"`
	// Captcha 描述了配置好的人类验证质询
	Captcha *CaptchaConfig `json:"captcha"`
	// DefaultLocale 选择默认接口和消息语言
	DefaultLocale string `json:"default_locale"`
	// BrandLogoURL 查找主要实例标志
	BrandLogoURL string `json:"brand_logo_url"`
	// BrandLogoLightURL 查找适用于深色背景的实例徽标变体
	BrandLogoLightURL string `json:"brand_logo_light_url"`
	// BrandFaviconURL 查找浏览器标签页图标
	BrandFaviconURL string `json:"brand_favicon_url"`
	// BrandTagline 包含默认实例标语
	BrandTagline string `json:"brand_tagline"`
	// BrandName 包含默认实例的显示名称
	BrandName string `json:"brand_name"`
	// BrandNameI18n 将语言标签映射到已翻译的实例名称
	BrandNameI18n map[string]string `json:"brand_name_i18n"`
	// BrandTaglineI18n 将语言标签映射到已翻译的实例标签行
	BrandTaglineI18n map[string]string `json:"brand_tagline_i18n"`
	// TermsURL 查找服务条款
	TermsURL string `json:"terms_url"`
	// PrivacyURL 查找隐私政策
	PrivacyURL string `json:"privacy_url"`
	// PasswordMinLength 规定最低密码长度
	PasswordMinLength int64 `json:"password_min_length"`
	// Registration 控制新账号注册是否可用
	Registration bool `json:"registration"`
	// LoginPreference 有可用验证码渠道时，决定登录页首先显示的表单
	LoginPreference string `json:"login_preference"`
	// EmailEnabled 报告电子邮件身份验证是否可用
	EmailEnabled bool `json:"email_enabled"`
	// SMSEnabled 报告是否支持短信认证
	SMSEnabled bool `json:"sms_enabled"`
	// AccountURL 查找账号中心
	AccountURL string `json:"account_url"`
}

// String 返回省略字段值的类型描述
func (value PublicConfig) String() string { return "api.PublicConfig" }

// GoString 返回省略字段值的 Go 格式表示
func (value PublicConfig) GoString() string { return value.String() }

// AccountDeletionRequest 描述一个账号删除审查
type AccountDeletionRequest struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// UserUID 标识请求删除的账号
	UserUID string `json:"user_uid"`
	// Status 报告当前的交互或资源状态
	Status string `json:"status"`
	// RejectionReason 包含对被拒绝的删除请求的解释
	RejectionReason string `json:"rejection_reason"`
	// ReviewerUID 标识了审核删除请求的管理员
	ReviewerUID string `json:"reviewer_uid"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// ReviewedAt 记录删除请求的处理情况
	ReviewedAt *string `json:"reviewed_at"`
	// WithdrawnAt 撤销删除请求时记录
	WithdrawnAt *string `json:"withdrawn_at"`
}

// String 返回省略字段值的类型描述
func (value AccountDeletionRequest) String() string { return "api.AccountDeletionRequest" }

// GoString 返回省略字段值的 Go 格式表示
func (value AccountDeletionRequest) GoString() string { return value.String() }

// Application 描述已与账号提供方注册的应用程序
type Application struct {
	// Revision 标识保存的应用配置
	Revision int64 `json:"revision"`
	// Messaging 配置特定应用的投递路由和消息模板
	Messaging ApplicationMessaging `json:"messaging"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n map[string]string `json:"name_i18n"`
	// ApplicationType 选择应用平台和交互模型
	ApplicationType string `json:"application_type"`
	// Kind 选择应用身份验证类别
	Kind string `json:"kind"`
	// RedirectURIs 列出已注册的授权回调地址
	RedirectURIs []string `json:"redirect_uris"`
	// PostLogoutRedirectURIs 列出注销后已注册的回邮地址
	PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
	// AllowedScopes 列出应用可以请求的权限范围
	AllowedScopes []string `json:"allowed_scopes"`
	// Disabled 报告访问是否被禁用
	Disabled bool `json:"disabled"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// Description 包含默认应用描述
	Description string `json:"description"`
	// DescriptionI18n 将语言标签映射到翻译后的应用描述
	DescriptionI18n map[string]string `json:"description_i18n"`
	// Branding 配置应用外观和策略链接
	Branding ApplicationBranding `json:"branding"`
	// Dynamic 报告该应用是否使用了发现的元数据
	Dynamic bool `json:"dynamic"`
	// AllowDeviceAuthorization 控制应用程序是否可以使用设备授权
	AllowDeviceAuthorization bool `json:"allow_device_authorization"`
	// AllowImpersonation 控制应用程序是否可以接收支持访问权限
	AllowImpersonation bool `json:"allow_impersonation"`
	// FrontchannelLogoutURI 查找应用浏览器注销通知端点
	FrontchannelLogoutURI string `json:"frontchannel_logout_uri"`
	// FrontchannelLogoutSessionRequired 控制浏览器注销通知是否包含会话标识符
	FrontchannelLogoutSessionRequired bool `json:"frontchannel_logout_session_required"`
	// BackchannelLogoutURI 查找应用服务器注销通知端点
	BackchannelLogoutURI string `json:"backchannel_logout_uri"`
	// BackchannelLogoutSessionRequired 控制服务器注销通知是否包含会话标识符
	BackchannelLogoutSessionRequired bool `json:"backchannel_logout_session_required"`
	// AccessTokenSeconds 指定访问令牌的有效期，以秒为单位
	AccessTokenSeconds int64 `json:"access_token_seconds"`
	// IDTokenSeconds 指定身份令牌的有效期，单位为秒
	IDTokenSeconds int64 `json:"id_token_seconds"`
	// RefreshTokenDays 指定刷新令牌的有效期，单位为天数
	RefreshTokenDays int64 `json:"refresh_token_days"`
	// MaxSessionAgeSeconds 限制应用程序接受的身份验证的年龄
	MaxSessionAgeSeconds int64 `json:"max_session_age_seconds"`
	// AllowWithoutPKCE 控制对 PKCE 要求的允许应用例外
	AllowWithoutPKCE bool `json:"allow_without_pkce"`
	// RequireMFA 需要另一个验证因素才能进行应用认证
	RequireMFA bool `json:"require_mfa"`
}

// String 返回省略字段值的类型描述
func (value Application) String() string { return "api.Application" }

// GoString 返回省略字段值的 Go 格式表示
func (value Application) GoString() string { return value.String() }

// ApplicationSummary 描述已注册应用目录中的一个应用
type ApplicationSummary struct {
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// Kind 选择应用身份验证类别
	Kind string `json:"kind"`
	// RedirectURIs 列出已注册的授权回调地址
	RedirectURIs []string `json:"redirect_uris"`
	// Disabled 报告访问是否被禁用
	Disabled bool `json:"disabled"`
	// ApplicationType 选择应用平台和交互模型
	ApplicationType string `json:"application_type"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n map[string]string `json:"name_i18n"`
	// AllowImpersonation 控制应用程序是否可以接收支持访问权限
	AllowImpersonation bool `json:"allow_impersonation"`
	// AllowedScopes 列出应用可以请求的权限范围
	AllowedScopes []string `json:"allowed_scopes"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
}

// String 返回省略字段值的类型描述
func (value ApplicationSummary) String() string { return "api.ApplicationSummary" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationSummary) GoString() string { return value.String() }

// PlatformProvider 描述第三方平台是否配置用于委托式小程序授权
type PlatformProvider struct {
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// Configured 报告是否配置了有效的平台凭据
	Configured bool `json:"configured"`
	// ComponentAppID 标识委托的平台组件
	ComponentAppID string `json:"component_app_id"`
}

// String 返回省略字段值的类型描述
func (value PlatformProvider) String() string { return "api.PlatformProvider" }

// GoString 返回省略字段值的 Go 格式表示
func (value PlatformProvider) GoString() string { return value.String() }

// MiniProgramConnection 未使用凭据的平台连接
type MiniProgramConnection struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// AccessMode 选择拥有的凭据或委托的平台授权
	AccessMode string `json:"access_mode"`
	// Status 报告当前的交互或资源状态
	Status string `json:"status"`
	// AuthorityEpoch 标识当前连接权限版本
	AuthorityEpoch int64 `json:"authority_epoch"`
	// ComponentAppID 标识委托的平台组件
	ComponentAppID string `json:"component_app_id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// AuthorizedAt 当平台授权被接受时记录
	AuthorizedAt *string `json:"authorized_at"`
	// LastCheckedAt 记录最新的平台授权验证尝试
	LastCheckedAt *string `json:"last_checked_at"`
	// LastCheckResult 报告最新的平台授权验证结果
	LastCheckResult string `json:"last_check_result"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
}

// String 返回省略字段值的类型描述
func (value MiniProgramConnection) String() string { return "api.MiniProgramConnection" }

// GoString 返回省略字段值的 Go 格式表示
func (value MiniProgramConnection) GoString() string { return value.String() }

// MiniProgramConnectionPage 描述了已注册的小程序连接及其平台提供方的页面
type MiniProgramConnectionPage struct {
	// Items 包含请求页面上的连接信息
	Items []MiniProgramConnection `json:"items"`
	// Providers 列出平台适配器及其配置可用性
	Providers []PlatformProvider `json:"providers"`
	// Total 报告匹配连接的总数
	Total int64 `json:"total"`
	// Page 标识返回的页面，从一开始计数
	Page int64 `json:"page"`
	// PageSize 报告一个完整页面持有多少连接
	PageSize int64 `json:"page_size"`
}

// String 返回省略字段值的类型描述
func (value MiniProgramConnectionPage) String() string { return "api.MiniProgramConnectionPage" }

// GoString 返回省略字段值的 Go 格式表示
func (value MiniProgramConnectionPage) GoString() string { return value.String() }

// DirectMiniProgramInput 携带所属小程序的服务器端凭据
type DirectMiniProgramInput struct {
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// ConnectionID 标识现有的平台连接以进行更新
	ConnectionID *string `json:"connection_id,omitempty"`
	// AuthorityEpoch 标识当前连接权限版本
	AuthorityEpoch *int64 `json:"authority_epoch,omitempty"`
	// AppSecret 提供所拥有的微信应用密钥
	AppSecret *string `json:"app_secret,omitempty"`
	// PrivateKey 提供所拥有的支付宝应用签名密钥
	PrivateKey *string `json:"private_key,omitempty"`
	// PublicKey 提供可信的支付宝响应验证密钥
	PublicKey *string `json:"public_key,omitempty"`
}

// String 返回省略字段值的类型描述
func (value DirectMiniProgramInput) String() string { return "api.DirectMiniProgramInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value DirectMiniProgramInput) GoString() string { return value.String() }

// Page 描述了一页结果
type Page[T any] struct {
	// Items 包含此收集操作返回的记录
	Items []T `json:"items"`
	// Total 报告匹配记录的总数
	Total int64 `json:"total"`
	// Page 标识返回的页面，从一开始计数
	Page int64 `json:"page"`
	// PageSize 报告一整页包含多少条记录
	PageSize int64 `json:"page_size"`
}

// String 返回省略字段值的类型描述
func (value Page[T]) String() string { return "api.Page" }

// GoString 返回省略字段值的 Go 格式表示
func (value Page[T]) GoString() string { return value.String() }

// LogoutResult 结束浏览器会话的结果
type LogoutResult struct {
	// OK 报告写操作成功完成
	OK *bool `json:"ok,omitempty"`
	// LogoutURL 定位浏览器注销流程以继续
	LogoutURL *string `json:"logout_url,omitempty"`
}

// String 返回省略字段值的类型描述
func (value LogoutResult) String() string { return "api.LogoutResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value LogoutResult) GoString() string { return value.String() }

// JSONValue 表示可扩展的 JSON 值
type JSONValue = json.RawMessage

// MutationResult 成功的写操作
type MutationResult struct {
	// OK 报告写操作成功完成
	OK bool `json:"ok"`
}

// String 返回省略字段值的类型描述
func (value MutationResult) String() string { return "api.MutationResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value MutationResult) GoString() string { return value.String() }

// ReauthenticationResult 描述当前浏览器会话的重新身份验证
type ReauthenticationResult struct {
	// CSRFToken 为同一受众提供与替换会话绑定的 CSRF 令牌
	CSRFToken string `json:"csrf_token"`
	// OK 报告写操作成功完成
	OK bool `json:"ok"`
}

// String 返回省略字段值的类型描述
func (value ReauthenticationResult) String() string { return "api.ReauthenticationResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value ReauthenticationResult) GoString() string { return value.String() }

// QueuedResult 描述一个排队中的投递过程
type QueuedResult struct {
	// Queued 报告投递任务是否被排队
	Queued bool `json:"queued"`
}

// String 返回省略字段值的类型描述
func (value QueuedResult) String() string { return "api.QueuedResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value QueuedResult) GoString() string { return value.String() }

// ChallengeResult 标识一个验证质询
type ChallengeResult struct {
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
}

// String 返回省略字段值的类型描述
func (value ChallengeResult) String() string { return "api.ChallengeResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value ChallengeResult) GoString() string { return value.String() }

// ContactChallengeResult 标识一个确认质询以及接收该质询的联系人
type ContactChallengeResult struct {
	// Channel 指定接收代码的联系人类型
	Channel string `json:"channel"`
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
}

// String 返回省略字段值的类型描述
func (value ContactChallengeResult) String() string { return "api.ContactChallengeResult" }

// GoString 返回省略字段值的 Go 格式表示
func (value ContactChallengeResult) GoString() string { return value.String() }

// ReauthenticationInput 提供用于更新最新身份验证的凭据
type ReauthenticationInput struct {
	// Password 为拥有该账号的用户提供当前密码
	Password *string `json:"password,omitempty"`
	// Code 为已注册的账号提供第二因素代码
	Code *string `json:"code,omitempty"`
	// ChallengeID 标识发给无密码账号的质询信息
	ChallengeID *string `json:"challenge_id,omitempty"`
	// ContactCode 提供为联系质询而交付的代码
	ContactCode *string `json:"contact_code,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ReauthenticationInput) String() string { return "api.ReauthenticationInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ReauthenticationInput) GoString() string { return value.String() }

// ReauthenticationCodeInput 选择接收确认代码的联系人
type ReauthenticationCodeInput struct {
	// Channel 选择首选的联系方式
	Channel *string `json:"channel,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ReauthenticationCodeInput) String() string { return "api.ReauthenticationCodeInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ReauthenticationCodeInput) GoString() string { return value.String() }

// SessionSummary 描述浏览器会话的身份验证元数据
type SessionSummary struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Audience 标识由会话授予的浏览器权限
	Audience string `json:"audience"`
	// Method 描述了用于会话的身份验证方法
	Method string `json:"method"`
	// MFA 报告会话是否包含二次验证因素
	MFA bool `json:"mfa"`
	// AuthTime 记录身份验证凭证建立的时间
	AuthTime string `json:"auth_time"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
}

// String 返回省略字段值的类型描述
func (value SessionSummary) String() string { return "api.SessionSummary" }

// GoString 返回省略字段值的 Go 格式表示
func (value SessionSummary) GoString() string { return value.String() }

// SessionLocation 描述一个粗略的会话位置
type SessionLocation struct {
	// CountryCode 使用国家代码识别粗略的会话国家
	CountryCode string `json:"country_code"`
	// Names 将语言标签映射到翻译后的地点名称
	Names map[string]string `json:"names"`
}

// String 返回省略字段值的类型描述
func (value SessionLocation) String() string { return "api.SessionLocation" }

// GoString 返回省略字段值的 Go 格式表示
func (value SessionLocation) GoString() string { return value.String() }

// AccountSession 描述了账号中心中列出的会话
type AccountSession struct {
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// IP 记录可信客户端网络地址
	IP string `json:"ip"`
	// UserAgent 记录客户端软件标识
	UserAgent string `json:"user_agent"`
	// Location 包含为会话推断出的粗略位置
	Location *SessionLocation `json:"location"`
	// Current 报告这是否是调用者的当前会话
	Current bool `json:"current"`
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Audience 标识由会话授予的浏览器权限
	Audience string `json:"audience"`
	// Method 描述了用于会话的身份验证方法
	Method string `json:"method"`
	// MFA 报告会话是否包含二次验证因素
	MFA bool `json:"mfa"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
}

// String 返回省略字段值的类型描述
func (value AccountSession) String() string { return "api.AccountSession" }

// GoString 返回省略字段值的 Go 格式表示
func (value AccountSession) GoString() string { return value.String() }

// AdminSession 管理员列出的会话
type AdminSession struct {
	// AuthTime 记录身份验证凭证建立的时间
	AuthTime string `json:"auth_time"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Audience 标识由会话授予的浏览器权限
	Audience string `json:"audience"`
	// Method 描述了用于会话的身份验证方法
	Method string `json:"method"`
	// MFA 报告会话是否包含二次验证因素
	MFA bool `json:"mfa"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// IP 记录可信客户端网络地址
	IP string `json:"ip"`
	// UserAgent 记录客户端软件标识
	UserAgent string `json:"user_agent"`
	// Location 包含为会话推断出的粗略位置
	Location *SessionLocation `json:"location"`
}

// String 返回省略字段值的类型描述
func (value AdminSession) String() string { return "api.AdminSession" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminSession) GoString() string { return value.String() }

// Passkey 描述了一个没有凭据材料的注册通行密钥
type Passkey struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
}

// String 返回省略字段值的类型描述
func (value Passkey) String() string { return "api.Passkey" }

// GoString 返回省略字段值的 Go 格式表示
func (value Passkey) GoString() string { return value.String() }

// PasskeyJSON 携带 JSON WebAuthn 选项或序列化后的凭据
type PasskeyJSON map[string]JSONValue

// String 返回省略字段值的类型描述
func (value PasskeyJSON) String() string { return "api.PasskeyJSON" }

// GoString 返回省略字段值的 Go 格式表示
func (value PasskeyJSON) GoString() string { return value.String() }

// PasskeyChallenge 描述服务器返回的 WebAuthn 质询信息
type PasskeyChallenge struct {
	// PublicKey 保存浏览器直接读取的 WebAuthn 选项，内部字段采用协议规定的名称
	PublicKey PasskeyJSON `json:"public_key"`
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
}

// String 返回省略字段值的类型描述
func (value PasskeyChallenge) String() string { return "api.PasskeyChallenge" }

// GoString 返回省略字段值的 Go 格式表示
func (value PasskeyChallenge) GoString() string { return value.String() }

// AccountApplication 描述一个被授权的应用
type AccountApplication struct {
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n map[string]string `json:"name_i18n"`
	// Scopes 列出请求或授予的授权作用域
	Scopes []string `json:"scopes"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// Protocol 标识应用授权协议
	Protocol string `json:"protocol"`
}

// String 返回省略字段值的类型描述
func (value AccountApplication) String() string { return "api.AccountApplication" }

// GoString 返回省略字段值的 Go 格式表示
func (value AccountApplication) GoString() string { return value.String() }

// PlatformIdentity 描述了一个未指定主体的链接平台身份
type PlatformIdentity struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// SubjectKind 标识平台主体格式，但不暴露其值
	SubjectKind string `json:"subject_kind"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
}

// String 返回省略字段值的类型描述
func (value PlatformIdentity) String() string { return "api.PlatformIdentity" }

// GoString 返回省略字段值的 Go 格式表示
func (value PlatformIdentity) GoString() string { return value.String() }

// ApplicationBranding 描述应用品牌化
type ApplicationBranding struct {
	// DisplayName 包含界面中显示的名称
	DisplayName string `json:"display_name"`
	// DisplayNameI18n 将语言标签映射到已翻译的品牌名称
	DisplayNameI18n map[string]string `json:"display_name_i18n"`
	// LogoURL 定位应用标志
	LogoURL string `json:"logo_url"`
	// DarkLogoURL 查找适用于深色背景的应用程序徽标变体
	DarkLogoURL string `json:"dark_logo_url"`
	// TermsURL 查找服务条款
	TermsURL string `json:"terms_url"`
	// PrivacyURL 查找隐私政策
	PrivacyURL string `json:"privacy_url"`
}

// String 返回省略字段值的类型描述
func (value ApplicationBranding) String() string { return "api.ApplicationBranding" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationBranding) GoString() string { return value.String() }

// ApplicationInput 在创建应用时提供设置
type ApplicationInput struct {
	// MiniProgram 创建应用程序的加密小程序凭据，包括注册信息
	MiniProgram *ApplicationInputMiniProgram `json:"mini_program,omitempty"`
	// Messaging 配置特定应用的投递路由和消息模板
	Messaging *ApplicationMessagingInput `json:"messaging,omitempty"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// Kind 选择应用身份验证类别
	Kind string `json:"kind"`
	// RedirectURIs 列出已注册的授权回调地址
	RedirectURIs []string `json:"redirect_uris"`
	// PostLogoutRedirectURIs 列出注销后已注册的回邮地址
	PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
	// Disabled 报告访问是否被禁用
	Disabled bool `json:"disabled"`
	// ApplicationType 选择应用平台和交互模型
	ApplicationType *string `json:"application_type,omitempty"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n *map[string]string `json:"name_i18n,omitempty"`
	// Description 包含默认应用描述
	Description *string `json:"description,omitempty"`
	// DescriptionI18n 将语言标签映射到翻译后的应用描述
	DescriptionI18n *map[string]string `json:"description_i18n,omitempty"`
	// Branding 配置应用外观和策略链接
	Branding *ApplicationBranding `json:"branding,omitempty"`
	// AllowDeviceAuthorization 控制应用程序是否可以使用设备授权
	AllowDeviceAuthorization *bool `json:"allow_device_authorization,omitempty"`
	// AllowImpersonation 控制应用程序是否可以接收支持访问权限
	AllowImpersonation *bool `json:"allow_impersonation,omitempty"`
	// FrontchannelLogoutURI 查找应用浏览器注销通知端点
	FrontchannelLogoutURI *string `json:"frontchannel_logout_uri,omitempty"`
	// FrontchannelLogoutSessionRequired 控制浏览器注销通知是否包含会话标识符
	FrontchannelLogoutSessionRequired *bool `json:"frontchannel_logout_session_required,omitempty"`
	// BackchannelLogoutURI 查找应用服务器注销通知端点
	BackchannelLogoutURI *string `json:"backchannel_logout_uri,omitempty"`
	// BackchannelLogoutSessionRequired 控制服务器注销通知是否包含会话标识符
	BackchannelLogoutSessionRequired *bool `json:"backchannel_logout_session_required,omitempty"`
	// AccessTokenSeconds 指定访问令牌的有效期，以秒为单位
	AccessTokenSeconds *int64 `json:"access_token_seconds,omitempty"`
	// IDTokenSeconds 指定身份令牌的有效期，单位为秒
	IDTokenSeconds *int64 `json:"id_token_seconds,omitempty"`
	// RefreshTokenDays 指定刷新令牌的有效期，单位为天数
	RefreshTokenDays *int64 `json:"refresh_token_days,omitempty"`
	// MaxSessionAgeSeconds 限制应用程序接受的身份验证的年龄
	MaxSessionAgeSeconds *int64 `json:"max_session_age_seconds,omitempty"`
	// AllowWithoutPKCE 控制对 PKCE 要求的允许应用例外
	AllowWithoutPKCE *bool `json:"allow_without_pkce,omitempty"`
	// RequireMFA 需要另一个验证因素才能进行应用认证
	RequireMFA *bool `json:"require_mfa,omitempty"`
	// AllowedScopes 列出应用可以请求的权限范围
	AllowedScopes *[]string `json:"allowed_scopes,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ApplicationInput) String() string { return "api.ApplicationInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationInput) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value ApplicationInput) MarshalJSON() ([]byte, error) {
	type plain ApplicationInput
	encoded := plain(value)

	if encoded.RedirectURIs == nil {
		encoded.RedirectURIs = []string{}
	}

	if encoded.PostLogoutRedirectURIs == nil {
		encoded.PostLogoutRedirectURIs = []string{}
	}

	return json.Marshal(encoded)
}

// ApplicationInputMiniProgram 描述 ApplicationInput 的 mini_program 字段值
type ApplicationInputMiniProgram struct {
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// AppSecret 提供所拥有的微信应用密钥
	AppSecret *string `json:"app_secret,omitempty"`
	// PrivateKey 提供所拥有的支付宝应用签名密钥
	PrivateKey *string `json:"private_key,omitempty"`
	// PublicKey 提供可信的支付宝响应验证密钥
	PublicKey *string `json:"public_key,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ApplicationInputMiniProgram) String() string { return "api.ApplicationInputMiniProgram" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationInputMiniProgram) GoString() string { return value.String() }

// AdminUser 描述管理员用户的摘要信息
type AdminUser struct {
	// LastSignInAt 记录最新的成功账号登录信息
	LastSignInAt *string `json:"last_sign_in_at"`
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
	// MustChangePassword 在普通账号访问前需要更改密码
	MustChangePassword bool `json:"must_change_password"`
	// RegistrationClientID 通过注册该账号的应用程序来识别它
	RegistrationClientID string `json:"registration_client_id"`
	// Username 包含可选的账号登录名称
	Username *string `json:"username"`
	// Profile 包含公共自定义个人资料字段
	Profile map[string]json.RawMessage `json:"profile"`
	// UID 使用其公共标识符来识别账号
	UID string `json:"uid"`
	// Email 包含账号电子邮件地址
	Email *string `json:"email"`
	// Phone 包含账号电话号码
	Phone *string `json:"phone"`
	// AvatarURL 查找账号头像图片
	AvatarURL string `json:"avatar_url"`
	// DisplayName 包含界面中显示的名称
	DisplayName string `json:"display_name"`
	// Disabled 报告访问是否被禁用
	Disabled bool `json:"disabled"`
	// Admin 报告该账号是否拥有管理员权限
	Admin bool `json:"admin"`
	// TOTPEnabled 报告是否注册了基于时间的第二因素
	TOTPEnabled bool `json:"totp_enabled"`
	// HasPassword 是否账号有永久密码
	HasPassword bool `json:"has_password"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
}

// String 返回省略字段值的类型描述
func (value AdminUser) String() string { return "api.AdminUser" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminUser) GoString() string { return value.String() }

// AdminInvitation 描述一个对管理员可见的活跃账号邀请
type AdminInvitation struct {
	// ID 标识用于撤销的邀请
	ID string `json:"id"`
	// Email 包含受邀的电子邮件地址
	Email string `json:"email"`
	// DisplayName 包含为受邀账号提议的显示名称
	DisplayName string `json:"display_name"`
	// IssuedBy 标识创建邀请的管理员或机器凭据
	IssuedBy string `json:"issued_by"`
	// CreatedAt 记录邀请创建的时间
	CreatedAt string `json:"created_at"`
	// ExpiresAt 指定邀请何时到期
	ExpiresAt string `json:"expires_at"`
}

// String 返回省略字段值的类型描述
func (value AdminInvitation) String() string { return "api.AdminInvitation" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminInvitation) GoString() string { return value.String() }

// AdminUserInput 为管理员用户变更提供字段
type AdminUserInput struct {
	// Username 包含可选的账号登录名称
	Username *string `json:"username,omitempty"`
	// Profile 包含公共自定义个人资料字段
	Profile *map[string]JSONValue `json:"profile,omitempty"`
	// Email 包含账号电子邮件地址
	Email *string `json:"email,omitempty"`
	// Phone 包含账号电话号码
	Phone *string `json:"phone,omitempty"`
	// DisplayName 包含界面中显示的名称
	DisplayName *string `json:"display_name,omitempty"`
	// AvatarURL 查找账号头像图片
	AvatarURL *string `json:"avatar_url,omitempty"`
	// CustomData 包含管理员管理的私人账号数据
	CustomData *map[string]JSONValue `json:"custom_data,omitempty"`
	// Disabled 报告访问是否被禁用
	Disabled *bool `json:"disabled,omitempty"`
	// Admin 报告该账号是否拥有管理员权限
	Admin *bool `json:"admin,omitempty"`
	// ExpectedUpdatedAt 提供最后一次观察到的更新时间，用于并发变更检测
	ExpectedUpdatedAt *string `json:"expected_updated_at,omitempty"`
	// ContactsVerified 确认管理员已验证提供的联系信息
	ContactsVerified *bool `json:"contacts_verified,omitempty"`
}

// String 返回省略字段值的类型描述
func (value AdminUserInput) String() string { return "api.AdminUserInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminUserInput) GoString() string { return value.String() }

// AdminUserDetail 描述了用户的管理员个人资料及相关各项资源数量
type AdminUserDetail struct {
	// User 包含由此操作建立的账号资料
	User AdminUser `json:"user"`
	// CustomData 包含管理员管理的私人账号数据
	CustomData map[string]JSONValue `json:"custom_data"`
	// HasPassword 报告账号是否拥有密码凭据
	HasPassword bool `json:"has_password"`
	// TemporaryPasswordExpiresAt 记录临时密码访问到期的时间
	TemporaryPasswordExpiresAt *string `json:"temporary_password_expires_at"`
	// TOTPPausedUntil 记录临时第二因素暂停结束的时间
	TOTPPausedUntil *string `json:"totp_paused_until"`
	// Passkeys 列出已注册的没有私有凭据材料的通行密钥
	Passkeys []Passkey `json:"passkeys"`
	// RecoveryCodesRemaining 报告未使用的恢复代码数量
	RecoveryCodesRemaining int64 `json:"recovery_codes_remaining"`
	// SessionCount 统计账号的活跃登录会话数量
	SessionCount int64 `json:"session_count"`
	// AppCount 统计账号的授权应用数量
	AppCount int64 `json:"app_count"`
}

// String 返回省略字段值的类型描述
func (value AdminUserDetail) String() string { return "api.AdminUserDetail" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminUserDetail) GoString() string { return value.String() }

// PersonalToken 描述个人访问令牌的元数据
type PersonalToken struct {
	// Usable 报告当前个人访问令牌是否可以使用
	Usable bool `json:"usable"`
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// LastUsedAt 记录最新的凭据使用情况
	LastUsedAt *string `json:"last_used_at"`
	// RotatedAt 记录最新的凭据轮换
	RotatedAt *string `json:"rotated_at"`
	// RevokedAt 权限被撤销的记录
	RevokedAt *string `json:"revoked_at"`
}

// String 返回省略字段值的类型描述
func (value PersonalToken) String() string { return "api.PersonalToken" }

// GoString 返回省略字段值的 Go 格式表示
func (value PersonalToken) GoString() string { return value.String() }

// ManagementCredential 描述凭据管理元数据
type ManagementCredential struct {
	// ClientID 标识用于客户端身份验证的管理凭据
	ClientID string `json:"client_id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// Revision 标识当前资源版本
	Revision int64 `json:"revision"`
	// CreatedBy 标识创建管理凭据的管理员
	CreatedBy string `json:"created_by"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// LastUsedAt 记录最新的凭据使用情况
	LastUsedAt *string `json:"last_used_at"`
	// RotatedAt 记录最新的凭据轮换
	RotatedAt *string `json:"rotated_at"`
	// RevokedAt 权限被撤销的记录
	RevokedAt *string `json:"revoked_at"`
}

// String 返回省略字段值的类型描述
func (value ManagementCredential) String() string { return "api.ManagementCredential" }

// GoString 返回省略字段值的 Go 格式表示
func (value ManagementCredential) GoString() string { return value.String() }

// AuditRecord 描述一个审计记录
type AuditRecord struct {
	// ID 在其资源集合中识别记录
	ID int64 `json:"id"`
	// Actor 标识执行该操作的用户或服务
	Actor string `json:"actor"`
	// Target 标识受审计操作影响的资源
	Target string `json:"target"`
	// Event 标识被审计的操作
	Event string `json:"event"`
	// IP 记录可信客户端网络地址
	IP string `json:"ip"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// Outcome 报告被审计操作是否成功
	Outcome string `json:"outcome"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// RequestID 标识相关的请求或交互
	RequestID string `json:"request_id"`
	// UserAgent 记录客户端软件标识
	UserAgent string `json:"user_agent"`
	// Details 包含安全的结构化审计上下文
	Details map[string]JSONValue `json:"details"`
}

// String 返回省略字段值的类型描述
func (value AuditRecord) String() string { return "api.AuditRecord" }

// GoString 返回省略字段值的 Go 格式表示
func (value AuditRecord) GoString() string { return value.String() }

// AuditEvent 描述了管理员的一个已记录审计事件
type AuditEvent struct {
	// Event 标识被审计的操作
	Event string `json:"event"`
	// Label 在界面语言中命名被审计的操作
	Label string `json:"label"`
	// Target 将事件记录的对象命名为所记录资源的类型
	Target string `json:"target"`
	// FailureOnly 仅对被拒绝的请求记录该事件
	FailureOnly bool `json:"failure_only"`
}

// String 返回省略字段值的类型描述
func (value AuditEvent) String() string { return "api.AuditEvent" }

// GoString 返回省略字段值的 Go 格式表示
func (value AuditEvent) GoString() string { return value.String() }

// AuditEventGroup 描述了审计事件目录的一个标题
type AuditEventGroup struct {
	// ID 标识一组相关的审计事件
	ID string `json:"id"`
	// Label 在界面语言中命名该组
	Label string `json:"label"`
	// Events 列出该组的审计事件
	Events []AuditEvent `json:"events"`
}

// String 返回省略字段值的类型描述
func (value AuditEventGroup) String() string { return "api.AuditEventGroup" }

// GoString 返回省略字段值的 Go 格式表示
func (value AuditEventGroup) GoString() string { return value.String() }

// ConnectorField 描述连接器可编辑的字段
type ConnectorField struct {
	// Key 标识连接器配置字段
	Key string `json:"key"`
	// Label 提供界面上显示的连接器选项名称
	Label string `json:"label"`
	// Type 选择配置字段值格式
	Type string `json:"type"`
	// Required 是否配置字段是必填项
	Required bool `json:"required"`
	// Options 列出允许的配置字段选项
	Options *[]string `json:"options,omitempty"`
	// Destination 标记一个设置，用于选择存储凭据的发送位置
	Destination *bool `json:"destination,omitempty"`
	// Transmitted 标记要发送到目的地的凭据，在发生变化时需要重新输入
	Transmitted *bool `json:"transmitted,omitempty"`
	// Default 为新的连接器提供值
	Default *JSONValue `json:"default,omitempty"`
	// Minimum 提供最小可接受的数字
	Minimum *int64 `json:"minimum,omitempty"`
	// Maximum 提供最大公认数值
	Maximum *int64 `json:"maximum,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ConnectorField) String() string { return "api.ConnectorField" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConnectorField) GoString() string { return value.String() }

// ConnectorDriver 描述一个可用的连接器驱动程序
type ConnectorDriver struct {
	// Kind 选择连接器驱动程序实现
	Kind string `json:"kind"`
	// Capability 标识连接器提供的服务能力
	Capability string `json:"capability"`
	// Label 提供界面上显示的连接器选项名称
	Label string `json:"label"`
	// Fields 描述了驱动程序的可编辑配置字段
	Fields []ConnectorField `json:"fields"`
}

// String 返回省略字段值的类型描述
func (value ConnectorDriver) String() string { return "api.ConnectorDriver" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConnectorDriver) GoString() string { return value.String() }

// Connector 描述没有秘密值的公共连接器设置
type Connector struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Kind 选择连接器驱动程序实现
	Kind string `json:"kind"`
	// Capability 标识连接器提供的服务能力
	Capability string `json:"capability"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// Configuration 包含非秘密的连接器设置
	Configuration map[string]JSONValue `json:"configuration"`
	// Enabled 控制连接器是否可以处理请求
	Enabled bool `json:"enabled"`
	// Revision 标识当前资源版本
	Revision int64 `json:"revision"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
	// ConfiguredSecrets 列出已存储值的秘密字段名称
	ConfiguredSecrets []string `json:"configured_secrets"`
	// CredentialsUnavailable 报告存储的无法解密且必须重新输入的凭据
	CredentialsUnavailable *bool `json:"credentials_unavailable,omitempty"`
}

// String 返回省略字段值的类型描述
func (value Connector) String() string { return "api.Connector" }

// GoString 返回省略字段值的 Go 格式表示
func (value Connector) GoString() string { return value.String() }

// ConnectorInput 提供连接器设置和只读凭据
type ConnectorInput struct {
	// Kind 选择连接器驱动程序实现
	Kind string `json:"kind"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// Enabled 控制连接器是否可以处理请求
	Enabled bool `json:"enabled"`
	// Revision 标识当前资源版本
	Revision int64 `json:"revision"`
	// Configuration 包含非秘密的连接器设置
	Configuration map[string]JSONValue `json:"configuration"`
	// Secrets 提供仅写入的连接器凭据
	Secrets map[string]string `json:"secrets"`
}

// String 返回省略字段值的类型描述
func (value ConnectorInput) String() string { return "api.ConnectorInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConnectorInput) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value ConnectorInput) MarshalJSON() ([]byte, error) {
	type plain ConnectorInput
	encoded := plain(value)

	if encoded.Configuration == nil {
		encoded.Configuration = map[string]JSONValue{}
	}

	if encoded.Secrets == nil {
		encoded.Secrets = map[string]string{}
	}

	return json.Marshal(encoded)
}

// ConnectorCatalogue 描述一个连接器或平台页面，包括驱动程序和分类数量
type ConnectorCatalogue struct {
	// Items 包含此收集操作返回的记录
	Items []Connector `json:"items"`
	// Total 统计每页中匹配的连接器数量
	Total int64 `json:"total"`
	// Page 标识返回的页面
	Page int64 `json:"page"`
	// PageSize 每页最多显示的行数
	PageSize int64 `json:"page_size"`
	// Drivers 列出可用的连接器实现
	Drivers []ConnectorDriver `json:"drivers"`
	// CapabilityCounts 在类别过滤器之前，按能力统计匹配的连接器数量
	CapabilityCounts map[string]int64 `json:"capability_counts"`
}

// String 返回省略字段值的类型描述
func (value ConnectorCatalogue) String() string { return "api.ConnectorCatalogue" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConnectorCatalogue) GoString() string { return value.String() }

// Delivery 描述一种不包含载荷的通知投递方式
type Delivery struct {
	// ID 在其资源集合中识别记录
	ID int64 `json:"id"`
	// Kind 标识通知投递类别
	Kind string `json:"kind"`
	// Purpose 区分验证码的实际用途和管理员测试
	Purpose *string `json:"purpose,omitempty"`
	// EndpointID 标识通知的投递目的地
	EndpointID *string `json:"endpoint_id"`
	// EventID 标识正在通知的事件
	EventID string `json:"event_id"`
	// Attempts 统计已经进行的投递尝试次数
	Attempts int64 `json:"attempts"`
	// State 报告通知的投递状态
	State string `json:"state"`
	// LastStatus 记录最新的接收者 HTTP 状态
	LastStatus int64 `json:"last_status"`
	// LastResult 描述最新的投递结果，不包括其载荷
	LastResult string `json:"last_result"`
	// NextAttemptAt 记录下一次投递尝试何时变得可行
	NextAttemptAt string `json:"next_attempt_at"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
}

// String 返回省略字段值的类型描述
func (value Delivery) String() string { return "api.Delivery" }

// GoString 返回省略字段值的 Go 格式表示
func (value Delivery) GoString() string { return value.String() }

// ApplicationLogoutDelivery 描述了一个应用注销投递，该投递没有目标、身份或载荷
type ApplicationLogoutDelivery struct {
	// ID 在其资源集合中识别记录
	ID int64 `json:"id"`
	// State 报告通知的投递状态
	State string `json:"state"`
	// Attempts 统计已经进行的投递尝试次数
	Attempts int64 `json:"attempts"`
	// LastResult 描述最新的投递结果，不包括其载荷
	LastResult string `json:"last_result"`
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
	// NextAttemptAt 记录下一次投递尝试何时变得可行
	NextAttemptAt string `json:"next_attempt_at"`
}

// String 返回省略字段值的类型描述
func (value ApplicationLogoutDelivery) String() string { return "api.ApplicationLogoutDelivery" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationLogoutDelivery) GoString() string { return value.String() }

// MailTemplate 描述了一个翻译后的电子邮件模板
type MailTemplate struct {
	// Subject 包含翻译后的电子邮件主题模板
	Subject string `json:"subject"`
	// Body 包含翻译后的电子邮件正文模板
	Body string `json:"body"`
	// Html 供支持富文本的邮件客户端显示的可选 HTML 正文
	Html *string `json:"html,omitempty"`
}

// String 返回省略字段值的类型描述
func (value MailTemplate) String() string { return "api.MailTemplate" }

// GoString 返回省略字段值的 Go 格式表示
func (value MailTemplate) GoString() string { return value.String() }

// MailTemplateInput 写入模板时，填写 HTML 即可省略纯文本正文
type MailTemplateInput struct {
	// Subject 包含翻译后的电子邮件主题模板
	Subject string `json:"subject"`
	// Body 包含翻译后的电子邮件正文模板
	Body *string `json:"body,omitempty"`
	// Html 供支持富文本的邮件客户端显示的可选 HTML 正文
	Html *string `json:"html,omitempty"`
}

// String 返回省略字段值的类型描述
func (value MailTemplateInput) String() string { return "api.MailTemplateInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value MailTemplateInput) GoString() string { return value.String() }

// SMSTemplate 描述了一个已批准的短信模板
type SMSTemplate struct {
	// TemplateID 标识已批准的短信提供方模板
	TemplateID string `json:"template_id"`
	// SignName 包含批准的短信发送方签名
	SignName string `json:"sign_name"`
	// Parameters 将短信提供方的参数映射到模板值
	Parameters map[string]string `json:"parameters"`
	// ParameterOrder 指定位置短信提供商的参数序列
	ParameterOrder []string `json:"parameter_order"`
}

// String 返回省略字段值的类型描述
func (value SMSTemplate) String() string { return "api.SMSTemplate" }

// GoString 返回省略字段值的 Go 格式表示
func (value SMSTemplate) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value SMSTemplate) MarshalJSON() ([]byte, error) {
	type plain SMSTemplate
	encoded := plain(value)

	if encoded.Parameters == nil {
		encoded.Parameters = map[string]string{}
	}

	return json.Marshal(encoded)
}

// InstanceSettings 描述可编辑的实例设置
type InstanceSettings struct {
	// Revision 标识当前资源版本
	Revision int64 `json:"revision"`
	// MessageRoutes 为连接器分配用于投递的联络人用途
	MessageRoutes MessageRoutes `json:"message_routes"`
	// MessagePriority 为未指定发送方的投递用途分别排列邮件和短信连接器
	MessagePriority MessagePriority `json:"message_priority"`
	// ClientIDMetadataEnabled 通过 HTTPS 客户端元数据实现应用发现
	ClientIDMetadataEnabled bool `json:"client_id_metadata_enabled"`
	// DeviceAuthorizationEnabled 启用设备授权流程
	DeviceAuthorizationEnabled bool `json:"device_authorization_enabled"`
	// SecurityNotificationsSMS 通过短信实现安全通知的投递
	SecurityNotificationsSMS bool `json:"security_notifications_sms"`
	// SMSTemplates 将消息目的和语言映射到批准的短信模板
	SMSTemplates map[string]map[string]SMSTemplate `json:"sms_templates"`
	// DefaultLocale 选择默认接口和消息语言
	DefaultLocale string `json:"default_locale"`
	// CodeMailTemplates 将语言映射到翻译后的验证电子邮件模板
	CodeMailTemplates map[string]MailTemplate `json:"code_mail_templates"`
	// BrandNameI18n 将语言标签映射到已翻译的实例名称
	BrandNameI18n map[string]string `json:"brand_name_i18n"`
	// BrandTaglineI18n 将语言标签映射到已翻译的实例标签行
	BrandTaglineI18n map[string]string `json:"brand_tagline_i18n"`
	// SecurityNotifications 通过电子邮件实现安全通知的投递
	SecurityNotifications bool `json:"security_notifications"`
	// MinLength 规定最低密码长度
	MinLength int64 `json:"min_length"`
	// MinClasses 指定密码字符类的最小数量
	MinClasses int64 `json:"min_classes"`
	// RejectRepeated 拒绝由重复字符组成的密码
	RejectRepeated bool `json:"reject_repeated"`
	// RejectUserInfo 拒绝包含账号信息的密码
	RejectUserInfo bool `json:"reject_user_info"`
	// BreachCheck 检查提议的密码是否与漏洞服务相符
	BreachCheck bool `json:"breach_check"`
	// BlockWords 列出密码中禁止使用的单词
	BlockWords []string `json:"block_words"`
	// PasswordMaxAgeDays 限制密码使用期限，在需要更换密码之前进行提醒
	PasswordMaxAgeDays int64 `json:"password_max_age_days"`
	// LockoutAttempts 指定密码锁定失败的尝试阈值
	LockoutAttempts int64 `json:"lockout_attempts"`
	// LockoutWindowMinutes 指定计算失败密码尝试次数的窗口
	LockoutWindowMinutes int64 `json:"lockout_window_minutes"`
	// LockoutMinutes 指定密码锁定时长，单位分钟
	LockoutMinutes int64 `json:"lockout_minutes"`
	// AllowedEmailDomains 在限制功能启用时，列出允许的电子邮件域名
	AllowedEmailDomains []string `json:"allowed_email_domains"`
	// BlockedEmailDomains 列出被注册策略拒绝的电子邮件域名
	BlockedEmailDomains []string `json:"blocked_email_domains"`
	// Registration 控制新账号注册是否可用
	Registration bool `json:"registration"`
	// LoginPreference 有可用验证码渠道时，决定登录页首先显示的表单
	LoginPreference string `json:"login_preference"`
	// AccountSessionMinutes 设置新生成的账号浏览器会话的时长（单位：分钟）
	AccountSessionMinutes int64 `json:"account_session_minutes"`
	// AdminSessionMinutes 设置新颁发的管理员浏览器会话的寿命（以分钟为单位）
	AdminSessionMinutes int64 `json:"admin_session_minutes"`
	// RetentionBatch 限制在定时清理过程中每条语句可删除的行数
	RetentionBatch int64 `json:"retention_batch"`
	// BrandLogoURL 查找主要实例标志
	BrandLogoURL string `json:"brand_logo_url"`
	// BrandLogoLightURL 查找适用于深色背景的实例徽标变体
	BrandLogoLightURL string `json:"brand_logo_light_url"`
	// BrandFaviconURL 查找浏览器标签页图标
	BrandFaviconURL string `json:"brand_favicon_url"`
	// BrandTagline 包含默认实例标语
	BrandTagline string `json:"brand_tagline"`
	// BrandName 包含默认实例的显示名称
	BrandName string `json:"brand_name"`
	// TermsURL 查找服务条款
	TermsURL string `json:"terms_url"`
	// PrivacyURL 查找隐私政策
	PrivacyURL string `json:"privacy_url"`
}

// String 返回省略字段值的类型描述
func (value InstanceSettings) String() string { return "api.InstanceSettings" }

// GoString 返回省略字段值的 Go 格式表示
func (value InstanceSettings) GoString() string { return value.String() }

// UserMetric 描述用户活动指标及其变化
type UserMetric struct {
	// Count 报告该指标所代表的用户数量
	Count int64 `json:"count"`
	// Delta 报告与比较期间的变化
	Delta int64 `json:"delta"`
}

// String 返回省略字段值的类型描述
func (value UserMetric) String() string { return "api.UserMetric" }

// GoString 返回省略字段值的 Go 格式表示
func (value UserMetric) GoString() string { return value.String() }

// AdminStatistics 描述管理员仪表板统计信息
type AdminStatistics struct {
	// Users 报告总账号数量
	Users int64 `json:"users"`
	// Clients 报告已注册的应用程序总数
	Clients int64 `json:"clients"`
	// Sessions 报告当前活跃的会话总数
	Sessions int64 `json:"sessions"`
	// Overview 包含选定的活动时间段及其用户指标
	Overview AdminStatisticsOverview `json:"overview"`
}

// String 返回省略字段值的类型描述
func (value AdminStatistics) String() string { return "api.AdminStatistics" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminStatistics) GoString() string { return value.String() }

// AdminStatisticsOverview 描述 AdminStatistics 的 overview 字段值
type AdminStatisticsOverview struct {
	// Date 标识选定的报告日期
	Date string `json:"date"`
	// MinDate 确定最早的可用报告日期
	MinDate string `json:"min_date"`
	// MaxDate 标识最新的可用报告日期
	MaxDate string `json:"max_date"`
	// NewDay 报告选定日期的新账号及对比变化
	NewDay UserMetric `json:"new_day"`
	// NewWeek 报告选定周的新账号及对比变化
	NewWeek UserMetric `json:"new_week"`
	// DAU 每日活跃账号报告及对比变化
	DAU UserMetric `json:"dau"`
	// WAU 每周报告活跃账号数量及对比变化
	WAU UserMetric `json:"wau"`
	// MAU 每月报告活跃账号数量及对比变化
	MAU UserMetric `json:"mau"`
	// Curve 包含选定期间的日常活动系列
	Curve []AdminStatisticsOverviewCurveItem `json:"curve"`
}

// String 返回省略字段值的类型描述
func (value AdminStatisticsOverview) String() string { return "api.AdminStatisticsOverview" }

// GoString 返回省略字段值的 Go 格式表示
func (value AdminStatisticsOverview) GoString() string { return value.String() }

// AdminStatisticsOverviewCurveItem 描述 AdminStatisticsOverview 的 curve 字段值 中的一项
type AdminStatisticsOverviewCurveItem struct {
	// Date 标识选定的报告日期
	Date string `json:"date"`
	// Count 报告该指标所代表的用户数量
	Count int64 `json:"count"`
}

// String 返回省略字段值的类型描述
func (value AdminStatisticsOverviewCurveItem) String() string {
	return "api.AdminStatisticsOverviewCurveItem"
}

// GoString 返回省略字段值的 Go 格式表示
func (value AdminStatisticsOverviewCurveItem) GoString() string { return value.String() }

// ConsentInteraction 描述应用授权同意的交互过程
type ConsentInteraction struct {
	// LoginHint 为绑定的浏览器请求建议一个可编辑的登录标识符
	LoginHint *string `json:"login_hint,omitempty"`
	// MessageDelivery 描述了可用的联系验证投递目的
	MessageDelivery *MessageDeliveryAvailability `json:"message_delivery,omitempty"`
	// Client 描述了请求授权同意的应用
	Client ConsentInteractionClient `json:"client"`
	// Scopes 列出请求或授予的授权作用域
	Scopes []string `json:"scopes"`
	// Authenticated 报告当前浏览器会话是否建立了账号
	Authenticated bool `json:"authenticated"`
	// Reauthenticate 报告在授权同意之前是否需要最近的身份验证
	Reauthenticate bool `json:"reauthenticate"`
	// MFARequired 表示是否必须核验额外的身份验证因素
	MFARequired bool `json:"mfa_required"`
	// Dynamic 报告该应用是否使用了发现的元数据
	Dynamic *bool `json:"dynamic,omitempty"`
	// MetadataHost 标识提供所发现应用元数据的主机
	MetadataHost *string `json:"metadata_host,omitempty"`
	// Device 报告交互是否属于设备授权范围
	Device *bool `json:"device,omitempty"`
	// UserCode 携带用户输入或显示的设备码
	UserCode *string `json:"user_code,omitempty"`
	// Status 报告当前的交互或资源状态
	Status *string `json:"status,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ConsentInteraction) String() string { return "api.ConsentInteraction" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConsentInteraction) GoString() string { return value.String() }

// ConsentInteractionClient 描述 ConsentInteraction 的 client 字段值
type ConsentInteractionClient struct {
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n map[string]string `json:"name_i18n"`
	// Branding 配置应用外观和策略链接
	Branding ApplicationBranding `json:"branding"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
}

// String 返回省略字段值的类型描述
func (value ConsentInteractionClient) String() string { return "api.ConsentInteractionClient" }

// GoString 返回省略字段值的 Go 格式表示
func (value ConsentInteractionClient) GoString() string { return value.String() }

// DynamicApplication 通过 HTTPS 元数据发现的应用
type DynamicApplication struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Version 标识发现的元数据版本
	Version int64 `json:"version"`
	// Blocked 控制是否拒绝访问发现的该应用
	Blocked bool `json:"blocked"`
	// Invalid 报告存储的应用元数据是否无法使用
	Invalid bool `json:"invalid"`
	// FetchedAt 记录应用元数据获取的时间
	FetchedAt string `json:"fetched_at"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// Metadata 包含发现的应用元数据
	Metadata map[string]JSONValue `json:"metadata"`
}

// String 返回省略字段值的类型描述
func (value DynamicApplication) String() string { return "api.DynamicApplication" }

// GoString 返回省略字段值的 Go 格式表示
func (value DynamicApplication) GoString() string { return value.String() }

// ImpersonationTicket 描述一个有限的支持访问票据，不包含其密钥
type ImpersonationTicket struct {
	// ID 在其资源集合中识别记录
	ID string `json:"id"`
	// Subject 标识接收支持访问的账号
	Subject string `json:"subject"`
	// Actor 标识执行该操作的用户或服务
	Actor string `json:"actor"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Scopes 列出请求或授予的授权作用域
	Scopes []string `json:"scopes"`
	// Reason 包含为管理员操作记录的说明
	Reason string `json:"reason"`
	// CreatedAt 记录资源创建的时间
	CreatedAt string `json:"created_at"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// ConsumedAt 记录支持访问工单的交换时间
	ConsumedAt *string `json:"consumed_at"`
	// RevokedAt 权限被撤销的记录
	RevokedAt *string `json:"revoked_at"`
	// SessionID 通过支持访问票据创建的会话
	SessionID string `json:"session_id"`
	// SessionExpiresAt 记录会话到期的时间
	SessionExpiresAt *string `json:"session_expires_at"`
}

// String 返回省略字段值的类型描述
func (value ImpersonationTicket) String() string { return "api.ImpersonationTicket" }

// GoString 返回省略字段值的 Go 格式表示
func (value ImpersonationTicket) GoString() string { return value.String() }

// VerificationInput 描述浏览器密码或二次因素质询
type VerificationInput struct {
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
	// Code 提供当前质询的验证代码
	Code string `json:"code"`
	// Password 提供所选身份验证操作所需的密码
	Password *string `json:"password,omitempty"`
	// DisplayName 包含界面中显示的名称
	DisplayName *string `json:"display_name,omitempty"`
	// TOTPCode 提供基于时间的二次因素代码
	TOTPCode *string `json:"totp_code,omitempty"`
}

// String 返回省略字段值的类型描述
func (value VerificationInput) String() string { return "api.VerificationInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value VerificationInput) GoString() string { return value.String() }

// PasskeyInput 提供序列化后的通行密钥响应
type PasskeyInput struct {
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
	// Credential 提供序列化的 WebAuthn 响应
	Credential PasskeyJSON `json:"credential"`
	// Name 包含此资源的显示标签
	Name *string `json:"name,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PasskeyInput) String() string { return "api.PasskeyInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PasskeyInput) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value PasskeyInput) MarshalJSON() ([]byte, error) {
	type plain PasskeyInput
	encoded := plain(value)

	if encoded.Credential == nil {
		encoded.Credential = PasskeyJSON{}
	}

	return json.Marshal(encoded)
}

// MessageDeliveryAvailability 描述了启用身份验证通道所服务的目的
type MessageDeliveryAvailability struct {
	// Email 将电子邮件投递目的与其当前可用性进行映射
	Email map[string]bool `json:"email"`
	// SMS 将短信投递目的映射到当前的可用状态
	SMS map[string]bool `json:"sms"`
}

// String 返回省略字段值的类型描述
func (value MessageDeliveryAvailability) String() string { return "api.MessageDeliveryAvailability" }

// GoString 返回省略字段值的 Go 格式表示
func (value MessageDeliveryAvailability) GoString() string { return value.String() }

// MessagePriority 按投递的优先顺序列出各渠道的连接器
type MessagePriority struct {
	// Email 邮件发送方按优先顺序排列
	Email []string `json:"email"`
	// SMS 短信发送方按优先顺序排列
	SMS []string `json:"sms"`
}

// String 返回省略字段值的类型描述
func (value MessagePriority) String() string { return "api.MessagePriority" }

// GoString 返回省略字段值的 Go 格式表示
func (value MessagePriority) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value MessagePriority) MarshalJSON() ([]byte, error) {
	type plain MessagePriority
	encoded := plain(value)

	if encoded.Email == nil {
		encoded.Email = []string{}
	}

	if encoded.SMS == nil {
		encoded.SMS = []string{}
	}

	return json.Marshal(encoded)
}

// MessageRoutes 为投递目的分配电子邮件和短信连接器
type MessageRoutes struct {
	// Email 将电子邮件投递目的与连接器标识符进行映射
	Email map[string]string `json:"email"`
	// SMS 将短信投递目的映射到连接器标识符
	SMS map[string]string `json:"sms"`
}

// String 返回省略字段值的类型描述
func (value MessageRoutes) String() string { return "api.MessageRoutes" }

// GoString 返回省略字段值的 Go 格式表示
func (value MessageRoutes) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value MessageRoutes) MarshalJSON() ([]byte, error) {
	type plain MessageRoutes
	encoded := plain(value)

	if encoded.Email == nil {
		encoded.Email = map[string]string{}
	}

	if encoded.SMS == nil {
		encoded.SMS = map[string]string{}
	}

	return json.Marshal(encoded)
}

// ApplicationMessaging 配置特定应用的投递和翻译后的消息内容
type ApplicationMessaging struct {
	// Routes 为电子邮件和短信连接器分配应用投递用途
	Routes MessageRoutes `json:"routes"`
	// CodeMailTemplates 将语言映射到翻译后的验证电子邮件模板
	CodeMailTemplates map[string]MailTemplate `json:"code_mail_templates"`
	// SMSTemplates 将消息目的和语言映射到批准的短信模板
	SMSTemplates map[string]map[string]SMSTemplate `json:"sms_templates"`
}

// String 返回省略字段值的类型描述
func (value ApplicationMessaging) String() string { return "api.ApplicationMessaging" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationMessaging) GoString() string { return value.String() }

// ApplicationMessagingInput 创建和更新应用时共用的投递设置
type ApplicationMessagingInput struct {
	// SMSTemplates 将消息目的和语言映射到批准的短信模板
	SMSTemplates map[string]map[string]SMSTemplate `json:"sms_templates"`
	// Routes 为电子邮件和短信连接器分配应用投递用途
	Routes MessageRoutes `json:"routes"`
	// CodeMailTemplates 接受同时或分别提供两种正文的邮件模板
	CodeMailTemplates map[string]MailTemplateInput `json:"code_mail_templates"`
}

// String 返回省略字段值的类型描述
func (value ApplicationMessagingInput) String() string { return "api.ApplicationMessagingInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationMessagingInput) GoString() string { return value.String() }

// ApplicationUpdateInput 仅提供应用设置，同时保留省略的字段
type ApplicationUpdateInput struct {
	// Messaging 配置特定应用的投递路由和消息模板
	Messaging *ApplicationMessagingInput `json:"messaging,omitempty"`
	// Name 包含此资源的显示标签
	Name *string `json:"name,omitempty"`
	// Kind 选择应用身份验证类别
	Kind *string `json:"kind,omitempty"`
	// RedirectURIs 列出已注册的授权回调地址
	RedirectURIs *[]string `json:"redirect_uris,omitempty"`
	// PostLogoutRedirectURIs 列出注销后已注册的回邮地址
	PostLogoutRedirectURIs *[]string `json:"post_logout_redirect_uris,omitempty"`
	// Disabled 报告访问是否被禁用
	Disabled *bool `json:"disabled,omitempty"`
	// ApplicationType 选择应用平台和交互模型
	ApplicationType *string `json:"application_type,omitempty"`
	// NameI18n 将语言标签映射到翻译后的应用名称
	NameI18n *map[string]string `json:"name_i18n,omitempty"`
	// Description 包含默认应用描述
	Description *string `json:"description,omitempty"`
	// DescriptionI18n 将语言标签映射到翻译后的应用描述
	DescriptionI18n *map[string]string `json:"description_i18n,omitempty"`
	// Branding 配置应用外观和策略链接
	Branding *ApplicationBranding `json:"branding,omitempty"`
	// AllowDeviceAuthorization 控制应用程序是否可以使用设备授权
	AllowDeviceAuthorization *bool `json:"allow_device_authorization,omitempty"`
	// AllowImpersonation 控制应用程序是否可以接收支持访问权限
	AllowImpersonation *bool `json:"allow_impersonation,omitempty"`
	// FrontchannelLogoutURI 查找应用浏览器注销通知端点
	FrontchannelLogoutURI *string `json:"frontchannel_logout_uri,omitempty"`
	// FrontchannelLogoutSessionRequired 控制浏览器注销通知是否包含会话标识符
	FrontchannelLogoutSessionRequired *bool `json:"frontchannel_logout_session_required,omitempty"`
	// BackchannelLogoutURI 查找应用服务器注销通知端点
	BackchannelLogoutURI *string `json:"backchannel_logout_uri,omitempty"`
	// BackchannelLogoutSessionRequired 控制服务器注销通知是否包含会话标识符
	BackchannelLogoutSessionRequired *bool `json:"backchannel_logout_session_required,omitempty"`
	// AccessTokenSeconds 指定访问令牌的有效期，以秒为单位
	AccessTokenSeconds *int64 `json:"access_token_seconds,omitempty"`
	// IDTokenSeconds 指定身份令牌的有效期，单位为秒
	IDTokenSeconds *int64 `json:"id_token_seconds,omitempty"`
	// RefreshTokenDays 指定刷新令牌的有效期，单位为天数
	RefreshTokenDays *int64 `json:"refresh_token_days,omitempty"`
	// MaxSessionAgeSeconds 限制应用程序接受的身份验证的年龄
	MaxSessionAgeSeconds *int64 `json:"max_session_age_seconds,omitempty"`
	// AllowWithoutPKCE 控制对 PKCE 要求的允许应用例外
	AllowWithoutPKCE *bool `json:"allow_without_pkce,omitempty"`
	// RequireMFA 需要另一个验证因素才能进行应用认证
	RequireMFA *bool `json:"require_mfa,omitempty"`
	// AllowedScopes 列出应用可以请求的权限范围
	AllowedScopes *[]string `json:"allowed_scopes,omitempty"`
	// ExpectedRevision 将更新内容绑定到调用者读取的应用配置中
	ExpectedRevision *int64 `json:"expected_revision,omitempty"`
}

// String 返回省略字段值的类型描述
func (value ApplicationUpdateInput) String() string { return "api.ApplicationUpdateInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value ApplicationUpdateInput) GoString() string { return value.String() }
