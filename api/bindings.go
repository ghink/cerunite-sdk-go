// Code generated from the API contract. DO NOT EDIT.

// 以下绑定与 TypeScript SDK 的操作契约保持一致

package api

import (
	"context"
	"encoding/json"
	"net/url"
)

// operationQueryRules 记录各操作支持的 URL 筛选条件
var operationQueryRules = map[Operation]map[string]bool{
	OpGetAccountPersonalTokens: {
		"page": false,
	},
	OpGetAccountSessions: {
		"page": false,
	},
	OpGetAccountIdentities: {
		"page": false,
	},
	OpGetAccountApps: {
		"page": false,
	},
	OpGetAdminConnectors: {
		"page":       false,
		"q":          false,
		"sort":       false,
		"page_size":  false,
		"capability": false,
		"enabled":    false,
		"ids":        false,
		"category":   false,
	},
	OpGetAdminPlatforms: {
		"page":       false,
		"q":          false,
		"sort":       false,
		"page_size":  false,
		"capability": false,
		"enabled":    false,
		"ids":        false,
	},
	OpGetAdminInvitations: {
		"page": false,
	},
	OpGetAdminStats: {
		"date": false,
	},
	OpGetAdminUsers: {
		"page":      false,
		"q":         false,
		"disabled":  false,
		"admin":     false,
		"sort":      false,
		"page_size": false,
	},
	OpGetAdminClients: {
		"page":                false,
		"q":                   false,
		"sort":                false,
		"page_size":           false,
		"application_type":    false,
		"disabled":            false,
		"allow_impersonation": false,
	},
	OpGetAdminMiniPrograms: {
		"page":      false,
		"q":         false,
		"sort":      false,
		"page_size": false,
		"platform":  false,
	},
	OpGetAdminClientsByIDMiniPrograms: {
		"page":      false,
		"q":         false,
		"sort":      false,
		"page_size": false,
		"platform":  false,
	},
	OpGetAdminDeliveries: {
		"page":        false,
		"endpoint_id": false,
		"state":       false,
	},
	OpGetAdminDeletionRequests: {
		"page":   false,
		"status": false,
	},
	OpGetAdminDynamicClients: {
		"page": false,
	},
	OpGetAdminUsersByUIDAudit: {
		"page": false,
	},
	OpGetAdminUsersByUIDSessions: {
		"page": false,
	},
	OpGetAdminUsersByUIDApps: {
		"page": false,
	},
	OpGetAdminUsersByUIDIdentities: {
		"page": false,
	},
	OpGetAdminUsersByUIDImpersonations: {
		"page": false,
	},
	OpGetAdminManagementCredentials: {
		"page": false,
	},
	OpGetAdminClientsByIDLogoutDeliveries: {
		"page": false,
	},
	OpGetAdminAudit: {
		"page":      false,
		"event":     false,
		"user":      false,
		"client_id": false,
		"outcome":   false,
		"from":      false,
		"to":        false,
	},
	OpGetAdminAuditExport: {
		"event":     false,
		"user":      false,
		"client_id": false,
		"outcome":   false,
		"from":      false,
		"to":        false,
	},
	OpPostAdminUsersByUIDAvatar: {
		"expected_updated_at": true,
	},
	OpDeleteAdminUsersByUIDAvatar: {
		"expected_updated_at": true,
	},
}

// GetPublicConfigResponse 返回用于公共品牌和身份验证设置的数据
type GetPublicConfigResponse = PublicConfig

// GetPublicConfigInput 提供 getPublicConfig 操作的参数
type GetPublicConfigInput struct {
}

// String 返回省略字段值的类型描述
func (value GetPublicConfigInput) String() string { return "api.GetPublicConfigInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetPublicConfigInput) GoString() string { return value.String() }

// GetPublicConfig 调用 getPublicConfig 操作
func (c *Client) GetPublicConfig(
	ctx context.Context, input GetPublicConfigInput,
) (GetPublicConfigResponse, error) {
	return Call[GetPublicConfigResponse](ctx, c, OpGetPublicConfig, Arguments{
		Params: map[string]string{},
	})
}

// GetAuthSessionResponse 返回当前账号浏览器会话的数据
type GetAuthSessionResponse = SessionResult

// GetAuthSessionInput 提供 getAuthSession 操作的参数
type GetAuthSessionInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAuthSessionInput) String() string { return "api.GetAuthSessionInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAuthSessionInput) GoString() string { return value.String() }

// GetAuthSession 调用 getAuthSession 操作
func (c *Client) GetAuthSession(
	ctx context.Context, input GetAuthSessionInput,
) (GetAuthSessionResponse, error) {
	return Call[GetAuthSessionResponse](ctx, c, OpGetAuthSession, Arguments{
		Params: map[string]string{},
	})
}

// PostDeviceClaimResponse 返回用于声明设备授权交互的数据
type PostDeviceClaimResponse struct {
	// RequestID 标识相关的请求或交互
	RequestID string `json:"request_id"`
}

// String 返回省略字段值的类型描述
func (value PostDeviceClaimResponse) String() string { return "api.PostDeviceClaimResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceClaimResponse) GoString() string { return value.String() }

// PostDeviceClaimBody 提供声明设备授权交互的载荷
type PostDeviceClaimBody struct {
	// UserCode 携带用户输入或显示的设备码
	UserCode string `json:"user_code"`
}

// String 返回省略字段值的类型描述
func (value PostDeviceClaimBody) String() string { return "api.PostDeviceClaimBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceClaimBody) GoString() string { return value.String() }

// PostDeviceClaimInput 提供 postDeviceClaim 操作的参数
type PostDeviceClaimInput struct {
	// Body 提供声明设备授权交互的载荷
	Body PostDeviceClaimBody
}

// String 返回省略字段值的类型描述
func (value PostDeviceClaimInput) String() string { return "api.PostDeviceClaimInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceClaimInput) GoString() string { return value.String() }

// PostDeviceClaim 调用 postDeviceClaim 操作
func (c *Client) PostDeviceClaim(
	ctx context.Context, input PostDeviceClaimInput,
) (PostDeviceClaimResponse, error) {
	return Call[PostDeviceClaimResponse](ctx, c, OpPostDeviceClaim, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetDeviceInteractionByIDResponse 返回设备授权同意相关的数据
type GetDeviceInteractionByIDResponse = ConsentInteraction

// GetDeviceInteractionByIDInput 提供 getDeviceInteractionById 操作的参数
type GetDeviceInteractionByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetDeviceInteractionByIDInput) String() string {
	return "api.GetDeviceInteractionByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetDeviceInteractionByIDInput) GoString() string { return value.String() }

// GetDeviceInteractionByID 调用 getDeviceInteractionById 操作
func (c *Client) GetDeviceInteractionByID(
	ctx context.Context, input GetDeviceInteractionByIDInput,
) (GetDeviceInteractionByIDResponse, error) {
	return Call[GetDeviceInteractionByIDResponse](ctx, c, OpGetDeviceInteractionByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostDeviceInteractionByIDResponse 返回与设备授权同意相关的数据
type PostDeviceInteractionByIDResponse struct {
	// Status 报告当前的交互或资源状态
	Status string `json:"status"`
}

// String 返回省略字段值的类型描述
func (value PostDeviceInteractionByIDResponse) String() string {
	return "api.PostDeviceInteractionByIDResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceInteractionByIDResponse) GoString() string { return value.String() }

// PostDeviceInteractionByIDBody 为设备授权同意提供载荷信息
type PostDeviceInteractionByIDBody struct {
	// Accept 记录用户的授权同意决策
	Accept bool `json:"accept"`
}

// String 返回省略字段值的类型描述
func (value PostDeviceInteractionByIDBody) String() string {
	return "api.PostDeviceInteractionByIDBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceInteractionByIDBody) GoString() string { return value.String() }

// PostDeviceInteractionByIDInput 提供 postDeviceInteractionById 操作的参数
type PostDeviceInteractionByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为设备授权同意提供载荷信息
	Body PostDeviceInteractionByIDBody
}

// String 返回省略字段值的类型描述
func (value PostDeviceInteractionByIDInput) String() string {
	return "api.PostDeviceInteractionByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostDeviceInteractionByIDInput) GoString() string { return value.String() }

// PostDeviceInteractionByID 调用 postDeviceInteractionById 操作
func (c *Client) PostDeviceInteractionByID(
	ctx context.Context, input PostDeviceInteractionByIDInput,
) (PostDeviceInteractionByIDResponse, error) {
	return Call[PostDeviceInteractionByIDResponse](ctx, c, OpPostDeviceInteractionByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// PostAuthCodeResponse 返回用于开始联系验证的数据
type PostAuthCodeResponse = ChallengeResult

// PostAuthCodeBody 提供启动联系验证的载荷
type PostAuthCodeBody struct {
	// Identifier 提供账号电子邮件地址或电话号码
	Identifier string `json:"identifier"`
	// Purpose 选择与凭证相关的身份验证操作
	Purpose string `json:"purpose"`
	// Captcha 提供代码投递的人类验证凭证
	Captcha *CaptchaProof `json:"captcha,omitempty"`
	// RequestID 标识相关的请求或交互
	RequestID *string `json:"request_id,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAuthCodeBody) String() string { return "api.PostAuthCodeBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthCodeBody) GoString() string { return value.String() }

// PostAuthCodeInput 提供 postAuthCode 操作的参数
type PostAuthCodeInput struct {
	// Body 提供启动联系验证的载荷
	Body PostAuthCodeBody
}

// String 返回省略字段值的类型描述
func (value PostAuthCodeInput) String() string { return "api.PostAuthCodeInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthCodeInput) GoString() string { return value.String() }

// PostAuthCode 调用 postAuthCode 操作
func (c *Client) PostAuthCode(
	ctx context.Context, input PostAuthCodeInput,
) (PostAuthCodeResponse, error) {
	return Call[PostAuthCodeResponse](ctx, c, OpPostAuthCode, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthRegisterResponse 返回用于账号注册的验证过的联系信息数据
type PostAuthRegisterResponse = LoginResult

// PostAuthRegisterBody 为账号注册提供包含已验证联系信息的载荷
type PostAuthRegisterBody struct {
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
	// Code 提供当前质询的验证代码
	Code string `json:"code"`
	// Password 提供所选身份验证操作所需的密码
	Password string `json:"password"`
	// DisplayName 包含界面中显示的名称
	DisplayName *string `json:"display_name,omitempty"`
	// TOTPCode 提供基于时间的二次因素代码
	TOTPCode *string `json:"totp_code,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAuthRegisterBody) String() string { return "api.PostAuthRegisterBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthRegisterBody) GoString() string { return value.String() }

// PostAuthRegisterInput 提供 postAuthRegister 操作的参数
type PostAuthRegisterInput struct {
	// Body 为账号注册提供包含已验证联系信息的载荷
	Body PostAuthRegisterBody
}

// String 返回省略字段值的类型描述
func (value PostAuthRegisterInput) String() string { return "api.PostAuthRegisterInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthRegisterInput) GoString() string { return value.String() }

// PostAuthRegister 调用 postAuthRegister 操作
func (c *Client) PostAuthRegister(
	ctx context.Context, input PostAuthRegisterInput,
) (PostAuthRegisterResponse, error) {
	return Call[PostAuthRegisterResponse](ctx, c, OpPostAuthRegister, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthLoginResponse 返回密码登录的数据
type PostAuthLoginResponse = LoginResult

// PostAuthLoginBody 提供密码登录的载荷信息
type PostAuthLoginBody struct {
	// Identifier 提供账号电子邮件地址或电话号码
	Identifier string `json:"identifier"`
	// Password 提供所选身份验证操作所需的密码
	Password string `json:"password"`
	// Captcha 提供用于密码登录的人工验证凭证
	Captcha *CaptchaProof `json:"captcha,omitempty"`
	// RequestID 标识相关的请求或交互
	RequestID *string `json:"request_id,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAuthLoginBody) String() string { return "api.PostAuthLoginBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLoginBody) GoString() string { return value.String() }

// PostAuthLoginInput 提供 postAuthLogin 操作的参数
type PostAuthLoginInput struct {
	// Body 提供密码登录的载荷信息
	Body PostAuthLoginBody
}

// String 返回省略字段值的类型描述
func (value PostAuthLoginInput) String() string { return "api.PostAuthLoginInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLoginInput) GoString() string { return value.String() }

// PostAuthLogin 调用 postAuthLogin 操作
func (c *Client) PostAuthLogin(
	ctx context.Context, input PostAuthLoginInput,
) (PostAuthLoginResponse, error) {
	return Call[PostAuthLoginResponse](ctx, c, OpPostAuthLogin, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthLinkResponse 返回用于请求身份验证电子邮件链接的数据
type PostAuthLinkResponse = MutationResult

// PostAuthLinkBody 提供请求身份验证电子邮件链接的载荷信息
type PostAuthLinkBody struct {
	// Email 包含账号电子邮件地址
	Email string `json:"email"`
	// Purpose 选择与凭证相关的身份验证操作
	Purpose string `json:"purpose"`
	// RequestID 标识相关的请求或交互
	RequestID *string `json:"request_id,omitempty"`
	// Captcha 提供电子邮件链接投递的人类验证凭证
	Captcha *CaptchaProof `json:"captcha,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkBody) String() string { return "api.PostAuthLinkBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkBody) GoString() string { return value.String() }

// PostAuthLinkInput 提供 postAuthLink 操作的参数
type PostAuthLinkInput struct {
	// Body 提供请求身份验证电子邮件链接的载荷信息
	Body PostAuthLinkBody
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkInput) String() string { return "api.PostAuthLinkInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkInput) GoString() string { return value.String() }

// PostAuthLink 调用 postAuthLink 操作
func (c *Client) PostAuthLink(
	ctx context.Context, input PostAuthLinkInput,
) (PostAuthLinkResponse, error) {
	return Call[PostAuthLinkResponse](ctx, c, OpPostAuthLink, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthLinkInspectResponse 返回数据以检查认证电子邮件链接
type PostAuthLinkInspectResponse struct {
	// Purpose 选择与凭证相关的身份验证操作
	Purpose string `json:"purpose"`
	// Email 包含账号电子邮件地址
	Email string `json:"email"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
	// RequestID 标识相关的请求或交互
	RequestID string `json:"request_id"`
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkInspectResponse) String() string { return "api.PostAuthLinkInspectResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkInspectResponse) GoString() string { return value.String() }

// PostAuthLinkInspectBody 提供用于检查身份验证电子邮件链接的载荷
type PostAuthLinkInspectBody struct {
	// Token 提供身份验证电子邮件链接的密钥以供检查
	Token string `json:"token"`
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkInspectBody) String() string { return "api.PostAuthLinkInspectBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkInspectBody) GoString() string { return value.String() }

// PostAuthLinkInspectInput 提供 postAuthLinkInspect 操作的参数
type PostAuthLinkInspectInput struct {
	// Body 提供用于检查身份验证电子邮件链接的载荷
	Body PostAuthLinkInspectBody
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkInspectInput) String() string { return "api.PostAuthLinkInspectInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkInspectInput) GoString() string { return value.String() }

// PostAuthLinkInspect 调用 postAuthLinkInspect 操作
func (c *Client) PostAuthLinkInspect(
	ctx context.Context, input PostAuthLinkInspectInput,
) (PostAuthLinkInspectResponse, error) {
	return Call[PostAuthLinkInspectResponse](ctx, c, OpPostAuthLinkInspect, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthLinkCompleteResponse 返回数据以完成身份验证电子邮件链接
type PostAuthLinkCompleteResponse = LinkCompletionResult

// PostAuthLinkCompleteBody 提供载荷以完成身份验证电子邮件链接
type PostAuthLinkCompleteBody struct {
	// Token 提供用于消费的身份验证电子邮件链接密钥
	Token string `json:"token"`
	// Password 提供所选身份验证操作所需的密码
	Password *string `json:"password,omitempty"`
	// MFACode 提供完成电子邮件链接所需的第二因素代码
	MFACode *string `json:"mfa_code,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkCompleteBody) String() string { return "api.PostAuthLinkCompleteBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkCompleteBody) GoString() string { return value.String() }

// PostAuthLinkCompleteInput 提供 postAuthLinkComplete 操作的参数
type PostAuthLinkCompleteInput struct {
	// Body 提供载荷以完成身份验证电子邮件链接
	Body PostAuthLinkCompleteBody
}

// String 返回省略字段值的类型描述
func (value PostAuthLinkCompleteInput) String() string { return "api.PostAuthLinkCompleteInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLinkCompleteInput) GoString() string { return value.String() }

// PostAuthLinkComplete 调用 postAuthLinkComplete 操作
func (c *Client) PostAuthLinkComplete(
	ctx context.Context, input PostAuthLinkCompleteInput,
) (PostAuthLinkCompleteResponse, error) {
	return Call[PostAuthLinkCompleteResponse](ctx, c, OpPostAuthLinkComplete, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthPasswordCompleteResponse 在登录过程中，返回所需密码更改的数据
type PostAuthPasswordCompleteResponse = LoginResult

// PostAuthPasswordCompleteBody 在登录过程中提供所需的密码更改载荷
type PostAuthPasswordCompleteBody struct {
	// ChallengeID 标识需要完成的验证质询
	ChallengeID string `json:"challenge_id"`
	// Password 提供所选身份验证操作所需的密码
	Password string `json:"password"`
}

// String 返回省略字段值的类型描述
func (value PostAuthPasswordCompleteBody) String() string { return "api.PostAuthPasswordCompleteBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthPasswordCompleteBody) GoString() string { return value.String() }

// PostAuthPasswordCompleteInput 提供 postAuthPasswordComplete 操作的参数
type PostAuthPasswordCompleteInput struct {
	// Body 在登录过程中提供所需的密码更改载荷
	Body PostAuthPasswordCompleteBody
}

// String 返回省略字段值的类型描述
func (value PostAuthPasswordCompleteInput) String() string {
	return "api.PostAuthPasswordCompleteInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthPasswordCompleteInput) GoString() string { return value.String() }

// PostAuthPasswordComplete 调用 postAuthPasswordComplete 操作
func (c *Client) PostAuthPasswordComplete(
	ctx context.Context, input PostAuthPasswordCompleteInput,
) (PostAuthPasswordCompleteResponse, error) {
	return Call[PostAuthPasswordCompleteResponse](ctx, c, OpPostAuthPasswordComplete, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthCodeLoginResponse 返回带有联系人验证码的登录数据
type PostAuthCodeLoginResponse = LoginResult

// PostAuthCodeLoginBody 提供带有联系人验证码的登录载荷
type PostAuthCodeLoginBody = VerificationInput

// PostAuthCodeLoginInput 提供 postAuthCodeLogin 操作的参数
type PostAuthCodeLoginInput struct {
	// Body 提供带有联系人验证码的登录载荷
	Body PostAuthCodeLoginBody
}

// String 返回省略字段值的类型描述
func (value PostAuthCodeLoginInput) String() string { return "api.PostAuthCodeLoginInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthCodeLoginInput) GoString() string { return value.String() }

// PostAuthCodeLogin 调用 postAuthCodeLogin 操作
func (c *Client) PostAuthCodeLogin(
	ctx context.Context, input PostAuthCodeLoginInput,
) (PostAuthCodeLoginResponse, error) {
	return Call[PostAuthCodeLoginResponse](ctx, c, OpPostAuthCodeLogin, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthMFAResponse 在登录过程中返回用于二次验证的数据
type PostAuthMFAResponse = LoginResult

// PostAuthMFABody 在登录过程中提供用于二次验证的载荷信息
type PostAuthMFABody = VerificationInput

// PostAuthMFAInput 提供 postAuthMfa 操作的参数
type PostAuthMFAInput struct {
	// Body 在登录过程中提供用于二次验证的载荷信息
	Body PostAuthMFABody
}

// String 返回省略字段值的类型描述
func (value PostAuthMFAInput) String() string { return "api.PostAuthMFAInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthMFAInput) GoString() string { return value.String() }

// PostAuthMFA 调用 postAuthMfa 操作
func (c *Client) PostAuthMFA(
	ctx context.Context, input PostAuthMFAInput,
) (PostAuthMFAResponse, error) {
	return Call[PostAuthMFAResponse](ctx, c, OpPostAuthMFA, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthResetResponse 返回带有验证后的联系码，用于密码恢复的数据
type PostAuthResetResponse = MutationResult

// PostAuthResetBody 提供经过验证的联系人代码，用于密码恢复载荷
type PostAuthResetBody = PostAuthRegisterBody

// PostAuthResetInput 提供 postAuthReset 操作的参数
type PostAuthResetInput struct {
	// Body 提供经过验证的联系人代码，用于密码恢复载荷
	Body PostAuthResetBody
}

// String 返回省略字段值的类型描述
func (value PostAuthResetInput) String() string { return "api.PostAuthResetInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthResetInput) GoString() string { return value.String() }

// PostAuthReset 调用 postAuthReset 操作
func (c *Client) PostAuthReset(
	ctx context.Context, input PostAuthResetInput,
) (PostAuthResetResponse, error) {
	return Call[PostAuthResetResponse](ctx, c, OpPostAuthReset, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthPasskeyBeginResponse 返回用于启动通行密钥登录的数据
type PostAuthPasskeyBeginResponse = PasskeyChallenge

// PostAuthPasskeyBeginInput 提供 postAuthPasskeyBegin 操作的参数
type PostAuthPasskeyBeginInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAuthPasskeyBeginInput) String() string { return "api.PostAuthPasskeyBeginInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthPasskeyBeginInput) GoString() string { return value.String() }

// PostAuthPasskeyBegin 调用 postAuthPasskeyBegin 操作
func (c *Client) PostAuthPasskeyBegin(
	ctx context.Context, input PostAuthPasskeyBeginInput,
) (PostAuthPasskeyBeginResponse, error) {
	return Call[PostAuthPasskeyBeginResponse](ctx, c, OpPostAuthPasskeyBegin, Arguments{
		Params: map[string]string{},
	})
}

// PostAuthPasskeyFinishResponse 返回数据以完成通行密钥登录
type PostAuthPasskeyFinishResponse = LoginResult

// PostAuthPasskeyFinishBody 提供载荷以完成通行密钥登录
type PostAuthPasskeyFinishBody = PasskeyInput

// PostAuthPasskeyFinishInput 提供 postAuthPasskeyFinish 操作的参数
type PostAuthPasskeyFinishInput struct {
	// Body 提供载荷以完成通行密钥登录
	Body PostAuthPasskeyFinishBody
}

// String 返回省略字段值的类型描述
func (value PostAuthPasskeyFinishInput) String() string { return "api.PostAuthPasskeyFinishInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthPasskeyFinishInput) GoString() string { return value.String() }

// PostAuthPasskeyFinish 调用 postAuthPasskeyFinish 操作
func (c *Client) PostAuthPasskeyFinish(
	ctx context.Context, input PostAuthPasskeyFinishInput,
) (PostAuthPasskeyFinishResponse, error) {
	return Call[PostAuthPasskeyFinishResponse](ctx, c, OpPostAuthPasskeyFinish, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthLogoutResponse 返回数据以终止当前账号浏览器会话
type PostAuthLogoutResponse = LogoutResult

// PostAuthLogoutInput 提供 postAuthLogout 操作的参数
type PostAuthLogoutInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAuthLogoutInput) String() string { return "api.PostAuthLogoutInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthLogoutInput) GoString() string { return value.String() }

// PostAuthLogout 调用 postAuthLogout 操作
func (c *Client) PostAuthLogout(
	ctx context.Context, input PostAuthLogoutInput,
) (PostAuthLogoutResponse, error) {
	return Call[PostAuthLogoutResponse](ctx, c, OpPostAuthLogout, Arguments{
		Params: map[string]string{},
	})
}

// PostAuthReauthResponse 返回账号最近一次认证的数据，用于执行相关操作
type PostAuthReauthResponse = ReauthenticationResult

// PostAuthReauthBody 为账号操作提供最近的身份验证载荷
type PostAuthReauthBody = ReauthenticationInput

// PostAuthReauthInput 提供 postAuthReauth 操作的参数
type PostAuthReauthInput struct {
	// Body 为账号操作提供最近的身份验证载荷
	Body PostAuthReauthBody
}

// String 返回省略字段值的类型描述
func (value PostAuthReauthInput) String() string { return "api.PostAuthReauthInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthReauthInput) GoString() string { return value.String() }

// PostAuthReauth 调用 postAuthReauth 操作
func (c *Client) PostAuthReauth(
	ctx context.Context, input PostAuthReauthInput,
) (PostAuthReauthResponse, error) {
	return Call[PostAuthReauthResponse](ctx, c, OpPostAuthReauth, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAuthReauthCodeResponse 返回数据以向没有密码的账号发送确认码
type PostAuthReauthCodeResponse = ContactChallengeResult

// PostAuthReauthCodeBody 为向没有密码的账号发送确认码提供载荷
type PostAuthReauthCodeBody = ReauthenticationCodeInput

// PostAuthReauthCodeInput 提供 postAuthReauthCode 操作的参数
type PostAuthReauthCodeInput struct {
	// Body 为向没有密码的账号发送确认码提供载荷
	Body PostAuthReauthCodeBody
}

// String 返回省略字段值的类型描述
func (value PostAuthReauthCodeInput) String() string { return "api.PostAuthReauthCodeInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAuthReauthCodeInput) GoString() string { return value.String() }

// PostAuthReauthCode 调用 postAuthReauthCode 操作
func (c *Client) PostAuthReauthCode(
	ctx context.Context, input PostAuthReauthCodeInput,
) (PostAuthReauthCodeResponse, error) {
	return Call[PostAuthReauthCodeResponse](ctx, c, OpPostAuthReauthCode, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAccountPersonalTokensResponse 返回账号个人访问令牌的元数据页面
type GetAccountPersonalTokensResponse = Page[PersonalToken]

// GetAccountPersonalTokensQuery 提供该操作的 URL 查询参数
type GetAccountPersonalTokensQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAccountPersonalTokensQuery) String() string {
	return "api.GetAccountPersonalTokensQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountPersonalTokensQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAccountPersonalTokensQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAccountPersonalTokensInput 提供 getAccountPersonalTokens 操作的参数
type GetAccountPersonalTokensInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAccountPersonalTokensQuery
}

// String 返回省略字段值的类型描述
func (value GetAccountPersonalTokensInput) String() string {
	return "api.GetAccountPersonalTokensInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountPersonalTokensInput) GoString() string { return value.String() }

// GetAccountPersonalTokens 调用 getAccountPersonalTokens 操作
func (c *Client) GetAccountPersonalTokens(
	ctx context.Context, input GetAccountPersonalTokensInput,
) (GetAccountPersonalTokensResponse, error) {
	return Call[GetAccountPersonalTokensResponse](ctx, c, OpGetAccountPersonalTokens, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAccountPersonalTokensResponse 返回数据以创建个人访问令牌
type PostAccountPersonalTokensResponse struct {
	// Token 包含新颁发的个人访问密钥
	Token string `json:"token"`
	// Credential 包含已颁发的凭据元数据，不包括其密钥
	Credential PersonalToken `json:"credential"`
}

// String 返回省略字段值的类型描述
func (value PostAccountPersonalTokensResponse) String() string {
	return "api.PostAccountPersonalTokensResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPersonalTokensResponse) GoString() string { return value.String() }

// PostAccountPersonalTokensBody 提供载荷以创建个人访问令牌
type PostAccountPersonalTokensBody struct {
	// Name 包含此资源的显示标签
	Name string `json:"name"`
	// ExpiresInDays 指定请求的凭据生命周期（以天为单位）
	ExpiresInDays int64 `json:"expires_in_days"`
}

// String 返回省略字段值的类型描述
func (value PostAccountPersonalTokensBody) String() string {
	return "api.PostAccountPersonalTokensBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPersonalTokensBody) GoString() string { return value.String() }

// PostAccountPersonalTokensInput 提供 postAccountPersonalTokens 操作的参数
type PostAccountPersonalTokensInput struct {
	// Body 提供载荷以创建个人访问令牌
	Body PostAccountPersonalTokensBody
}

// String 返回省略字段值的类型描述
func (value PostAccountPersonalTokensInput) String() string {
	return "api.PostAccountPersonalTokensInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPersonalTokensInput) GoString() string { return value.String() }

// PostAccountPersonalTokens 调用 postAccountPersonalTokens 操作
func (c *Client) PostAccountPersonalTokens(
	ctx context.Context, input PostAccountPersonalTokensInput,
) (PostAccountPersonalTokensResponse, error) {
	return Call[PostAccountPersonalTokensResponse](ctx, c, OpPostAccountPersonalTokens, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountPersonalTokensByIDRotateResponse 返回个人访问令牌轮换所需的数据
type PostAccountPersonalTokensByIDRotateResponse = PostAccountPersonalTokensResponse

// PostAccountPersonalTokensByIDRotateInput 提供 postAccountPersonalTokensByIdRotate 操作的参数
type PostAccountPersonalTokensByIDRotateInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAccountPersonalTokensByIDRotateInput) String() string {
	return "api.PostAccountPersonalTokensByIDRotateInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPersonalTokensByIDRotateInput) GoString() string { return value.String() }

// PostAccountPersonalTokensByIDRotate 调用 postAccountPersonalTokensByIdRotate 操作
func (c *Client) PostAccountPersonalTokensByIDRotate(
	ctx context.Context, input PostAccountPersonalTokensByIDRotateInput,
) (PostAccountPersonalTokensByIDRotateResponse, error) {
	return Call[PostAccountPersonalTokensByIDRotateResponse](ctx, c, OpPostAccountPersonalTokensByIDRotate, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// DeleteAccountPersonalTokensByIDResponse 返回个人访问令牌的撤销数据
type DeleteAccountPersonalTokensByIDResponse = MutationResult

// DeleteAccountPersonalTokensByIDInput 提供 deleteAccountPersonalTokensById 操作的参数
type DeleteAccountPersonalTokensByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAccountPersonalTokensByIDInput) String() string {
	return "api.DeleteAccountPersonalTokensByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountPersonalTokensByIDInput) GoString() string { return value.String() }

// DeleteAccountPersonalTokensByID 调用 deleteAccountPersonalTokensById 操作
func (c *Client) DeleteAccountPersonalTokensByID(
	ctx context.Context, input DeleteAccountPersonalTokensByIDInput,
) (DeleteAccountPersonalTokensByIDResponse, error) {
	return Call[DeleteAccountPersonalTokensByIDResponse](ctx, c, OpDeleteAccountPersonalTokensByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PatchAccountProfileResponse 返回账号资料更新的数据
type PatchAccountProfileResponse struct {
	// User 包含由此操作建立的账号资料
	User AccountUser `json:"user"`
	// LoginRequired 报告是否需要对个人资料进行更改以进行重新登录
	LoginRequired bool `json:"login_required"`
}

// String 返回省略字段值的类型描述
func (value PatchAccountProfileResponse) String() string { return "api.PatchAccountProfileResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAccountProfileResponse) GoString() string { return value.String() }

// PatchAccountProfileBody 为账号资料更新提供载荷内容
type PatchAccountProfileBody struct {
	// ExpectedUpdatedAt 选择调用者编辑的个人资料版本
	ExpectedUpdatedAt *string `json:"expected_updated_at,omitempty"`
	// DisplayName 包含界面中显示的名称
	DisplayName *string `json:"display_name,omitempty"`
	// AvatarURL 查找账号头像图片
	AvatarURL *string `json:"avatar_url,omitempty"`
	// Username 包含可选的账号登录名称
	Username *string `json:"username,omitempty"`
	// Profile 包含公共自定义个人资料字段
	Profile *map[string]JSONValue `json:"profile,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PatchAccountProfileBody) String() string { return "api.PatchAccountProfileBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAccountProfileBody) GoString() string { return value.String() }

// PatchAccountProfileInput 提供 patchAccountProfile 操作的参数
type PatchAccountProfileInput struct {
	// Body 为账号资料更新提供载荷内容
	Body PatchAccountProfileBody
}

// String 返回省略字段值的类型描述
func (value PatchAccountProfileInput) String() string { return "api.PatchAccountProfileInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAccountProfileInput) GoString() string { return value.String() }

// PatchAccountProfile 调用 patchAccountProfile 操作
func (c *Client) PatchAccountProfile(
	ctx context.Context, input PatchAccountProfileInput,
) (PatchAccountProfileResponse, error) {
	return Call[PatchAccountProfileResponse](ctx, c, OpPatchAccountProfile, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountAvatarResponse 返回账号头像上传的数据
type PostAccountAvatarResponse struct {
	// AvatarURL 查找账号头像图片
	AvatarURL string `json:"avatar_url"`
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
}

// String 返回省略字段值的类型描述
func (value PostAccountAvatarResponse) String() string { return "api.PostAccountAvatarResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountAvatarResponse) GoString() string { return value.String() }

// PostAccountAvatarBody 为账号头像上传提供载荷信息
type PostAccountAvatarBody = []byte

// PostAccountAvatarInput 提供 postAccountAvatar 操作的参数
type PostAccountAvatarInput struct {
	// Body 为账号头像上传提供载荷信息
	Body PostAccountAvatarBody
}

// String 返回省略字段值的类型描述
func (value PostAccountAvatarInput) String() string { return "api.PostAccountAvatarInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountAvatarInput) GoString() string { return value.String() }

// PostAccountAvatar 调用 postAccountAvatar 操作
func (c *Client) PostAccountAvatar(
	ctx context.Context, input PostAccountAvatarInput,
) (PostAccountAvatarResponse, error) {
	return Call[PostAccountAvatarResponse](ctx, c, OpPostAccountAvatar, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// DeleteAccountAvatarResponse 返回数据以移除账号头像
type DeleteAccountAvatarResponse = MutationResult

// DeleteAccountAvatarInput 提供 deleteAccountAvatar 操作的参数
type DeleteAccountAvatarInput struct {
}

// String 返回省略字段值的类型描述
func (value DeleteAccountAvatarInput) String() string { return "api.DeleteAccountAvatarInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountAvatarInput) GoString() string { return value.String() }

// DeleteAccountAvatar 调用 deleteAccountAvatar 操作
func (c *Client) DeleteAccountAvatar(
	ctx context.Context, input DeleteAccountAvatarInput,
) (DeleteAccountAvatarResponse, error) {
	return Call[DeleteAccountAvatarResponse](ctx, c, OpDeleteAccountAvatar, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountPasswordResponse 返回账号密码更改的数据
type PostAccountPasswordResponse = MutationResult

// PostAccountPasswordBody 为账号密码更改提供载荷信息
type PostAccountPasswordBody struct {
	// CurrentPassword 提供当前密码，当账号没有密码时省略
	CurrentPassword *string `json:"current_password,omitempty"`
	// Password 提供所选身份验证操作所需的密码
	Password string `json:"password"`
}

// String 返回省略字段值的类型描述
func (value PostAccountPasswordBody) String() string { return "api.PostAccountPasswordBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPasswordBody) GoString() string { return value.String() }

// PostAccountPasswordInput 提供 postAccountPassword 操作的参数
type PostAccountPasswordInput struct {
	// Body 为账号密码更改提供载荷信息
	Body PostAccountPasswordBody
}

// String 返回省略字段值的类型描述
func (value PostAccountPasswordInput) String() string { return "api.PostAccountPasswordInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPasswordInput) GoString() string { return value.String() }

// PostAccountPassword 调用 postAccountPassword 操作
func (c *Client) PostAccountPassword(
	ctx context.Context, input PostAccountPasswordInput,
) (PostAccountPasswordResponse, error) {
	return Call[PostAccountPasswordResponse](ctx, c, OpPostAccountPassword, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountRecoveryCodesResponse 返回数据以替换账号恢复代码
type PostAccountRecoveryCodesResponse struct {
	// RecoveryCodes 包含新发放的一次性恢复码
	RecoveryCodes []string `json:"recovery_codes"`
}

// String 返回省略字段值的类型描述
func (value PostAccountRecoveryCodesResponse) String() string {
	return "api.PostAccountRecoveryCodesResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountRecoveryCodesResponse) GoString() string { return value.String() }

// PostAccountRecoveryCodesBody 提供载荷以替换账号恢复代码
type PostAccountRecoveryCodesBody struct {
	// Code 提供当前质询的验证代码
	Code string `json:"code"`
}

// String 返回省略字段值的类型描述
func (value PostAccountRecoveryCodesBody) String() string { return "api.PostAccountRecoveryCodesBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountRecoveryCodesBody) GoString() string { return value.String() }

// PostAccountRecoveryCodesInput 提供 postAccountRecoveryCodes 操作的参数
type PostAccountRecoveryCodesInput struct {
	// Body 提供载荷以替换账号恢复代码
	Body PostAccountRecoveryCodesBody
}

// String 返回省略字段值的类型描述
func (value PostAccountRecoveryCodesInput) String() string {
	return "api.PostAccountRecoveryCodesInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountRecoveryCodesInput) GoString() string { return value.String() }

// PostAccountRecoveryCodes 调用 postAccountRecoveryCodes 操作
func (c *Client) PostAccountRecoveryCodes(
	ctx context.Context, input PostAccountRecoveryCodesInput,
) (PostAccountRecoveryCodesResponse, error) {
	return Call[PostAccountRecoveryCodesResponse](ctx, c, OpPostAccountRecoveryCodes, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAccountDeletionRequestResponse 返回当前账号删除请求的数据
type GetAccountDeletionRequestResponse struct {
	// Request 包含可供调用者查看的账号删除请求
	Request *AccountDeletionRequest `json:"request"`
}

// String 返回省略字段值的类型描述
func (value GetAccountDeletionRequestResponse) String() string {
	return "api.GetAccountDeletionRequestResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountDeletionRequestResponse) GoString() string { return value.String() }

// GetAccountDeletionRequestInput 提供 getAccountDeletionRequest 操作的参数
type GetAccountDeletionRequestInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAccountDeletionRequestInput) String() string {
	return "api.GetAccountDeletionRequestInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountDeletionRequestInput) GoString() string { return value.String() }

// GetAccountDeletionRequest 调用 getAccountDeletionRequest 操作
func (c *Client) GetAccountDeletionRequest(
	ctx context.Context, input GetAccountDeletionRequestInput,
) (GetAccountDeletionRequestResponse, error) {
	return Call[GetAccountDeletionRequestResponse](ctx, c, OpGetAccountDeletionRequest, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountDeletionRequestResponse 返回数据以创建账号删除请求
type PostAccountDeletionRequestResponse struct {
	// Request 包含可供调用者查看的账号删除请求
	Request AccountDeletionRequest `json:"request"`
}

// String 返回省略字段值的类型描述
func (value PostAccountDeletionRequestResponse) String() string {
	return "api.PostAccountDeletionRequestResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountDeletionRequestResponse) GoString() string { return value.String() }

// PostAccountDeletionRequestBody 提供载荷以创建账号删除请求
type PostAccountDeletionRequestBody struct {
	// ConfirmUID 确认用于破坏性操作的公共账号标识符
	ConfirmUID string `json:"confirm_uid"`
}

// String 返回省略字段值的类型描述
func (value PostAccountDeletionRequestBody) String() string {
	return "api.PostAccountDeletionRequestBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountDeletionRequestBody) GoString() string { return value.String() }

// PostAccountDeletionRequestInput 提供 postAccountDeletionRequest 操作的参数
type PostAccountDeletionRequestInput struct {
	// Body 提供载荷以创建账号删除请求
	Body PostAccountDeletionRequestBody
}

// String 返回省略字段值的类型描述
func (value PostAccountDeletionRequestInput) String() string {
	return "api.PostAccountDeletionRequestInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountDeletionRequestInput) GoString() string { return value.String() }

// PostAccountDeletionRequest 调用 postAccountDeletionRequest 操作
func (c *Client) PostAccountDeletionRequest(
	ctx context.Context, input PostAccountDeletionRequestInput,
) (PostAccountDeletionRequestResponse, error) {
	return Call[PostAccountDeletionRequestResponse](ctx, c, OpPostAccountDeletionRequest, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountDeletionRequestByIDWithdrawResponse 返回账号删除请求的数据
type PostAccountDeletionRequestByIDWithdrawResponse = MutationResult

// PostAccountDeletionRequestByIDWithdrawInput 提供 postAccountDeletionRequestByIdWithdraw 操作的参数
type PostAccountDeletionRequestByIDWithdrawInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAccountDeletionRequestByIDWithdrawInput) String() string {
	return "api.PostAccountDeletionRequestByIDWithdrawInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountDeletionRequestByIDWithdrawInput) GoString() string { return value.String() }

// PostAccountDeletionRequestByIDWithdraw 调用 postAccountDeletionRequestByIdWithdraw 操作
func (c *Client) PostAccountDeletionRequestByIDWithdraw(
	ctx context.Context, input PostAccountDeletionRequestByIDWithdrawInput,
) (PostAccountDeletionRequestByIDWithdrawResponse, error) {
	return Call[PostAccountDeletionRequestByIDWithdrawResponse](ctx, c, OpPostAccountDeletionRequestByIDWithdraw, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAccountSessionsResponse 返回已登录账号当前活跃的会话信息
type GetAccountSessionsResponse = Page[AccountSession]

// GetAccountSessionsQuery 提供该操作的 URL 查询参数
type GetAccountSessionsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAccountSessionsQuery) String() string { return "api.GetAccountSessionsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountSessionsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAccountSessionsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAccountSessionsInput 提供 getAccountSessions 操作的参数
type GetAccountSessionsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAccountSessionsQuery
}

// String 返回省略字段值的类型描述
func (value GetAccountSessionsInput) String() string { return "api.GetAccountSessionsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountSessionsInput) GoString() string { return value.String() }

// GetAccountSessions 调用 getAccountSessions 操作
func (c *Client) GetAccountSessions(
	ctx context.Context, input GetAccountSessionsInput,
) (GetAccountSessionsResponse, error) {
	return Call[GetAccountSessionsResponse](ctx, c, OpGetAccountSessions, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// DeleteAccountSessionsByIDResponse 返回数据以终止账号会话
type DeleteAccountSessionsByIDResponse struct {
	LogoutResult
	// CurrentSessionEnded 该请求是否结束了已认证的浏览器会话
	CurrentSessionEnded bool `json:"current_session_ended"`
}

// String 返回省略字段值的类型描述
func (value DeleteAccountSessionsByIDResponse) String() string {
	return "api.DeleteAccountSessionsByIDResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountSessionsByIDResponse) GoString() string { return value.String() }

// DeleteAccountSessionsByIDInput 提供 deleteAccountSessionsById 操作的参数
type DeleteAccountSessionsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAccountSessionsByIDInput) String() string {
	return "api.DeleteAccountSessionsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountSessionsByIDInput) GoString() string { return value.String() }

// DeleteAccountSessionsByID 调用 deleteAccountSessionsById 操作
func (c *Client) DeleteAccountSessionsByID(
	ctx context.Context, input DeleteAccountSessionsByIDInput,
) (DeleteAccountSessionsByIDResponse, error) {
	return Call[DeleteAccountSessionsByIDResponse](ctx, c, OpDeleteAccountSessionsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAccountLogoutAllResponse 返回数据以终止所有账号会话
type PostAccountLogoutAllResponse = LogoutResult

// PostAccountLogoutAllInput 提供 postAccountLogoutAll 操作的参数
type PostAccountLogoutAllInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAccountLogoutAllInput) String() string { return "api.PostAccountLogoutAllInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountLogoutAllInput) GoString() string { return value.String() }

// PostAccountLogoutAll 调用 postAccountLogoutAll 操作
func (c *Client) PostAccountLogoutAll(
	ctx context.Context, input PostAccountLogoutAllInput,
) (PostAccountLogoutAllResponse, error) {
	return Call[PostAccountLogoutAllResponse](ctx, c, OpPostAccountLogoutAll, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountContactCodeResponse 返回新账号联系信息的验证数据
type PostAccountContactCodeResponse = ChallengeResult

// PostAccountContactCodeBody 提供新账号联系信息的验证载荷
type PostAccountContactCodeBody struct {
	// Identifier 提供账号电子邮件地址或电话号码
	Identifier string `json:"identifier"`
}

// String 返回省略字段值的类型描述
func (value PostAccountContactCodeBody) String() string { return "api.PostAccountContactCodeBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountContactCodeBody) GoString() string { return value.String() }

// PostAccountContactCodeInput 提供 postAccountContactCode 操作的参数
type PostAccountContactCodeInput struct {
	// Body 提供新账号联系信息的验证载荷
	Body PostAccountContactCodeBody
}

// String 返回省略字段值的类型描述
func (value PostAccountContactCodeInput) String() string { return "api.PostAccountContactCodeInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountContactCodeInput) GoString() string { return value.String() }

// PostAccountContactCode 调用 postAccountContactCode 操作
func (c *Client) PostAccountContactCode(
	ctx context.Context, input PostAccountContactCodeInput,
) (PostAccountContactCodeResponse, error) {
	return Call[PostAccountContactCodeResponse](ctx, c, OpPostAccountContactCode, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountContactResponse 返回数据以完成账号联系人的更改
type PostAccountContactResponse = MutationResult

// PostAccountContactBody 提供载荷以完成账号联系信息的更改
type PostAccountContactBody = VerificationInput

// PostAccountContactInput 提供 postAccountContact 操作的参数
type PostAccountContactInput struct {
	// Body 提供载荷以完成账号联系信息的更改
	Body PostAccountContactBody
}

// String 返回省略字段值的类型描述
func (value PostAccountContactInput) String() string { return "api.PostAccountContactInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountContactInput) GoString() string { return value.String() }

// PostAccountContact 调用 postAccountContact 操作
func (c *Client) PostAccountContact(
	ctx context.Context, input PostAccountContactInput,
) (PostAccountContactResponse, error) {
	return Call[PostAccountContactResponse](ctx, c, OpPostAccountContact, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountTOTPBeginResponse 返回数据以启动第二因素注册使用
type PostAccountTOTPBeginResponse struct {
	// Secret 包含新的基于时间的第二因素注册密钥
	Secret string `json:"secret"`
	// URI 包含认证器注册地址
	URI string `json:"uri"`
}

// String 返回省略字段值的类型描述
func (value PostAccountTOTPBeginResponse) String() string { return "api.PostAccountTOTPBeginResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountTOTPBeginResponse) GoString() string { return value.String() }

// PostAccountTOTPBeginInput 提供 postAccountTotpBegin 操作的参数
type PostAccountTOTPBeginInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAccountTOTPBeginInput) String() string { return "api.PostAccountTOTPBeginInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountTOTPBeginInput) GoString() string { return value.String() }

// PostAccountTOTPBegin 调用 postAccountTotpBegin 操作
func (c *Client) PostAccountTOTPBegin(
	ctx context.Context, input PostAccountTOTPBeginInput,
) (PostAccountTOTPBeginResponse, error) {
	return Call[PostAccountTOTPBeginResponse](ctx, c, OpPostAccountTOTPBegin, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountTOTPConfirmResponse 返回数据以确认第二因素注册
type PostAccountTOTPConfirmResponse struct {
	// RecoveryCodes 包含新发放的一次性恢复码
	RecoveryCodes []string `json:"recovery_codes"`
	// CSRFToken 携带用于受保护操作的浏览器令牌
	CSRFToken string `json:"csrf_token"`
	// User 包含由此操作建立的账号资料
	User AccountUser `json:"user"`
}

// String 返回省略字段值的类型描述
func (value PostAccountTOTPConfirmResponse) String() string {
	return "api.PostAccountTOTPConfirmResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountTOTPConfirmResponse) GoString() string { return value.String() }

// PostAccountTOTPConfirmBody 提供用于确认二次因素登入的载荷信息
type PostAccountTOTPConfirmBody = PostAccountRecoveryCodesBody

// PostAccountTOTPConfirmInput 提供 postAccountTotpConfirm 操作的参数
type PostAccountTOTPConfirmInput struct {
	// Body 提供用于确认二次因素登入的载荷信息
	Body PostAccountTOTPConfirmBody
}

// String 返回省略字段值的类型描述
func (value PostAccountTOTPConfirmInput) String() string { return "api.PostAccountTOTPConfirmInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountTOTPConfirmInput) GoString() string { return value.String() }

// PostAccountTOTPConfirm 调用 postAccountTotpConfirm 操作
func (c *Client) PostAccountTOTPConfirm(
	ctx context.Context, input PostAccountTOTPConfirmInput,
) (PostAccountTOTPConfirmResponse, error) {
	return Call[PostAccountTOTPConfirmResponse](ctx, c, OpPostAccountTOTPConfirm, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAccountTOTPDisableResponse 返回数据以移除账号的第二个因素
type PostAccountTOTPDisableResponse = MutationResult

// PostAccountTOTPDisableBody 提供载荷以移除账号的第二个验证因素
type PostAccountTOTPDisableBody = PostAccountRecoveryCodesBody

// PostAccountTOTPDisableInput 提供 postAccountTotpDisable 操作的参数
type PostAccountTOTPDisableInput struct {
	// Body 提供载荷以移除账号的第二个验证因素
	Body PostAccountTOTPDisableBody
}

// String 返回省略字段值的类型描述
func (value PostAccountTOTPDisableInput) String() string { return "api.PostAccountTOTPDisableInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountTOTPDisableInput) GoString() string { return value.String() }

// PostAccountTOTPDisable 调用 postAccountTotpDisable 操作
func (c *Client) PostAccountTOTPDisable(
	ctx context.Context, input PostAccountTOTPDisableInput,
) (PostAccountTOTPDisableResponse, error) {
	return Call[PostAccountTOTPDisableResponse](ctx, c, OpPostAccountTOTPDisable, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAccountPasskeysResponse 返回账号通行密钥列表的数据
type GetAccountPasskeysResponse struct {
	// Passkeys 列出已注册的没有私有凭据材料的通行密钥
	Passkeys []Passkey `json:"passkeys"`
}

// String 返回省略字段值的类型描述
func (value GetAccountPasskeysResponse) String() string { return "api.GetAccountPasskeysResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountPasskeysResponse) GoString() string { return value.String() }

// GetAccountPasskeysInput 提供 getAccountPasskeys 操作的参数
type GetAccountPasskeysInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAccountPasskeysInput) String() string { return "api.GetAccountPasskeysInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountPasskeysInput) GoString() string { return value.String() }

// GetAccountPasskeys 调用 getAccountPasskeys 操作
func (c *Client) GetAccountPasskeys(
	ctx context.Context, input GetAccountPasskeysInput,
) (GetAccountPasskeysResponse, error) {
	return Call[GetAccountPasskeysResponse](ctx, c, OpGetAccountPasskeys, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountPasskeysBeginResponse 返回用于启动账号通行密钥注册的数据
type PostAccountPasskeysBeginResponse = PasskeyChallenge

// PostAccountPasskeysBeginInput 提供 postAccountPasskeysBegin 操作的参数
type PostAccountPasskeysBeginInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAccountPasskeysBeginInput) String() string {
	return "api.PostAccountPasskeysBeginInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPasskeysBeginInput) GoString() string { return value.String() }

// PostAccountPasskeysBegin 调用 postAccountPasskeysBegin 操作
func (c *Client) PostAccountPasskeysBegin(
	ctx context.Context, input PostAccountPasskeysBeginInput,
) (PostAccountPasskeysBeginResponse, error) {
	return Call[PostAccountPasskeysBeginResponse](ctx, c, OpPostAccountPasskeysBegin, Arguments{
		Params: map[string]string{},
	})
}

// PostAccountPasskeysFinishResponse 返回数据以完成账号通行密钥注册
type PostAccountPasskeysFinishResponse = MutationResult

// PostAccountPasskeysFinishBody 提供载荷以完成账号通行密钥注册
type PostAccountPasskeysFinishBody = PasskeyInput

// PostAccountPasskeysFinishInput 提供 postAccountPasskeysFinish 操作的参数
type PostAccountPasskeysFinishInput struct {
	// Body 提供载荷以完成账号通行密钥注册
	Body PostAccountPasskeysFinishBody
}

// String 返回省略字段值的类型描述
func (value PostAccountPasskeysFinishInput) String() string {
	return "api.PostAccountPasskeysFinishInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAccountPasskeysFinishInput) GoString() string { return value.String() }

// PostAccountPasskeysFinish 调用 postAccountPasskeysFinish 操作
func (c *Client) PostAccountPasskeysFinish(
	ctx context.Context, input PostAccountPasskeysFinishInput,
) (PostAccountPasskeysFinishResponse, error) {
	return Call[PostAccountPasskeysFinishResponse](ctx, c, OpPostAccountPasskeysFinish, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// DeleteAccountPasskeysByIDResponse 返回用于移除账号通行密钥的数据
type DeleteAccountPasskeysByIDResponse = MutationResult

// DeleteAccountPasskeysByIDInput 提供 deleteAccountPasskeysById 操作的参数
type DeleteAccountPasskeysByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAccountPasskeysByIDInput) String() string {
	return "api.DeleteAccountPasskeysByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountPasskeysByIDInput) GoString() string { return value.String() }

// DeleteAccountPasskeysByID 调用 deleteAccountPasskeysById 操作
func (c *Client) DeleteAccountPasskeysByID(
	ctx context.Context, input DeleteAccountPasskeysByIDInput,
) (DeleteAccountPasskeysByIDResponse, error) {
	return Call[DeleteAccountPasskeysByIDResponse](ctx, c, OpDeleteAccountPasskeysByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAccountIdentitiesResponse 返回账号关联的多个平台身份信息
type GetAccountIdentitiesResponse = Page[PlatformIdentity]

// GetAccountIdentitiesQuery 提供该操作的 URL 查询参数
type GetAccountIdentitiesQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAccountIdentitiesQuery) String() string { return "api.GetAccountIdentitiesQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountIdentitiesQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAccountIdentitiesQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAccountIdentitiesInput 提供 getAccountIdentities 操作的参数
type GetAccountIdentitiesInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAccountIdentitiesQuery
}

// String 返回省略字段值的类型描述
func (value GetAccountIdentitiesInput) String() string { return "api.GetAccountIdentitiesInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountIdentitiesInput) GoString() string { return value.String() }

// GetAccountIdentities 调用 getAccountIdentities 操作
func (c *Client) GetAccountIdentities(
	ctx context.Context, input GetAccountIdentitiesInput,
) (GetAccountIdentitiesResponse, error) {
	return Call[GetAccountIdentitiesResponse](ctx, c, OpGetAccountIdentities, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// DeleteAccountIdentitiesByIDResponse 返回数据以解除账号平台身份关联
type DeleteAccountIdentitiesByIDResponse = MutationResult

// DeleteAccountIdentitiesByIDInput 提供 deleteAccountIdentitiesById 操作的参数
type DeleteAccountIdentitiesByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAccountIdentitiesByIDInput) String() string {
	return "api.DeleteAccountIdentitiesByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountIdentitiesByIDInput) GoString() string { return value.String() }

// DeleteAccountIdentitiesByID 调用 deleteAccountIdentitiesById 操作
func (c *Client) DeleteAccountIdentitiesByID(
	ctx context.Context, input DeleteAccountIdentitiesByIDInput,
) (DeleteAccountIdentitiesByIDResponse, error) {
	return Call[DeleteAccountIdentitiesByIDResponse](ctx, c, OpDeleteAccountIdentitiesByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAccountAppsResponse 返回账号应用授权的详细信息页面
type GetAccountAppsResponse = Page[AccountApplication]

// GetAccountAppsQuery 提供该操作的 URL 查询参数
type GetAccountAppsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAccountAppsQuery) String() string { return "api.GetAccountAppsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountAppsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAccountAppsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAccountAppsInput 提供 getAccountApps 操作的参数
type GetAccountAppsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAccountAppsQuery
}

// String 返回省略字段值的类型描述
func (value GetAccountAppsInput) String() string { return "api.GetAccountAppsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAccountAppsInput) GoString() string { return value.String() }

// GetAccountApps 调用 getAccountApps 操作
func (c *Client) GetAccountApps(
	ctx context.Context, input GetAccountAppsInput,
) (GetAccountAppsResponse, error) {
	return Call[GetAccountAppsResponse](ctx, c, OpGetAccountApps, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// DeleteAccountAppsByIDResponse 返回应用授权撤销的数据
type DeleteAccountAppsByIDResponse = MutationResult

// DeleteAccountAppsByIDInput 提供 deleteAccountAppsById 操作的参数
type DeleteAccountAppsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAccountAppsByIDInput) String() string { return "api.DeleteAccountAppsByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAccountAppsByIDInput) GoString() string { return value.String() }

// DeleteAccountAppsByID 调用 deleteAccountAppsById 操作
func (c *Client) DeleteAccountAppsByID(
	ctx context.Context, input DeleteAccountAppsByIDInput,
) (DeleteAccountAppsByIDResponse, error) {
	return Call[DeleteAccountAppsByIDResponse](ctx, c, OpDeleteAccountAppsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetOIDCInteractionByIDResponse 返回浏览器应用授权同意相关的数据
type GetOIDCInteractionByIDResponse = ConsentInteraction

// GetOIDCInteractionByIDInput 提供 getOidcInteractionById 操作的参数
type GetOIDCInteractionByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetOIDCInteractionByIDInput) String() string { return "api.GetOIDCInteractionByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetOIDCInteractionByIDInput) GoString() string { return value.String() }

// GetOIDCInteractionByID 调用 getOidcInteractionById 操作
func (c *Client) GetOIDCInteractionByID(
	ctx context.Context, input GetOIDCInteractionByIDInput,
) (GetOIDCInteractionByIDResponse, error) {
	return Call[GetOIDCInteractionByIDResponse](ctx, c, OpGetOIDCInteractionByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostOIDCInteractionByIDResponse 返回浏览器应用授权同意的数据
type PostOIDCInteractionByIDResponse struct {
	// RedirectURI 查找已验证的授权回调以继续操作
	RedirectURI string `json:"redirect_uri"`
}

// String 返回省略字段值的类型描述
func (value PostOIDCInteractionByIDResponse) String() string {
	return "api.PostOIDCInteractionByIDResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostOIDCInteractionByIDResponse) GoString() string { return value.String() }

// PostOIDCInteractionByIDBody 为浏览器应用的授权同意决策提供载荷
type PostOIDCInteractionByIDBody = PostDeviceInteractionByIDBody

// PostOIDCInteractionByIDInput 提供 postOidcInteractionById 操作的参数
type PostOIDCInteractionByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为浏览器应用的授权同意决策提供载荷
	Body PostOIDCInteractionByIDBody
}

// String 返回省略字段值的类型描述
func (value PostOIDCInteractionByIDInput) String() string { return "api.PostOIDCInteractionByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostOIDCInteractionByIDInput) GoString() string { return value.String() }

// PostOIDCInteractionByID 调用 postOidcInteractionById 操作
func (c *Client) PostOIDCInteractionByID(
	ctx context.Context, input PostOIDCInteractionByIDInput,
) (PostOIDCInteractionByIDResponse, error) {
	return Call[PostOIDCInteractionByIDResponse](ctx, c, OpPostOIDCInteractionByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// GetAdminAuthSessionResponse 返回当前管理员浏览器会话的数据
type GetAdminAuthSessionResponse = SessionResult

// GetAdminAuthSessionInput 提供 getAdminAuthSession 操作的参数
type GetAdminAuthSessionInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAdminAuthSessionInput) String() string { return "api.GetAdminAuthSessionInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuthSessionInput) GoString() string { return value.String() }

// GetAdminAuthSession 调用 getAdminAuthSession 操作
func (c *Client) GetAdminAuthSession(
	ctx context.Context, input GetAdminAuthSessionInput,
) (GetAdminAuthSessionResponse, error) {
	return Call[GetAdminAuthSessionResponse](ctx, c, OpGetAdminAuthSession, Arguments{
		Params: map[string]string{},
	})
}

// PostAdminAuthElevateResponse 返回数据以启动管理员会话提升
type PostAdminAuthElevateResponse = LoginResult

// PostAdminAuthElevateInput 提供 postAdminAuthElevate 操作的参数
type PostAdminAuthElevateInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthElevateInput) String() string { return "api.PostAdminAuthElevateInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthElevateInput) GoString() string { return value.String() }

// PostAdminAuthElevate 调用 postAdminAuthElevate 操作
func (c *Client) PostAdminAuthElevate(
	ctx context.Context, input PostAdminAuthElevateInput,
) (PostAdminAuthElevateResponse, error) {
	return Call[PostAdminAuthElevateResponse](ctx, c, OpPostAdminAuthElevate, Arguments{
		Params: map[string]string{},
	})
}

// PostAdminAuthTOTPResponse 返回管理员提升的二次验证数据
type PostAdminAuthTOTPResponse = LoginResult

// PostAdminAuthTOTPBody 为管理员提升的二次验证提供载荷
type PostAdminAuthTOTPBody = PostAccountRecoveryCodesBody

// PostAdminAuthTOTPInput 提供 postAdminAuthTotp 操作的参数
type PostAdminAuthTOTPInput struct {
	// Body 为管理员提升的二次验证提供载荷
	Body PostAdminAuthTOTPBody
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthTOTPInput) String() string { return "api.PostAdminAuthTOTPInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthTOTPInput) GoString() string { return value.String() }

// PostAdminAuthTOTP 调用 postAdminAuthTotp 操作
func (c *Client) PostAdminAuthTOTP(
	ctx context.Context, input PostAdminAuthTOTPInput,
) (PostAdminAuthTOTPResponse, error) {
	return Call[PostAdminAuthTOTPResponse](ctx, c, OpPostAdminAuthTOTP, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminAuthPasskeyBeginResponse 返回数据以进行通行密钥验证，用于管理员提升操作
type PostAdminAuthPasskeyBeginResponse = PasskeyChallenge

// PostAdminAuthPasskeyBeginInput 提供 postAdminAuthPasskeyBegin 操作的参数
type PostAdminAuthPasskeyBeginInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthPasskeyBeginInput) String() string {
	return "api.PostAdminAuthPasskeyBeginInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthPasskeyBeginInput) GoString() string { return value.String() }

// PostAdminAuthPasskeyBegin 调用 postAdminAuthPasskeyBegin 操作
func (c *Client) PostAdminAuthPasskeyBegin(
	ctx context.Context, input PostAdminAuthPasskeyBeginInput,
) (PostAdminAuthPasskeyBeginResponse, error) {
	return Call[PostAdminAuthPasskeyBeginResponse](ctx, c, OpPostAdminAuthPasskeyBegin, Arguments{
		Params: map[string]string{},
	})
}

// PostAdminAuthPasskeyFinishResponse 返回数据以完成管理员的权限提升所需的通行密钥验证
type PostAdminAuthPasskeyFinishResponse = LoginResult

// PostAdminAuthPasskeyFinishBody 为管理员提升提供载荷以完成通行密钥验证
type PostAdminAuthPasskeyFinishBody = PasskeyInput

// PostAdminAuthPasskeyFinishInput 提供 postAdminAuthPasskeyFinish 操作的参数
type PostAdminAuthPasskeyFinishInput struct {
	// Body 为管理员提升提供载荷以完成通行密钥验证
	Body PostAdminAuthPasskeyFinishBody
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthPasskeyFinishInput) String() string {
	return "api.PostAdminAuthPasskeyFinishInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthPasskeyFinishInput) GoString() string { return value.String() }

// PostAdminAuthPasskeyFinish 调用 postAdminAuthPasskeyFinish 操作
func (c *Client) PostAdminAuthPasskeyFinish(
	ctx context.Context, input PostAdminAuthPasskeyFinishInput,
) (PostAdminAuthPasskeyFinishResponse, error) {
	return Call[PostAdminAuthPasskeyFinishResponse](ctx, c, OpPostAdminAuthPasskeyFinish, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminAuthLogoutResponse 返回数据以终止管理员浏览器的会话
type PostAdminAuthLogoutResponse = LogoutResult

// PostAdminAuthLogoutInput 提供 postAdminAuthLogout 操作的参数
type PostAdminAuthLogoutInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthLogoutInput) String() string { return "api.PostAdminAuthLogoutInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthLogoutInput) GoString() string { return value.String() }

// PostAdminAuthLogout 调用 postAdminAuthLogout 操作
func (c *Client) PostAdminAuthLogout(
	ctx context.Context, input PostAdminAuthLogoutInput,
) (PostAdminAuthLogoutResponse, error) {
	return Call[PostAdminAuthLogoutResponse](ctx, c, OpPostAdminAuthLogout, Arguments{
		Params: map[string]string{},
	})
}

// PostAdminAuthReauthResponse 返回最近一次管理员操作时的身份验证数据
type PostAdminAuthReauthResponse = ReauthenticationResult

// PostAdminAuthReauthBody 为管理员操作提供最近的身份验证载荷
type PostAdminAuthReauthBody = ReauthenticationInput

// PostAdminAuthReauthInput 提供 postAdminAuthReauth 操作的参数
type PostAdminAuthReauthInput struct {
	// Body 为管理员操作提供最近的身份验证载荷
	Body PostAdminAuthReauthBody
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthReauthInput) String() string { return "api.PostAdminAuthReauthInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthReauthInput) GoString() string { return value.String() }

// PostAdminAuthReauth 调用 postAdminAuthReauth 操作
func (c *Client) PostAdminAuthReauth(
	ctx context.Context, input PostAdminAuthReauthInput,
) (PostAdminAuthReauthResponse, error) {
	return Call[PostAdminAuthReauthResponse](ctx, c, OpPostAdminAuthReauth, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminAuthReauthCodeResponse 返回数据以向管理员发送确认码，无需密码
type PostAdminAuthReauthCodeResponse = ContactChallengeResult

// PostAdminAuthReauthCodeBody 为向管理员发送确认码提供载荷，无需密码
type PostAdminAuthReauthCodeBody = ReauthenticationCodeInput

// PostAdminAuthReauthCodeInput 提供 postAdminAuthReauthCode 操作的参数
type PostAdminAuthReauthCodeInput struct {
	// Body 为向管理员发送确认码提供载荷，无需密码
	Body PostAdminAuthReauthCodeBody
}

// String 返回省略字段值的类型描述
func (value PostAdminAuthReauthCodeInput) String() string { return "api.PostAdminAuthReauthCodeInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminAuthReauthCodeInput) GoString() string { return value.String() }

// PostAdminAuthReauthCode 调用 postAdminAuthReauthCode 操作
func (c *Client) PostAdminAuthReauthCode(
	ctx context.Context, input PostAdminAuthReauthCodeInput,
) (PostAdminAuthReauthCodeResponse, error) {
	return Call[PostAdminAuthReauthCodeResponse](ctx, c, OpPostAdminAuthReauthCode, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAdminManagementCredentialsResponse 返回管理凭据列表的数据
type GetAdminManagementCredentialsResponse = Page[ManagementCredential]

// GetAdminManagementCredentialsQuery 提供该操作的 URL 查询参数
type GetAdminManagementCredentialsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminManagementCredentialsQuery) String() string {
	return "api.GetAdminManagementCredentialsQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminManagementCredentialsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminManagementCredentialsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminManagementCredentialsInput 提供 getAdminManagementCredentials 操作的参数
type GetAdminManagementCredentialsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminManagementCredentialsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminManagementCredentialsInput) String() string {
	return "api.GetAdminManagementCredentialsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminManagementCredentialsInput) GoString() string { return value.String() }

// GetAdminManagementCredentials 调用 getAdminManagementCredentials 操作
func (c *Client) GetAdminManagementCredentials(
	ctx context.Context, input GetAdminManagementCredentialsInput,
) (GetAdminManagementCredentialsResponse, error) {
	return Call[GetAdminManagementCredentialsResponse](ctx, c, OpGetAdminManagementCredentials, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminManagementCredentialsResponse 返回用于创建管理凭据的数据
type PostAdminManagementCredentialsResponse struct {
	// Credential 包含已颁发的凭据元数据，不包括其密钥
	Credential ManagementCredential `json:"credential"`
	// ClientSecret 包含新颁发的客户端身份验证密钥
	ClientSecret string `json:"client_secret"`
}

// String 返回省略字段值的类型描述
func (value PostAdminManagementCredentialsResponse) String() string {
	return "api.PostAdminManagementCredentialsResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminManagementCredentialsResponse) GoString() string { return value.String() }

// PostAdminManagementCredentialsBody 提供载荷以创建管理凭据
type PostAdminManagementCredentialsBody = PostAccountPersonalTokensBody

// PostAdminManagementCredentialsInput 提供 postAdminManagementCredentials 操作的参数
type PostAdminManagementCredentialsInput struct {
	// Body 提供载荷以创建管理凭据
	Body PostAdminManagementCredentialsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminManagementCredentialsInput) String() string {
	return "api.PostAdminManagementCredentialsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminManagementCredentialsInput) GoString() string { return value.String() }

// PostAdminManagementCredentials 调用 postAdminManagementCredentials 操作
func (c *Client) PostAdminManagementCredentials(
	ctx context.Context, input PostAdminManagementCredentialsInput,
) (PostAdminManagementCredentialsResponse, error) {
	return Call[PostAdminManagementCredentialsResponse](ctx, c, OpPostAdminManagementCredentials, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminManagementCredentialsByIDRotateResponse 返回用于管理凭据轮换的数据
type PostAdminManagementCredentialsByIDRotateResponse = PostAdminManagementCredentialsResponse

// PostAdminManagementCredentialsByIDRotateInput 提供 postAdminManagementCredentialsByIdRotate 操作的参数
type PostAdminManagementCredentialsByIDRotateInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminManagementCredentialsByIDRotateInput) String() string {
	return "api.PostAdminManagementCredentialsByIDRotateInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminManagementCredentialsByIDRotateInput) GoString() string { return value.String() }

// PostAdminManagementCredentialsByIDRotate 调用 postAdminManagementCredentialsByIdRotate 操作
func (c *Client) PostAdminManagementCredentialsByIDRotate(
	ctx context.Context, input PostAdminManagementCredentialsByIDRotateInput,
) (PostAdminManagementCredentialsByIDRotateResponse, error) {
	return Call[PostAdminManagementCredentialsByIDRotateResponse](ctx, c, OpPostAdminManagementCredentialsByIDRotate, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// DeleteAdminManagementCredentialsByIDResponse 返回用于撤销管理凭据的数据
type DeleteAdminManagementCredentialsByIDResponse = MutationResult

// DeleteAdminManagementCredentialsByIDInput 提供 deleteAdminManagementCredentialsById 操作的参数
type DeleteAdminManagementCredentialsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminManagementCredentialsByIDInput) String() string {
	return "api.DeleteAdminManagementCredentialsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminManagementCredentialsByIDInput) GoString() string { return value.String() }

// DeleteAdminManagementCredentialsByID 调用 deleteAdminManagementCredentialsById 操作
func (c *Client) DeleteAdminManagementCredentialsByID(
	ctx context.Context, input DeleteAdminManagementCredentialsByIDInput,
) (DeleteAdminManagementCredentialsByIDResponse, error) {
	return Call[DeleteAdminManagementCredentialsByIDResponse](ctx, c, OpDeleteAdminManagementCredentialsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAdminStatsResponse 返回管理员控制面板统计数据的数据
type GetAdminStatsResponse = AdminStatistics

// GetAdminStatsQuery 提供该操作的 URL 查询参数
type GetAdminStatsQuery struct {
	// Date 标识选定的报告日期
	Date *string
}

// String 返回省略字段值的类型描述
func (value GetAdminStatsQuery) String() string { return "api.GetAdminStatsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminStatsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminStatsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "date", query.Date)
	return values
}

// GetAdminStatsInput 提供 getAdminStats 操作的参数
type GetAdminStatsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminStatsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminStatsInput) String() string { return "api.GetAdminStatsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminStatsInput) GoString() string { return value.String() }

// GetAdminStats 调用 getAdminStats 操作
func (c *Client) GetAdminStats(
	ctx context.Context, input GetAdminStatsInput,
) (GetAdminStatsResponse, error) {
	return Call[GetAdminStatsResponse](ctx, c, OpGetAdminStats, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// GetAdminMiniProgramsResponse 返回包含提供方可用性的平台连接页面
type GetAdminMiniProgramsResponse = MiniProgramConnectionPage

// GetAdminMiniProgramsSort 选择按注册时间或显示名称进行排序
type GetAdminMiniProgramsSort string

const (
	// GetAdminMiniProgramsSortNewest 选择 newest 选项
	GetAdminMiniProgramsSortNewest GetAdminMiniProgramsSort = "newest"
	// GetAdminMiniProgramsSortOldest 选择 oldest 选项
	GetAdminMiniProgramsSortOldest GetAdminMiniProgramsSort = "oldest"
	// GetAdminMiniProgramsSortNameAscending 选择 name_ascending 选项
	GetAdminMiniProgramsSortNameAscending GetAdminMiniProgramsSort = "name_ascending"
	// GetAdminMiniProgramsSortNameDescending 选择 name_descending 选项
	GetAdminMiniProgramsSortNameDescending GetAdminMiniProgramsSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminMiniProgramsSort) String() string { return "api.GetAdminMiniProgramsSort" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminMiniProgramsSort) GoString() string { return value.String() }

// GetAdminMiniProgramsPlatform 根据外部身份平台过滤连接
type GetAdminMiniProgramsPlatform string

const (
	// GetAdminMiniProgramsPlatformWechat 选择 wechat 选项
	GetAdminMiniProgramsPlatformWechat GetAdminMiniProgramsPlatform = "wechat"
	// GetAdminMiniProgramsPlatformAlipay 选择 alipay 选项
	GetAdminMiniProgramsPlatformAlipay GetAdminMiniProgramsPlatform = "alipay"
)

// String 返回省略字段值的类型描述
func (value GetAdminMiniProgramsPlatform) String() string { return "api.GetAdminMiniProgramsPlatform" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminMiniProgramsPlatform) GoString() string { return value.String() }

// GetAdminMiniProgramsQuery 提供该操作的 URL 查询参数
type GetAdminMiniProgramsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供最多 200 个字符的字面搜索词
	Q *string
	// Sort 选择按注册时间或显示名称进行排序
	Sort *GetAdminMiniProgramsSort
	// PageSize 选择页面大小为 25、50 或 100 个连接
	PageSize *int64
	// Platform 根据外部身份平台过滤连接
	Platform *GetAdminMiniProgramsPlatform
}

// String 返回省略字段值的类型描述
func (value GetAdminMiniProgramsQuery) String() string { return "api.GetAdminMiniProgramsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminMiniProgramsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminMiniProgramsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	if query.Platform != nil {
		values.Set("platform", string(*query.Platform))
	}
	return values
}

// GetAdminMiniProgramsInput 提供 getAdminMiniPrograms 操作的参数
type GetAdminMiniProgramsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminMiniProgramsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminMiniProgramsInput) String() string { return "api.GetAdminMiniProgramsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminMiniProgramsInput) GoString() string { return value.String() }

// GetAdminMiniPrograms 调用 getAdminMiniPrograms 操作
func (c *Client) GetAdminMiniPrograms(
	ctx context.Context, input GetAdminMiniProgramsInput,
) (GetAdminMiniProgramsResponse, error) {
	return Call[GetAdminMiniProgramsResponse](ctx, c, OpGetAdminMiniPrograms, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminMiniProgramsResponse 返回数据以创建委托平台连接
type PostAdminMiniProgramsResponse = MiniProgramConnection

// PostAdminMiniProgramsBody 提供载荷以创建委托平台连接
type PostAdminMiniProgramsBody struct {
	// Platform 选择外部小程序身份平台
	Platform string `json:"platform"`
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Name 包含此资源的显示标签
	Name string `json:"name"`
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsBody) String() string { return "api.PostAdminMiniProgramsBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsBody) GoString() string { return value.String() }

// PostAdminMiniProgramsInput 提供 postAdminMiniPrograms 操作的参数
type PostAdminMiniProgramsInput struct {
	// Body 提供载荷以创建委托平台连接
	Body PostAdminMiniProgramsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsInput) String() string { return "api.PostAdminMiniProgramsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsInput) GoString() string { return value.String() }

// PostAdminMiniPrograms 调用 postAdminMiniPrograms 操作
func (c *Client) PostAdminMiniPrograms(
	ctx context.Context, input PostAdminMiniProgramsInput,
) (PostAdminMiniProgramsResponse, error) {
	return Call[PostAdminMiniProgramsResponse](ctx, c, OpPostAdminMiniPrograms, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminMiniProgramsByIDAuthorizeResponse 返回用于启动委托平台授权的数据
type PostAdminMiniProgramsByIDAuthorizeResponse struct {
	// AuthorizationURL 定位平台授权启动流程
	AuthorizationURL string `json:"authorization_url"`
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt string `json:"expires_at"`
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsByIDAuthorizeResponse) String() string {
	return "api.PostAdminMiniProgramsByIDAuthorizeResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsByIDAuthorizeResponse) GoString() string { return value.String() }

// PostAdminMiniProgramsByIDAuthorizeInput 提供 postAdminMiniProgramsByIdAuthorize 操作的参数
type PostAdminMiniProgramsByIDAuthorizeInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsByIDAuthorizeInput) String() string {
	return "api.PostAdminMiniProgramsByIDAuthorizeInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsByIDAuthorizeInput) GoString() string { return value.String() }

// PostAdminMiniProgramsByIDAuthorize 调用 postAdminMiniProgramsByIdAuthorize 操作
func (c *Client) PostAdminMiniProgramsByIDAuthorize(
	ctx context.Context, input PostAdminMiniProgramsByIDAuthorizeInput,
) (PostAdminMiniProgramsByIDAuthorizeResponse, error) {
	return Call[PostAdminMiniProgramsByIDAuthorizeResponse](ctx, c, OpPostAdminMiniProgramsByIDAuthorize, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAdminMiniProgramsByIDActivateResponse 返回数据以激活平台连接
type PostAdminMiniProgramsByIDActivateResponse = MutationResult

// PostAdminMiniProgramsByIDActivateBody 提供激活平台连接的载荷
type PostAdminMiniProgramsByIDActivateBody struct {
	// AppID 标识已与外部平台注册的应用
	AppID string `json:"app_id"`
	// AuthorityEpoch 标识当前连接权限版本
	AuthorityEpoch int64 `json:"authority_epoch"`
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsByIDActivateBody) String() string {
	return "api.PostAdminMiniProgramsByIDActivateBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsByIDActivateBody) GoString() string { return value.String() }

// PostAdminMiniProgramsByIDActivateInput 提供 postAdminMiniProgramsByIdActivate 操作的参数
type PostAdminMiniProgramsByIDActivateInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 提供激活平台连接的载荷
	Body PostAdminMiniProgramsByIDActivateBody
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsByIDActivateInput) String() string {
	return "api.PostAdminMiniProgramsByIDActivateInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsByIDActivateInput) GoString() string { return value.String() }

// PostAdminMiniProgramsByIDActivate 调用 postAdminMiniProgramsByIdActivate 操作
func (c *Client) PostAdminMiniProgramsByIDActivate(
	ctx context.Context, input PostAdminMiniProgramsByIDActivateInput,
) (PostAdminMiniProgramsByIDActivateResponse, error) {
	return Call[PostAdminMiniProgramsByIDActivateResponse](ctx, c, OpPostAdminMiniProgramsByIDActivate, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// PostAdminMiniProgramsByIDDisconnectResponse 返回用于撤销平台连接的数据
type PostAdminMiniProgramsByIDDisconnectResponse = MutationResult

// PostAdminMiniProgramsByIDDisconnectInput 提供 postAdminMiniProgramsByIdDisconnect 操作的参数
type PostAdminMiniProgramsByIDDisconnectInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminMiniProgramsByIDDisconnectInput) String() string {
	return "api.PostAdminMiniProgramsByIDDisconnectInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminMiniProgramsByIDDisconnectInput) GoString() string { return value.String() }

// PostAdminMiniProgramsByIDDisconnect 调用 postAdminMiniProgramsByIdDisconnect 操作
func (c *Client) PostAdminMiniProgramsByIDDisconnect(
	ctx context.Context, input PostAdminMiniProgramsByIDDisconnectInput,
) (PostAdminMiniProgramsByIDDisconnectResponse, error) {
	return Call[PostAdminMiniProgramsByIDDisconnectResponse](ctx, c, OpPostAdminMiniProgramsByIDDisconnect, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// DeleteAdminMiniProgramsByIDResponse 返回数据以移除平台连接
type DeleteAdminMiniProgramsByIDResponse = MutationResult

// DeleteAdminMiniProgramsByIDInput 提供 deleteAdminMiniProgramsById 操作的参数
type DeleteAdminMiniProgramsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminMiniProgramsByIDInput) String() string {
	return "api.DeleteAdminMiniProgramsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminMiniProgramsByIDInput) GoString() string { return value.String() }

// DeleteAdminMiniProgramsByID 调用 deleteAdminMiniProgramsById 操作
func (c *Client) DeleteAdminMiniProgramsByID(
	ctx context.Context, input DeleteAdminMiniProgramsByIDInput,
) (DeleteAdminMiniProgramsByIDResponse, error) {
	return Call[DeleteAdminMiniProgramsByIDResponse](ctx, c, OpDeleteAdminMiniProgramsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAdminSigningKeysResponse 返回与令牌签名密钥元数据相关的数据
type GetAdminSigningKeysResponse struct {
	// ActiveKID 标识当前的签名密钥
	ActiveKID string `json:"active_kid"`
	// Keys 列出令牌验证密钥元数据
	Keys []GetAdminSigningKeysResponseKeysItem `json:"keys"`
}

// String 返回省略字段值的类型描述
func (value GetAdminSigningKeysResponse) String() string { return "api.GetAdminSigningKeysResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminSigningKeysResponse) GoString() string { return value.String() }

// GetAdminSigningKeysResponseKeysItem 描述 GetAdminSigningKeysResponse 的 keys 字段值 中的一项
type GetAdminSigningKeysResponseKeysItem struct {
	// KID 标识令牌验证密钥
	KID string `json:"kid"`
	// Active 报告密钥当前是否用于签名
	Active bool `json:"active"`
	// Algorithm 标识令牌签名算法
	Algorithm string `json:"algorithm"`
}

// String 返回省略字段值的类型描述
func (value GetAdminSigningKeysResponseKeysItem) String() string {
	return "api.GetAdminSigningKeysResponseKeysItem"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminSigningKeysResponseKeysItem) GoString() string { return value.String() }

// GetAdminSigningKeysInput 提供 getAdminSigningKeys 操作的参数
type GetAdminSigningKeysInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAdminSigningKeysInput) String() string { return "api.GetAdminSigningKeysInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminSigningKeysInput) GoString() string { return value.String() }

// GetAdminSigningKeys 调用 getAdminSigningKeys 操作
func (c *Client) GetAdminSigningKeys(
	ctx context.Context, input GetAdminSigningKeysInput,
) (GetAdminSigningKeysResponse, error) {
	return Call[GetAdminSigningKeysResponse](ctx, c, OpGetAdminSigningKeys, Arguments{
		Params: map[string]string{},
	})
}

// PostAdminSigningKeysReloadResponse 返回数据以重新加载令牌签名密钥
type PostAdminSigningKeysReloadResponse = GetAdminSigningKeysResponse

// PostAdminSigningKeysReloadInput 提供 postAdminSigningKeysReload 操作的参数
type PostAdminSigningKeysReloadInput struct {
}

// String 返回省略字段值的类型描述
func (value PostAdminSigningKeysReloadInput) String() string {
	return "api.PostAdminSigningKeysReloadInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminSigningKeysReloadInput) GoString() string { return value.String() }

// PostAdminSigningKeysReload 调用 postAdminSigningKeysReload 操作
func (c *Client) PostAdminSigningKeysReload(
	ctx context.Context, input PostAdminSigningKeysReloadInput,
) (PostAdminSigningKeysReloadResponse, error) {
	return Call[PostAdminSigningKeysReloadResponse](ctx, c, OpPostAdminSigningKeysReload, Arguments{
		Params: map[string]string{},
	})
}

// GetAdminInvitationsResponse 返回活跃账号邀请的页面
type GetAdminInvitationsResponse = Page[AdminInvitation]

// GetAdminInvitationsQuery 提供该操作的 URL 查询参数
type GetAdminInvitationsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminInvitationsQuery) String() string { return "api.GetAdminInvitationsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminInvitationsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminInvitationsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminInvitationsInput 提供 getAdminInvitations 操作的参数
type GetAdminInvitationsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminInvitationsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminInvitationsInput) String() string { return "api.GetAdminInvitationsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminInvitationsInput) GoString() string { return value.String() }

// GetAdminInvitations 调用 getAdminInvitations 操作
func (c *Client) GetAdminInvitations(
	ctx context.Context, input GetAdminInvitationsInput,
) (GetAdminInvitationsResponse, error) {
	return Call[GetAdminInvitationsResponse](ctx, c, OpGetAdminInvitations, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminInvitationsResponse 返回账号邀请的投递数据
type PostAdminInvitationsResponse = QueuedResult

// PostAdminInvitationsBody 提供账号邀请的载荷信息以进行投递
type PostAdminInvitationsBody struct {
	// Email 包含账号电子邮件地址
	Email string `json:"email"`
	// DisplayName 包含界面中显示的名称
	DisplayName *string `json:"display_name,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAdminInvitationsBody) String() string { return "api.PostAdminInvitationsBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminInvitationsBody) GoString() string { return value.String() }

// PostAdminInvitationsInput 提供 postAdminInvitations 操作的参数
type PostAdminInvitationsInput struct {
	// Body 提供账号邀请的载荷信息以进行投递
	Body PostAdminInvitationsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminInvitationsInput) String() string { return "api.PostAdminInvitationsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminInvitationsInput) GoString() string { return value.String() }

// PostAdminInvitations 调用 postAdminInvitations 操作
func (c *Client) PostAdminInvitations(
	ctx context.Context, input PostAdminInvitationsInput,
) (PostAdminInvitationsResponse, error) {
	return Call[PostAdminInvitationsResponse](ctx, c, OpPostAdminInvitations, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// DeleteAdminInvitationsByIDResponse 确认撤销了一个活跃的账号邀请
type DeleteAdminInvitationsByIDResponse = MutationResult

// DeleteAdminInvitationsByIDInput 提供 deleteAdminInvitationsById 操作的参数
type DeleteAdminInvitationsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminInvitationsByIDInput) String() string {
	return "api.DeleteAdminInvitationsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminInvitationsByIDInput) GoString() string { return value.String() }

// DeleteAdminInvitationsByID 调用 deleteAdminInvitationsById 操作
func (c *Client) DeleteAdminInvitationsByID(
	ctx context.Context, input DeleteAdminInvitationsByIDInput,
) (DeleteAdminInvitationsByIDResponse, error) {
	return Call[DeleteAdminInvitationsByIDResponse](ctx, c, OpDeleteAdminInvitationsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAdminUsersByUIDPasswordLinkResponse 返回账号密码重置链接的数据以供投递
type PostAdminUsersByUIDPasswordLinkResponse = QueuedResult

// PostAdminUsersByUIDPasswordLinkInput 提供 postAdminUsersByUidPasswordLink 操作的参数
type PostAdminUsersByUIDPasswordLinkInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDPasswordLinkInput) String() string {
	return "api.PostAdminUsersByUIDPasswordLinkInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDPasswordLinkInput) GoString() string { return value.String() }

// PostAdminUsersByUIDPasswordLink 调用 postAdminUsersByUidPasswordLink 操作
func (c *Client) PostAdminUsersByUIDPasswordLink(
	ctx context.Context, input PostAdminUsersByUIDPasswordLinkInput,
) (PostAdminUsersByUIDPasswordLinkResponse, error) {
	return Call[PostAdminUsersByUIDPasswordLinkResponse](ctx, c, OpPostAdminUsersByUIDPasswordLink, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminPlatformsResponse 返回平台连接器目录的数据
type GetAdminPlatformsResponse = ConnectorCatalogue

// GetAdminPlatformsSort 选择连接器页面的注册或名称顺序
type GetAdminPlatformsSort string

const (
	// GetAdminPlatformsSortNewest 选择 newest 选项
	GetAdminPlatformsSortNewest GetAdminPlatformsSort = "newest"
	// GetAdminPlatformsSortOldest 选择 oldest 选项
	GetAdminPlatformsSortOldest GetAdminPlatformsSort = "oldest"
	// GetAdminPlatformsSortNameAscending 选择 name_ascending 选项
	GetAdminPlatformsSortNameAscending GetAdminPlatformsSort = "name_ascending"
	// GetAdminPlatformsSortNameDescending 选择 name_descending 选项
	GetAdminPlatformsSortNameDescending GetAdminPlatformsSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminPlatformsSort) String() string { return "api.GetAdminPlatformsSort" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminPlatformsSort) GoString() string { return value.String() }

// GetAdminPlatformsQuery 提供该操作的 URL 查询参数
type GetAdminPlatformsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供连接器名称或标识符的搜索功能
	Q *string
	// Sort 选择连接器页面的注册或名称顺序
	Sort *GetAdminPlatformsSort
	// PageSize 选择页面大小为 25、50 或 100 个连接器
	PageSize *int64
	// Capability 根据能力筛选连接器行
	Capability *string
	// Enabled 根据活跃状态过滤连接器行
	Enabled *bool
	// IDs 选择最多 100 个由逗号分隔的精确连接器标识符
	IDs *string
}

// String 返回省略字段值的类型描述
func (value GetAdminPlatformsQuery) String() string { return "api.GetAdminPlatformsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminPlatformsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminPlatformsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	setQuery(values, "capability", query.Capability)
	setQuery(values, "enabled", query.Enabled)
	setQuery(values, "ids", query.IDs)
	return values
}

// GetAdminPlatformsInput 提供 getAdminPlatforms 操作的参数
type GetAdminPlatformsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminPlatformsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminPlatformsInput) String() string { return "api.GetAdminPlatformsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminPlatformsInput) GoString() string { return value.String() }

// GetAdminPlatforms 调用 getAdminPlatforms 操作
func (c *Client) GetAdminPlatforms(
	ctx context.Context, input GetAdminPlatformsInput,
) (GetAdminPlatformsResponse, error) {
	return Call[GetAdminPlatformsResponse](ctx, c, OpGetAdminPlatforms, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminPlatformsResponse 返回数据以创建平台连接器
type PostAdminPlatformsResponse = Connector

// PostAdminPlatformsBody 提供载荷以创建平台连接器
type PostAdminPlatformsBody = ConnectorInput

// PostAdminPlatformsInput 提供 postAdminPlatforms 操作的参数
type PostAdminPlatformsInput struct {
	// Body 提供载荷以创建平台连接器
	Body PostAdminPlatformsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminPlatformsInput) String() string { return "api.PostAdminPlatformsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminPlatformsInput) GoString() string { return value.String() }

// PostAdminPlatforms 调用 postAdminPlatforms 操作
func (c *Client) PostAdminPlatforms(
	ctx context.Context, input PostAdminPlatformsInput,
) (PostAdminPlatformsResponse, error) {
	return Call[PostAdminPlatformsResponse](ctx, c, OpPostAdminPlatforms, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PatchAdminPlatformsByIDResponse 返回平台连接器更新所需的数据
type PatchAdminPlatformsByIDResponse = Connector

// PatchAdminPlatformsByIDBody 为平台连接器更新提供载荷信息
type PatchAdminPlatformsByIDBody = ConnectorInput

// PatchAdminPlatformsByIDInput 提供 patchAdminPlatformsById 操作的参数
type PatchAdminPlatformsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为平台连接器更新提供载荷信息
	Body PatchAdminPlatformsByIDBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminPlatformsByIDInput) String() string { return "api.PatchAdminPlatformsByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminPlatformsByIDInput) GoString() string { return value.String() }

// PatchAdminPlatformsByID 调用 patchAdminPlatformsById 操作
func (c *Client) PatchAdminPlatformsByID(
	ctx context.Context, input PatchAdminPlatformsByIDInput,
) (PatchAdminPlatformsByIDResponse, error) {
	return Call[PatchAdminPlatformsByIDResponse](ctx, c, OpPatchAdminPlatformsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// DeleteAdminPlatformsByIDResponse 返回数据以移除平台连接器
type DeleteAdminPlatformsByIDResponse = MutationResult

// DeleteAdminPlatformsByIDBody 提供平台连接器的载荷信息
type DeleteAdminPlatformsByIDBody struct {
	// Revision 标识当前资源版本
	Revision int64 `json:"revision"`
}

// String 返回省略字段值的类型描述
func (value DeleteAdminPlatformsByIDBody) String() string { return "api.DeleteAdminPlatformsByIDBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminPlatformsByIDBody) GoString() string { return value.String() }

// DeleteAdminPlatformsByIDInput 提供 deleteAdminPlatformsById 操作的参数
type DeleteAdminPlatformsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 提供平台连接器的载荷信息
	Body DeleteAdminPlatformsByIDBody
}

// String 返回省略字段值的类型描述
func (value DeleteAdminPlatformsByIDInput) String() string {
	return "api.DeleteAdminPlatformsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminPlatformsByIDInput) GoString() string { return value.String() }

// DeleteAdminPlatformsByID 调用 deleteAdminPlatformsById 操作
func (c *Client) DeleteAdminPlatformsByID(
	ctx context.Context, input DeleteAdminPlatformsByIDInput,
) (DeleteAdminPlatformsByIDResponse, error) {
	return Call[DeleteAdminPlatformsByIDResponse](ctx, c, OpDeleteAdminPlatformsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// GetAdminConnectorsResponse 返回服务连接器目录的数据
type GetAdminConnectorsResponse = ConnectorCatalogue

// GetAdminConnectorsSort 选择连接器页面的注册或名称顺序
type GetAdminConnectorsSort string

const (
	// GetAdminConnectorsSortNewest 选择 newest 选项
	GetAdminConnectorsSortNewest GetAdminConnectorsSort = "newest"
	// GetAdminConnectorsSortOldest 选择 oldest 选项
	GetAdminConnectorsSortOldest GetAdminConnectorsSort = "oldest"
	// GetAdminConnectorsSortNameAscending 选择 name_ascending 选项
	GetAdminConnectorsSortNameAscending GetAdminConnectorsSort = "name_ascending"
	// GetAdminConnectorsSortNameDescending 选择 name_descending 选项
	GetAdminConnectorsSortNameDescending GetAdminConnectorsSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminConnectorsSort) String() string { return "api.GetAdminConnectorsSort" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminConnectorsSort) GoString() string { return value.String() }

// GetAdminConnectorsCategory 选择目录中显示的能力组
type GetAdminConnectorsCategory string

const (
	// GetAdminConnectorsCategoryAll 选择 all 选项
	GetAdminConnectorsCategoryAll GetAdminConnectorsCategory = "all"
	// GetAdminConnectorsCategoryMessaging 选择 messaging 选项
	GetAdminConnectorsCategoryMessaging GetAdminConnectorsCategory = "messaging"
	// GetAdminConnectorsCategorySecurity 选择 security 选项
	GetAdminConnectorsCategorySecurity GetAdminConnectorsCategory = "security"
	// GetAdminConnectorsCategoryStorage 选择 storage 选项
	GetAdminConnectorsCategoryStorage GetAdminConnectorsCategory = "storage"
	// GetAdminConnectorsCategoryEvents 选择 events 选项
	GetAdminConnectorsCategoryEvents GetAdminConnectorsCategory = "events"
)

// String 返回省略字段值的类型描述
func (value GetAdminConnectorsCategory) String() string { return "api.GetAdminConnectorsCategory" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminConnectorsCategory) GoString() string { return value.String() }

// GetAdminConnectorsQuery 提供该操作的 URL 查询参数
type GetAdminConnectorsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供连接器名称或标识符的搜索功能
	Q *string
	// Sort 选择连接器页面的注册或名称顺序
	Sort *GetAdminConnectorsSort
	// PageSize 选择页面大小为 25、50 或 100 个连接器
	PageSize *int64
	// Capability 根据能力筛选连接器行
	Capability *string
	// Enabled 根据活跃状态过滤连接器行
	Enabled *bool
	// IDs 选择最多 100 个由逗号分隔的精确连接器标识符
	IDs *string
	// Category 选择目录中显示的能力组
	Category *GetAdminConnectorsCategory
}

// String 返回省略字段值的类型描述
func (value GetAdminConnectorsQuery) String() string { return "api.GetAdminConnectorsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminConnectorsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminConnectorsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	setQuery(values, "capability", query.Capability)
	setQuery(values, "enabled", query.Enabled)
	setQuery(values, "ids", query.IDs)
	if query.Category != nil {
		values.Set("category", string(*query.Category))
	}
	return values
}

// GetAdminConnectorsInput 提供 getAdminConnectors 操作的参数
type GetAdminConnectorsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminConnectorsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminConnectorsInput) String() string { return "api.GetAdminConnectorsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminConnectorsInput) GoString() string { return value.String() }

// GetAdminConnectors 调用 getAdminConnectors 操作
func (c *Client) GetAdminConnectors(
	ctx context.Context, input GetAdminConnectorsInput,
) (GetAdminConnectorsResponse, error) {
	return Call[GetAdminConnectorsResponse](ctx, c, OpGetAdminConnectors, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminConnectorsResponse 返回数据以创建服务连接器
type PostAdminConnectorsResponse = Connector

// PostAdminConnectorsBody 提供载荷以创建服务连接器
type PostAdminConnectorsBody = ConnectorInput

// PostAdminConnectorsInput 提供 postAdminConnectors 操作的参数
type PostAdminConnectorsInput struct {
	// Body 提供载荷以创建服务连接器
	Body PostAdminConnectorsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminConnectorsInput) String() string { return "api.PostAdminConnectorsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminConnectorsInput) GoString() string { return value.String() }

// PostAdminConnectors 调用 postAdminConnectors 操作
func (c *Client) PostAdminConnectors(
	ctx context.Context, input PostAdminConnectorsInput,
) (PostAdminConnectorsResponse, error) {
	return Call[PostAdminConnectorsResponse](ctx, c, OpPostAdminConnectors, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PatchAdminConnectorsByIDResponse 返回服务连接器更新所需的数据
type PatchAdminConnectorsByIDResponse = Connector

// PatchAdminConnectorsByIDBody 为服务连接器更新提供载荷
type PatchAdminConnectorsByIDBody = ConnectorInput

// PatchAdminConnectorsByIDInput 提供 patchAdminConnectorsById 操作的参数
type PatchAdminConnectorsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为服务连接器更新提供载荷
	Body PatchAdminConnectorsByIDBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminConnectorsByIDInput) String() string {
	return "api.PatchAdminConnectorsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminConnectorsByIDInput) GoString() string { return value.String() }

// PatchAdminConnectorsByID 调用 patchAdminConnectorsById 操作
func (c *Client) PatchAdminConnectorsByID(
	ctx context.Context, input PatchAdminConnectorsByIDInput,
) (PatchAdminConnectorsByIDResponse, error) {
	return Call[PatchAdminConnectorsByIDResponse](ctx, c, OpPatchAdminConnectorsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// DeleteAdminConnectorsByIDResponse 返回数据以移除服务连接器
type DeleteAdminConnectorsByIDResponse = MutationResult

// DeleteAdminConnectorsByIDBody 提供服务连接器的载荷以进行移除
type DeleteAdminConnectorsByIDBody = DeleteAdminPlatformsByIDBody

// DeleteAdminConnectorsByIDInput 提供 deleteAdminConnectorsById 操作的参数
type DeleteAdminConnectorsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 提供服务连接器的载荷以进行移除
	Body DeleteAdminConnectorsByIDBody
}

// String 返回省略字段值的类型描述
func (value DeleteAdminConnectorsByIDInput) String() string {
	return "api.DeleteAdminConnectorsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminConnectorsByIDInput) GoString() string { return value.String() }

// DeleteAdminConnectorsByID 调用 deleteAdminConnectorsById 操作
func (c *Client) DeleteAdminConnectorsByID(
	ctx context.Context, input DeleteAdminConnectorsByIDInput,
) (DeleteAdminConnectorsByIDResponse, error) {
	return Call[DeleteAdminConnectorsByIDResponse](ctx, c, OpDeleteAdminConnectorsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// PostAdminConnectorsByIDTestResponse 返回服务连接器测试投递的数据
type PostAdminConnectorsByIDTestResponse = QueuedResult

// PostAdminConnectorsByIDTestInput 提供 postAdminConnectorsByIdTest 操作的参数
type PostAdminConnectorsByIDTestInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminConnectorsByIDTestInput) String() string {
	return "api.PostAdminConnectorsByIDTestInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminConnectorsByIDTestInput) GoString() string { return value.String() }

// PostAdminConnectorsByIDTest 调用 postAdminConnectorsByIdTest 操作
func (c *Client) PostAdminConnectorsByIDTest(
	ctx context.Context, input PostAdminConnectorsByIDTestInput,
) (PostAdminConnectorsByIDTestResponse, error) {
	return Call[PostAdminConnectorsByIDTestResponse](ctx, c, OpPostAdminConnectorsByIDTest, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAdminDeliveriesResponse 返回用于通知投递页面的数据
type GetAdminDeliveriesResponse = Page[Delivery]

// GetAdminDeliveriesQuery 提供该操作的 URL 查询参数
type GetAdminDeliveriesQuery struct {
	// Page 标识请求的页码
	Page *int64
	// EndpointID 根据目的地标识符过滤交付项
	EndpointID *string
	// State 根据当前状态过滤交付项
	State *string
}

// String 返回省略字段值的类型描述
func (value GetAdminDeliveriesQuery) String() string { return "api.GetAdminDeliveriesQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDeliveriesQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminDeliveriesQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "endpoint_id", query.EndpointID)
	setQuery(values, "state", query.State)
	return values
}

// GetAdminDeliveriesInput 提供 getAdminDeliveries 操作的参数
type GetAdminDeliveriesInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminDeliveriesQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminDeliveriesInput) String() string { return "api.GetAdminDeliveriesInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDeliveriesInput) GoString() string { return value.String() }

// GetAdminDeliveries 调用 getAdminDeliveries 操作
func (c *Client) GetAdminDeliveries(
	ctx context.Context, input GetAdminDeliveriesInput,
) (GetAdminDeliveriesResponse, error) {
	return Call[GetAdminDeliveriesResponse](ctx, c, OpGetAdminDeliveries, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminDeliveriesByIDRetryResponse 返回数据以重试通知投递
type PostAdminDeliveriesByIDRetryResponse = QueuedResult

// PostAdminDeliveriesByIDRetryInput 提供 postAdminDeliveriesByIdRetry 操作的参数
type PostAdminDeliveriesByIDRetryInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminDeliveriesByIDRetryInput) String() string {
	return "api.PostAdminDeliveriesByIDRetryInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminDeliveriesByIDRetryInput) GoString() string { return value.String() }

// PostAdminDeliveriesByIDRetry 调用 postAdminDeliveriesByIdRetry 操作
func (c *Client) PostAdminDeliveriesByIDRetry(
	ctx context.Context, input PostAdminDeliveriesByIDRetryInput,
) (PostAdminDeliveriesByIDRetryResponse, error) {
	return Call[PostAdminDeliveriesByIDRetryResponse](ctx, c, OpPostAdminDeliveriesByIDRetry, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAdminNotificationsTestResponse 返回电子邮件通知测试投递的数据
type PostAdminNotificationsTestResponse = QueuedResult

// PostAdminNotificationsTestBody 为电子邮件通知测试投递提供载荷内容
type PostAdminNotificationsTestBody struct {
	// ConnectorID 选择用于测试投递的连接器
	ConnectorID *string `json:"connector_id,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAdminNotificationsTestBody) String() string {
	return "api.PostAdminNotificationsTestBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminNotificationsTestBody) GoString() string { return value.String() }

// PostAdminNotificationsTestInput 提供 postAdminNotificationsTest 操作的参数
type PostAdminNotificationsTestInput struct {
	// Body 为电子邮件通知测试投递提供载荷内容
	Body PostAdminNotificationsTestBody
}

// String 返回省略字段值的类型描述
func (value PostAdminNotificationsTestInput) String() string {
	return "api.PostAdminNotificationsTestInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminNotificationsTestInput) GoString() string { return value.String() }

// PostAdminNotificationsTest 调用 postAdminNotificationsTest 操作
func (c *Client) PostAdminNotificationsTest(
	ctx context.Context, input PostAdminNotificationsTestInput,
) (PostAdminNotificationsTestResponse, error) {
	return Call[PostAdminNotificationsTestResponse](ctx, c, OpPostAdminNotificationsTest, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminNotificationsSMSTestResponse 返回短信通知测试投递的数据
type PostAdminNotificationsSMSTestResponse = QueuedResult

// PostAdminNotificationsSMSTestBody 为短信通知测试投递提供载荷内容
type PostAdminNotificationsSMSTestBody = PostAdminNotificationsTestBody

// PostAdminNotificationsSMSTestInput 提供 postAdminNotificationsSmsTest 操作的参数
type PostAdminNotificationsSMSTestInput struct {
	// Body 为短信通知测试投递提供载荷内容
	Body PostAdminNotificationsSMSTestBody
}

// String 返回省略字段值的类型描述
func (value PostAdminNotificationsSMSTestInput) String() string {
	return "api.PostAdminNotificationsSMSTestInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminNotificationsSMSTestInput) GoString() string { return value.String() }

// PostAdminNotificationsSMSTest 调用 postAdminNotificationsSmsTest 操作
func (c *Client) PostAdminNotificationsSMSTest(
	ctx context.Context, input PostAdminNotificationsSMSTestInput,
) (PostAdminNotificationsSMSTestResponse, error) {
	return Call[PostAdminNotificationsSMSTestResponse](ctx, c, OpPostAdminNotificationsSMSTest, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAdminSettingsResponse 返回可编辑实例设置的数据
type GetAdminSettingsResponse = InstanceSettings

// GetAdminSettingsInput 提供 getAdminSettings 操作的参数
type GetAdminSettingsInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAdminSettingsInput) String() string { return "api.GetAdminSettingsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminSettingsInput) GoString() string { return value.String() }

// GetAdminSettings 调用 getAdminSettings 操作
func (c *Client) GetAdminSettings(
	ctx context.Context, input GetAdminSettingsInput,
) (GetAdminSettingsResponse, error) {
	return Call[GetAdminSettingsResponse](ctx, c, OpGetAdminSettings, Arguments{
		Params: map[string]string{},
	})
}

// GetAdminDynamicClientsResponse 返回已发现的应用列表的数据
type GetAdminDynamicClientsResponse = Page[DynamicApplication]

// GetAdminDynamicClientsQuery 提供该操作的 URL 查询参数
type GetAdminDynamicClientsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminDynamicClientsQuery) String() string { return "api.GetAdminDynamicClientsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDynamicClientsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminDynamicClientsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminDynamicClientsInput 提供 getAdminDynamicClients 操作的参数
type GetAdminDynamicClientsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminDynamicClientsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminDynamicClientsInput) String() string { return "api.GetAdminDynamicClientsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDynamicClientsInput) GoString() string { return value.String() }

// GetAdminDynamicClients 调用 getAdminDynamicClients 操作
func (c *Client) GetAdminDynamicClients(
	ctx context.Context, input GetAdminDynamicClientsInput,
) (GetAdminDynamicClientsResponse, error) {
	return Call[GetAdminDynamicClientsResponse](ctx, c, OpGetAdminDynamicClients, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PatchAdminDynamicClientsByIDResponse 返回已发现的应用访问更新的数据
type PatchAdminDynamicClientsByIDResponse = MutationResult

// PatchAdminDynamicClientsByIDBody 为发现的应用访问更新提供载荷内容
type PatchAdminDynamicClientsByIDBody struct {
	// Version 标识发现的元数据版本
	Version int64 `json:"version"`
	// Blocked 控制是否拒绝访问发现的该应用
	Blocked bool `json:"blocked"`
}

// String 返回省略字段值的类型描述
func (value PatchAdminDynamicClientsByIDBody) String() string {
	return "api.PatchAdminDynamicClientsByIDBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminDynamicClientsByIDBody) GoString() string { return value.String() }

// PatchAdminDynamicClientsByIDInput 提供 patchAdminDynamicClientsById 操作的参数
type PatchAdminDynamicClientsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为发现的应用访问更新提供载荷内容
	Body PatchAdminDynamicClientsByIDBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminDynamicClientsByIDInput) String() string {
	return "api.PatchAdminDynamicClientsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminDynamicClientsByIDInput) GoString() string { return value.String() }

// PatchAdminDynamicClientsByID 调用 patchAdminDynamicClientsById 操作
func (c *Client) PatchAdminDynamicClientsByID(
	ctx context.Context, input PatchAdminDynamicClientsByIDInput,
) (PatchAdminDynamicClientsByIDResponse, error) {
	return Call[PatchAdminDynamicClientsByIDResponse](ctx, c, OpPatchAdminDynamicClientsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// DeleteAdminDynamicClientsByIDResponse 返回删除过期未使用的动态应用的结果
type DeleteAdminDynamicClientsByIDResponse = MutationResult

// DeleteAdminDynamicClientsByIDBody 提供删除过期未使用的动态应用所需的版本
type DeleteAdminDynamicClientsByIDBody struct {
	// Version 标识最后观察到的元数据版本
	Version int64 `json:"version"`
}

// String 返回省略字段值的类型描述
func (value DeleteAdminDynamicClientsByIDBody) String() string {
	return "api.DeleteAdminDynamicClientsByIDBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminDynamicClientsByIDBody) GoString() string { return value.String() }

// DeleteAdminDynamicClientsByIDInput 提供 deleteAdminDynamicClientsById 操作的参数
type DeleteAdminDynamicClientsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 提供删除过期未使用的动态应用所需的版本
	Body DeleteAdminDynamicClientsByIDBody
}

// String 返回省略字段值的类型描述
func (value DeleteAdminDynamicClientsByIDInput) String() string {
	return "api.DeleteAdminDynamicClientsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminDynamicClientsByIDInput) GoString() string { return value.String() }

// DeleteAdminDynamicClientsByID 调用 deleteAdminDynamicClientsById 操作
func (c *Client) DeleteAdminDynamicClientsByID(
	ctx context.Context, input DeleteAdminDynamicClientsByIDInput,
) (DeleteAdminDynamicClientsByIDResponse, error) {
	return Call[DeleteAdminDynamicClientsByIDResponse](ctx, c, OpDeleteAdminDynamicClientsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// PatchAdminSettingsResponse 返回实例设置更新所需的数据
type PatchAdminSettingsResponse = InstanceSettings

// PatchAdminSettingsBody 为实例设置更新提供载荷信息
type PatchAdminSettingsBody struct {
	// MessageRoutes 为连接器分配用于投递的联络人用途
	MessageRoutes *MessageRoutes `json:"message_routes,omitempty"`
	// MessagePriority 为未指定发送方的投递用途分别排列邮件和短信连接器
	MessagePriority *MessagePriority `json:"message_priority,omitempty"`
	// ClientIDMetadataEnabled 通过 HTTPS 客户端元数据实现应用发现
	ClientIDMetadataEnabled *bool `json:"client_id_metadata_enabled,omitempty"`
	// DeviceAuthorizationEnabled 启用设备授权流程
	DeviceAuthorizationEnabled *bool `json:"device_authorization_enabled,omitempty"`
	// SecurityNotificationsSMS 通过短信实现安全通知的投递
	SecurityNotificationsSMS *bool `json:"security_notifications_sms,omitempty"`
	// SMSTemplates 将消息目的和语言映射到批准的短信模板
	SMSTemplates *map[string]map[string]SMSTemplate `json:"sms_templates,omitempty"`
	// DefaultLocale 选择默认接口和消息语言
	DefaultLocale *string `json:"default_locale,omitempty"`
	// BrandNameI18n 将语言标签映射到已翻译的实例名称
	BrandNameI18n *map[string]string `json:"brand_name_i18n,omitempty"`
	// BrandTaglineI18n 将语言标签映射到已翻译的实例标签行
	BrandTaglineI18n *map[string]string `json:"brand_tagline_i18n,omitempty"`
	// SecurityNotifications 通过电子邮件实现安全通知的投递
	SecurityNotifications *bool `json:"security_notifications,omitempty"`
	// MinLength 规定最低密码长度
	MinLength *int64 `json:"min_length,omitempty"`
	// MinClasses 指定密码字符类的最小数量
	MinClasses *int64 `json:"min_classes,omitempty"`
	// RejectRepeated 拒绝由重复字符组成的密码
	RejectRepeated *bool `json:"reject_repeated,omitempty"`
	// RejectUserInfo 拒绝包含账号信息的密码
	RejectUserInfo *bool `json:"reject_user_info,omitempty"`
	// BreachCheck 检查提议的密码是否与漏洞服务相符
	BreachCheck *bool `json:"breach_check,omitempty"`
	// BlockWords 列出密码中禁止使用的单词
	BlockWords *[]string `json:"block_words,omitempty"`
	// PasswordMaxAgeDays 限制密码使用期限，在需要更换密码之前进行提醒
	PasswordMaxAgeDays *int64 `json:"password_max_age_days,omitempty"`
	// LockoutAttempts 指定密码锁定失败的尝试阈值
	LockoutAttempts *int64 `json:"lockout_attempts,omitempty"`
	// LockoutWindowMinutes 指定计算失败密码尝试次数的窗口
	LockoutWindowMinutes *int64 `json:"lockout_window_minutes,omitempty"`
	// LockoutMinutes 指定密码锁定时长，单位分钟
	LockoutMinutes *int64 `json:"lockout_minutes,omitempty"`
	// AllowedEmailDomains 在限制功能启用时，列出允许的电子邮件域名
	AllowedEmailDomains *[]string `json:"allowed_email_domains,omitempty"`
	// BlockedEmailDomains 列出被注册策略拒绝的电子邮件域名
	BlockedEmailDomains *[]string `json:"blocked_email_domains,omitempty"`
	// Registration 控制新账号注册是否可用
	Registration *bool `json:"registration,omitempty"`
	// LoginPreference 有可用验证码渠道时，决定登录页首先显示的表单
	LoginPreference *string `json:"login_preference,omitempty"`
	// AccountSessionMinutes 设置新生成的账号浏览器会话的时长（单位：分钟）
	AccountSessionMinutes *int64 `json:"account_session_minutes,omitempty"`
	// AdminSessionMinutes 设置新颁发的管理员浏览器会话的寿命（以分钟为单位）
	AdminSessionMinutes *int64 `json:"admin_session_minutes,omitempty"`
	// RetentionBatch 限制在定时清理过程中每条语句可删除的行数
	RetentionBatch *int64 `json:"retention_batch,omitempty"`
	// BrandLogoURL 查找主要实例标志
	BrandLogoURL *string `json:"brand_logo_url,omitempty"`
	// BrandLogoLightURL 查找适用于深色背景的实例徽标变体
	BrandLogoLightURL *string `json:"brand_logo_light_url,omitempty"`
	// BrandFaviconURL 查找浏览器标签页图标
	BrandFaviconURL *string `json:"brand_favicon_url,omitempty"`
	// BrandTagline 包含默认实例标语
	BrandTagline *string `json:"brand_tagline,omitempty"`
	// BrandName 包含默认实例的显示名称
	BrandName *string `json:"brand_name,omitempty"`
	// TermsURL 查找服务条款
	TermsURL *string `json:"terms_url,omitempty"`
	// PrivacyURL 查找隐私政策
	PrivacyURL *string `json:"privacy_url,omitempty"`
	// CodeMailTemplates 保存仅含 HTML 或带自定义纯文本的邮件模板
	CodeMailTemplates *map[string]MailTemplateInput `json:"code_mail_templates,omitempty"`
	// ExpectedRevision 提供最后一次观察到的设置修订，用于并发变更检测
	ExpectedRevision int64 `json:"expected_revision"`
}

// String 返回省略字段值的类型描述
func (value PatchAdminSettingsBody) String() string { return "api.PatchAdminSettingsBody" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminSettingsBody) GoString() string { return value.String() }

// PatchAdminSettingsInput 提供 patchAdminSettings 操作的参数
type PatchAdminSettingsInput struct {
	// Body 为实例设置更新提供载荷信息
	Body PatchAdminSettingsBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminSettingsInput) String() string { return "api.PatchAdminSettingsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminSettingsInput) GoString() string { return value.String() }

// PatchAdminSettings 调用 patchAdminSettings 操作
func (c *Client) PatchAdminSettings(
	ctx context.Context, input PatchAdminSettingsInput,
) (PatchAdminSettingsResponse, error) {
	return Call[PatchAdminSettingsResponse](ctx, c, OpPatchAdminSettings, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PostAdminSecurityUnlockResponse 返回数据以解除标识符的身份验证锁定
type PostAdminSecurityUnlockResponse = MutationResult

// PostAdminSecurityUnlockBody 提供清除标识符身份验证锁定的载荷
type PostAdminSecurityUnlockBody = PostAccountContactCodeBody

// PostAdminSecurityUnlockInput 提供 postAdminSecurityUnlock 操作的参数
type PostAdminSecurityUnlockInput struct {
	// Body 提供清除标识符身份验证锁定的载荷
	Body PostAdminSecurityUnlockBody
}

// String 返回省略字段值的类型描述
func (value PostAdminSecurityUnlockInput) String() string { return "api.PostAdminSecurityUnlockInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminSecurityUnlockInput) GoString() string { return value.String() }

// PostAdminSecurityUnlock 调用 postAdminSecurityUnlock 操作
func (c *Client) PostAdminSecurityUnlock(
	ctx context.Context, input PostAdminSecurityUnlockInput,
) (PostAdminSecurityUnlockResponse, error) {
	return Call[PostAdminSecurityUnlockResponse](ctx, c, OpPostAdminSecurityUnlock, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAdminUsersByUIDLockoutResponse 返回账号锁定状态的数据
type GetAdminUsersByUIDLockoutResponse = []GetAdminUsersByUIDLockoutResponseItem

// GetAdminUsersByUIDLockoutResponseItem 描述 getAdminUsersByUidLockout 的结果 中的一项
type GetAdminUsersByUIDLockoutResponseItem struct {
	// Identifier 提供账号电子邮件地址或电话号码
	Identifier string `json:"identifier"`
	// Locked 报告该标识符的身份验证是否已被锁定
	Locked bool `json:"locked"`
	// RemainingSeconds 报告剩余的锁定持续时间（以秒为单位）
	RemainingSeconds int64 `json:"remaining_seconds"`
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDLockoutResponseItem) String() string {
	return "api.GetAdminUsersByUIDLockoutResponseItem"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDLockoutResponseItem) GoString() string { return value.String() }

// GetAdminUsersByUIDLockoutInput 提供 getAdminUsersByUidLockout 操作的参数
type GetAdminUsersByUIDLockoutInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDLockoutInput) String() string {
	return "api.GetAdminUsersByUIDLockoutInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDLockoutInput) GoString() string { return value.String() }

// GetAdminUsersByUIDLockout 调用 getAdminUsersByUidLockout 操作
func (c *Client) GetAdminUsersByUIDLockout(
	ctx context.Context, input GetAdminUsersByUIDLockoutInput,
) (GetAdminUsersByUIDLockoutResponse, error) {
	return Call[GetAdminUsersByUIDLockoutResponse](ctx, c, OpGetAdminUsersByUIDLockout, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersResponse 返回管理员账号页面的数据
type GetAdminUsersResponse = Page[AdminUser]

// GetAdminUsersSort 选择按注册时间或显示名称进行排序
type GetAdminUsersSort string

const (
	// GetAdminUsersSortNewest 选择 newest 选项
	GetAdminUsersSortNewest GetAdminUsersSort = "newest"
	// GetAdminUsersSortOldest 选择 oldest 选项
	GetAdminUsersSortOldest GetAdminUsersSort = "oldest"
	// GetAdminUsersSortNameAscending 选择 name_ascending 选项
	GetAdminUsersSortNameAscending GetAdminUsersSort = "name_ascending"
	// GetAdminUsersSortNameDescending 选择 name_descending 选项
	GetAdminUsersSortNameDescending GetAdminUsersSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminUsersSort) String() string { return "api.GetAdminUsersSort" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersSort) GoString() string { return value.String() }

// GetAdminUsersQuery 提供该操作的 URL 查询参数
type GetAdminUsersQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供资源搜索文本
	Q *string
	// Disabled 过滤掉处于禁用状态的账号
	Disabled *bool
	// Admin 根据管理员权限过滤账号
	Admin *bool
	// Sort 选择按注册时间或显示名称进行排序
	Sort *GetAdminUsersSort
	// PageSize 选择页面大小为 25、50 或 100 个账号
	PageSize *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersQuery) String() string { return "api.GetAdminUsersQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	setQuery(values, "disabled", query.Disabled)
	setQuery(values, "admin", query.Admin)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	return values
}

// GetAdminUsersInput 提供 getAdminUsers 操作的参数
type GetAdminUsersInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersInput) String() string { return "api.GetAdminUsersInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersInput) GoString() string { return value.String() }

// GetAdminUsers 调用 getAdminUsers 操作
func (c *Client) GetAdminUsers(
	ctx context.Context, input GetAdminUsersInput,
) (GetAdminUsersResponse, error) {
	return Call[GetAdminUsersResponse](ctx, c, OpGetAdminUsers, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// GetAdminDeletionRequestsResponse 返回账号删除审核页面的数据
type GetAdminDeletionRequestsResponse = Page[GetAdminDeletionRequestsResponseItem]

// GetAdminDeletionRequestsResponseItem 描述 getAdminDeletionRequests 的结果 中的一项
type GetAdminDeletionRequestsResponseItem struct {
	AccountDeletionRequest
	// DisplayName 包含界面中显示的名称
	DisplayName string `json:"display_name"`
	// UserExists 报告删除请求是否仍有一个拥有者账号
	UserExists bool `json:"user_exists"`
}

// String 返回省略字段值的类型描述
func (value GetAdminDeletionRequestsResponseItem) String() string {
	return "api.GetAdminDeletionRequestsResponseItem"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDeletionRequestsResponseItem) GoString() string { return value.String() }

// GetAdminDeletionRequestsQuery 提供该操作的 URL 查询参数
type GetAdminDeletionRequestsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Status 根据当前状态过滤请求
	Status *string
}

// String 返回省略字段值的类型描述
func (value GetAdminDeletionRequestsQuery) String() string {
	return "api.GetAdminDeletionRequestsQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDeletionRequestsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminDeletionRequestsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "status", query.Status)
	return values
}

// GetAdminDeletionRequestsInput 提供 getAdminDeletionRequests 操作的参数
type GetAdminDeletionRequestsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminDeletionRequestsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminDeletionRequestsInput) String() string {
	return "api.GetAdminDeletionRequestsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminDeletionRequestsInput) GoString() string { return value.String() }

// GetAdminDeletionRequests 调用 getAdminDeletionRequests 操作
func (c *Client) GetAdminDeletionRequests(
	ctx context.Context, input GetAdminDeletionRequestsInput,
) (GetAdminDeletionRequestsResponse, error) {
	return Call[GetAdminDeletionRequestsResponse](ctx, c, OpGetAdminDeletionRequests, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// PostAdminUsersByUIDDeletionRequestsByIDReviewResponse 返回数据以审查账号删除请求
type PostAdminUsersByUIDDeletionRequestsByIDReviewResponse = MutationResult

// PostAdminUsersByUIDDeletionRequestsByIDReviewBody 为账号删除请求的载荷提供审核内容
type PostAdminUsersByUIDDeletionRequestsByIDReviewBody struct {
	// Decision 选择删除请求的批准或拒绝
	Decision string `json:"decision"`
	// Reason 包含为管理员操作记录的说明
	Reason *string `json:"reason,omitempty"`
	// ConfirmUID 确认用于破坏性操作的公共账号标识符
	ConfirmUID *string `json:"confirm_uid,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDDeletionRequestsByIDReviewBody) String() string {
	return "api.PostAdminUsersByUIDDeletionRequestsByIDReviewBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDDeletionRequestsByIDReviewBody) GoString() string {
	return value.String()
}

// PostAdminUsersByUIDDeletionRequestsByIDReviewInput 提供 postAdminUsersByUidDeletionRequestsByIdReview 操作的参数
type PostAdminUsersByUIDDeletionRequestsByIDReviewInput struct {
	// UID 提供路径参数 uid
	UID string
	// ID 提供路径参数 id
	ID string
	// Body 为账号删除请求的载荷提供审核内容
	Body PostAdminUsersByUIDDeletionRequestsByIDReviewBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDDeletionRequestsByIDReviewInput) String() string {
	return "api.PostAdminUsersByUIDDeletionRequestsByIDReviewInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDDeletionRequestsByIDReviewInput) GoString() string {
	return value.String()
}

// PostAdminUsersByUIDDeletionRequestsByIDReview 调用 postAdminUsersByUidDeletionRequestsByIdReview 操作
func (c *Client) PostAdminUsersByUIDDeletionRequestsByIDReview(
	ctx context.Context, input PostAdminUsersByUIDDeletionRequestsByIDReviewInput,
) (PostAdminUsersByUIDDeletionRequestsByIDReviewResponse, error) {
	return Call[PostAdminUsersByUIDDeletionRequestsByIDReviewResponse](ctx, c, OpPostAdminUsersByUIDDeletionRequestsByIDReview, Arguments{
		Params: map[string]string{
			"uid": input.UID,
			"id":  input.ID,
		},
		Body: input.Body,
	})
}

// PostAdminUsersResponse 返回数据，用于管理员创建账号
type PostAdminUsersResponse struct {
	// User 包含由此操作建立的账号资料
	User AdminUser `json:"user"`
	// InitialPassword 包含新颁发的账号密码
	InitialPassword string `json:"initial_password"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersResponse) String() string { return "api.PostAdminUsersResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersResponse) GoString() string { return value.String() }

// PostAdminUsersBody 为管理员创建账号提供载荷信息
type PostAdminUsersBody = AdminUserInput

// PostAdminUsersInput 提供 postAdminUsers 操作的参数
type PostAdminUsersInput struct {
	// Body 为管理员创建账号提供载荷信息
	Body PostAdminUsersBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersInput) String() string { return "api.PostAdminUsersInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersInput) GoString() string { return value.String() }

// PostAdminUsers 调用 postAdminUsers 操作
func (c *Client) PostAdminUsers(
	ctx context.Context, input PostAdminUsersInput,
) (PostAdminUsersResponse, error) {
	return Call[PostAdminUsersResponse](ctx, c, OpPostAdminUsers, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// GetAdminUsersByUIDResponse 返回完整管理员账号视图的数据
type GetAdminUsersByUIDResponse = AdminUserDetail

// GetAdminUsersByUIDInput 提供 getAdminUsersByUid 操作的参数
type GetAdminUsersByUIDInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDInput) String() string { return "api.GetAdminUsersByUIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDInput) GoString() string { return value.String() }

// GetAdminUsersByUID 调用 getAdminUsersByUid 操作
func (c *Client) GetAdminUsersByUID(
	ctx context.Context, input GetAdminUsersByUIDInput,
) (GetAdminUsersByUIDResponse, error) {
	return Call[GetAdminUsersByUIDResponse](ctx, c, OpGetAdminUsersByUID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersByUIDSessionsResponse 返回属于该账号的活跃会话列表
type GetAdminUsersByUIDSessionsResponse = Page[AdminSession]

// GetAdminUsersByUIDSessionsQuery 提供该操作的 URL 查询参数
type GetAdminUsersByUIDSessionsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDSessionsQuery) String() string {
	return "api.GetAdminUsersByUIDSessionsQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDSessionsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersByUIDSessionsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminUsersByUIDSessionsInput 提供 getAdminUsersByUidSessions 操作的参数
type GetAdminUsersByUIDSessionsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersByUIDSessionsQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDSessionsInput) String() string {
	return "api.GetAdminUsersByUIDSessionsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDSessionsInput) GoString() string { return value.String() }

// GetAdminUsersByUIDSessions 调用 getAdminUsersByUidSessions 操作
func (c *Client) GetAdminUsersByUIDSessions(
	ctx context.Context, input GetAdminUsersByUIDSessionsInput,
) (GetAdminUsersByUIDSessionsResponse, error) {
	return Call[GetAdminUsersByUIDSessionsResponse](ctx, c, OpGetAdminUsersByUIDSessions, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersByUIDAppsResponse 返回属于该账号的应用授权信息页面
type GetAdminUsersByUIDAppsResponse = Page[AccountApplication]

// GetAdminUsersByUIDAppsQuery 提供该操作的 URL 查询参数
type GetAdminUsersByUIDAppsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDAppsQuery) String() string { return "api.GetAdminUsersByUIDAppsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDAppsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersByUIDAppsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminUsersByUIDAppsInput 提供 getAdminUsersByUidApps 操作的参数
type GetAdminUsersByUIDAppsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersByUIDAppsQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDAppsInput) String() string { return "api.GetAdminUsersByUIDAppsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDAppsInput) GoString() string { return value.String() }

// GetAdminUsersByUIDApps 调用 getAdminUsersByUidApps 操作
func (c *Client) GetAdminUsersByUIDApps(
	ctx context.Context, input GetAdminUsersByUIDAppsInput,
) (GetAdminUsersByUIDAppsResponse, error) {
	return Call[GetAdminUsersByUIDAppsResponse](ctx, c, OpGetAdminUsersByUIDApps, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersByUIDIdentitiesResponse 返回与该账号相关的平台身份链接页面
type GetAdminUsersByUIDIdentitiesResponse = Page[PlatformIdentity]

// GetAdminUsersByUIDIdentitiesQuery 提供该操作的 URL 查询参数
type GetAdminUsersByUIDIdentitiesQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDIdentitiesQuery) String() string {
	return "api.GetAdminUsersByUIDIdentitiesQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDIdentitiesQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersByUIDIdentitiesQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminUsersByUIDIdentitiesInput 提供 getAdminUsersByUidIdentities 操作的参数
type GetAdminUsersByUIDIdentitiesInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersByUIDIdentitiesQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDIdentitiesInput) String() string {
	return "api.GetAdminUsersByUIDIdentitiesInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDIdentitiesInput) GoString() string { return value.String() }

// GetAdminUsersByUIDIdentities 调用 getAdminUsersByUidIdentities 操作
func (c *Client) GetAdminUsersByUIDIdentities(
	ctx context.Context, input GetAdminUsersByUIDIdentitiesInput,
) (GetAdminUsersByUIDIdentitiesResponse, error) {
	return Call[GetAdminUsersByUIDIdentitiesResponse](ctx, c, OpGetAdminUsersByUIDIdentities, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// PostAdminUsersByUIDAvatarResponse 返回管理员账号头像上传的数据
type PostAdminUsersByUIDAvatarResponse = PostAccountAvatarResponse

// PostAdminUsersByUIDAvatarBody 为管理员账号头像上传提供载荷信息
type PostAdminUsersByUIDAvatarBody = []byte

// PostAdminUsersByUIDAvatarQuery 提供该操作的 URL 查询参数
type PostAdminUsersByUIDAvatarQuery struct {
	// ExpectedUpdatedAt 提供最后一次观察到的更新时间，用于并发变更检测
	ExpectedUpdatedAt string
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDAvatarQuery) String() string {
	return "api.PostAdminUsersByUIDAvatarQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDAvatarQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query PostAdminUsersByUIDAvatarQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "expected_updated_at", &query.ExpectedUpdatedAt)
	return values
}

// PostAdminUsersByUIDAvatarInput 提供 postAdminUsersByUidAvatar 操作的参数
type PostAdminUsersByUIDAvatarInput struct {
	// Query 提供该操作的 URL 查询参数
	Query PostAdminUsersByUIDAvatarQuery
	// UID 提供路径参数 uid
	UID string
	// Body 为管理员账号头像上传提供载荷信息
	Body PostAdminUsersByUIDAvatarBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDAvatarInput) String() string {
	return "api.PostAdminUsersByUIDAvatarInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDAvatarInput) GoString() string { return value.String() }

// PostAdminUsersByUIDAvatar 调用 postAdminUsersByUidAvatar 操作
func (c *Client) PostAdminUsersByUIDAvatar(
	ctx context.Context, input PostAdminUsersByUIDAvatarInput,
) (PostAdminUsersByUIDAvatarResponse, error) {
	return Call[PostAdminUsersByUIDAvatarResponse](ctx, c, OpPostAdminUsersByUIDAvatar, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// DeleteAdminUsersByUIDAvatarResponse 返回数据，用于管理员删除账号头像的操作
type DeleteAdminUsersByUIDAvatarResponse struct {
	MutationResult
	// UpdatedAt 记录资源最后一次更改的时间
	UpdatedAt string `json:"updated_at"`
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDAvatarResponse) String() string {
	return "api.DeleteAdminUsersByUIDAvatarResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDAvatarResponse) GoString() string { return value.String() }

// DeleteAdminUsersByUIDAvatarQuery 提供该操作的 URL 查询参数
type DeleteAdminUsersByUIDAvatarQuery struct {
	// ExpectedUpdatedAt 提供最后一次观察到的更新时间，用于并发变更检测
	ExpectedUpdatedAt string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDAvatarQuery) String() string {
	return "api.DeleteAdminUsersByUIDAvatarQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDAvatarQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query DeleteAdminUsersByUIDAvatarQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "expected_updated_at", &query.ExpectedUpdatedAt)
	return values
}

// DeleteAdminUsersByUIDAvatarInput 提供 deleteAdminUsersByUidAvatar 操作的参数
type DeleteAdminUsersByUIDAvatarInput struct {
	// Query 提供该操作的 URL 查询参数
	Query DeleteAdminUsersByUIDAvatarQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDAvatarInput) String() string {
	return "api.DeleteAdminUsersByUIDAvatarInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDAvatarInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDAvatar 调用 deleteAdminUsersByUidAvatar 操作
func (c *Client) DeleteAdminUsersByUIDAvatar(
	ctx context.Context, input DeleteAdminUsersByUIDAvatarInput,
) (DeleteAdminUsersByUIDAvatarResponse, error) {
	return Call[DeleteAdminUsersByUIDAvatarResponse](ctx, c, OpDeleteAdminUsersByUIDAvatar, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersByUIDAuditResponse 返回所选账号审计页面的数据
type GetAdminUsersByUIDAuditResponse = Page[AuditRecord]

// GetAdminUsersByUIDAuditQuery 提供该操作的 URL 查询参数
type GetAdminUsersByUIDAuditQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDAuditQuery) String() string { return "api.GetAdminUsersByUIDAuditQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDAuditQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersByUIDAuditQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminUsersByUIDAuditInput 提供 getAdminUsersByUidAudit 操作的参数
type GetAdminUsersByUIDAuditInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersByUIDAuditQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDAuditInput) String() string { return "api.GetAdminUsersByUIDAuditInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDAuditInput) GoString() string { return value.String() }

// GetAdminUsersByUIDAudit 调用 getAdminUsersByUidAudit 操作
func (c *Client) GetAdminUsersByUIDAudit(
	ctx context.Context, input GetAdminUsersByUIDAuditInput,
) (GetAdminUsersByUIDAuditResponse, error) {
	return Call[GetAdminUsersByUIDAuditResponse](ctx, c, OpGetAdminUsersByUIDAudit, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// GetAdminUsersByUIDImpersonationsResponse 返回选定账号的记录支持访问页面
type GetAdminUsersByUIDImpersonationsResponse = Page[ImpersonationTicket]

// GetAdminUsersByUIDImpersonationsQuery 提供该操作的 URL 查询参数
type GetAdminUsersByUIDImpersonationsQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDImpersonationsQuery) String() string {
	return "api.GetAdminUsersByUIDImpersonationsQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDImpersonationsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminUsersByUIDImpersonationsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminUsersByUIDImpersonationsInput 提供 getAdminUsersByUidImpersonations 操作的参数
type GetAdminUsersByUIDImpersonationsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminUsersByUIDImpersonationsQuery
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value GetAdminUsersByUIDImpersonationsInput) String() string {
	return "api.GetAdminUsersByUIDImpersonationsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminUsersByUIDImpersonationsInput) GoString() string { return value.String() }

// GetAdminUsersByUIDImpersonations 调用 getAdminUsersByUidImpersonations 操作
func (c *Client) GetAdminUsersByUIDImpersonations(
	ctx context.Context, input GetAdminUsersByUIDImpersonationsInput,
) (GetAdminUsersByUIDImpersonationsResponse, error) {
	return Call[GetAdminUsersByUIDImpersonationsResponse](ctx, c, OpGetAdminUsersByUIDImpersonations, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// PostAdminUsersByUIDImpersonationsResponse 返回数据以创建支持访问票据
type PostAdminUsersByUIDImpersonationsResponse struct {
	// Impersonation 描述新发布的支持访问票据
	Impersonation ImpersonationTicket `json:"impersonation"`
	// SubjectToken 包含一次性支持访问交换凭据
	SubjectToken string `json:"subject_token"`
	// SubjectTokenType 标识支持访问凭据格式
	SubjectTokenType string `json:"subject_token_type"`
	// ExpiresIn 报告凭据的寿命（以秒为单位）
	ExpiresIn int64 `json:"expires_in"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDImpersonationsResponse) String() string {
	return "api.PostAdminUsersByUIDImpersonationsResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDImpersonationsResponse) GoString() string { return value.String() }

// PostAdminUsersByUIDImpersonationsBody 提供载荷以创建支持访问票证
type PostAdminUsersByUIDImpersonationsBody struct {
	// ClientID 标识 Cerunite 应用
	ClientID string `json:"client_id"`
	// Scopes 列出请求或授予的授权作用域
	Scopes []string `json:"scopes"`
	// CodeChallenge 将支持访问票据与客户端 PKCE 验证器绑定
	CodeChallenge string `json:"code_challenge"`
	// Reason 包含为管理员操作记录的说明
	Reason string `json:"reason"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDImpersonationsBody) String() string {
	return "api.PostAdminUsersByUIDImpersonationsBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDImpersonationsBody) GoString() string { return value.String() }

// MarshalJSON 将未设置的必填集合编码为空集合
func (value PostAdminUsersByUIDImpersonationsBody) MarshalJSON() ([]byte, error) {
	type plain PostAdminUsersByUIDImpersonationsBody
	encoded := plain(value)

	if encoded.Scopes == nil {
		encoded.Scopes = []string{}
	}

	return json.Marshal(encoded)
}

// PostAdminUsersByUIDImpersonationsInput 提供 postAdminUsersByUidImpersonations 操作的参数
type PostAdminUsersByUIDImpersonationsInput struct {
	// UID 提供路径参数 uid
	UID string
	// Body 提供载荷以创建支持访问票证
	Body PostAdminUsersByUIDImpersonationsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDImpersonationsInput) String() string {
	return "api.PostAdminUsersByUIDImpersonationsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDImpersonationsInput) GoString() string { return value.String() }

// PostAdminUsersByUIDImpersonations 调用 postAdminUsersByUidImpersonations 操作
func (c *Client) PostAdminUsersByUIDImpersonations(
	ctx context.Context, input PostAdminUsersByUIDImpersonationsInput,
) (PostAdminUsersByUIDImpersonationsResponse, error) {
	return Call[PostAdminUsersByUIDImpersonationsResponse](ctx, c, OpPostAdminUsersByUIDImpersonations, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// DeleteAdminUsersByUIDImpersonationsByIDResponse 返回支持访问撤销的数据
type DeleteAdminUsersByUIDImpersonationsByIDResponse struct {
	// Revoked 是否支持权限被撤销
	Revoked bool `json:"revoked"`
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDImpersonationsByIDResponse) String() string {
	return "api.DeleteAdminUsersByUIDImpersonationsByIDResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDImpersonationsByIDResponse) GoString() string { return value.String() }

// DeleteAdminUsersByUIDImpersonationsByIDInput 提供 deleteAdminUsersByUidImpersonationsById 操作的参数
type DeleteAdminUsersByUIDImpersonationsByIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDImpersonationsByIDInput) String() string {
	return "api.DeleteAdminUsersByUIDImpersonationsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDImpersonationsByIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDImpersonationsByID 调用 deleteAdminUsersByUidImpersonationsById 操作
func (c *Client) DeleteAdminUsersByUIDImpersonationsByID(
	ctx context.Context, input DeleteAdminUsersByUIDImpersonationsByIDInput,
) (DeleteAdminUsersByUIDImpersonationsByIDResponse, error) {
	return Call[DeleteAdminUsersByUIDImpersonationsByIDResponse](ctx, c, OpDeleteAdminUsersByUIDImpersonationsByID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
			"id":  input.ID,
		},
	})
}

// DeleteAdminUsersByUIDResponse 管理员用于删除账号的数据返回
type DeleteAdminUsersByUIDResponse = MutationResult

// DeleteAdminUsersByUIDBody 管理员提供账号删除的载荷信息
type DeleteAdminUsersByUIDBody = PostAccountDeletionRequestBody

// DeleteAdminUsersByUIDInput 提供 deleteAdminUsersByUid 操作的参数
type DeleteAdminUsersByUIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// Body 管理员提供账号删除的载荷信息
	Body DeleteAdminUsersByUIDBody
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDInput) String() string { return "api.DeleteAdminUsersByUIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUID 调用 deleteAdminUsersByUid 操作
func (c *Client) DeleteAdminUsersByUID(
	ctx context.Context, input DeleteAdminUsersByUIDInput,
) (DeleteAdminUsersByUIDResponse, error) {
	return Call[DeleteAdminUsersByUIDResponse](ctx, c, OpDeleteAdminUsersByUID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// PostAdminUsersByUIDTemporaryPasswordResponse 返回数据以创建临时密码访问权限
type PostAdminUsersByUIDTemporaryPasswordResponse struct {
	// ExpiresAt 记录资源或权限的到期时间
	ExpiresAt *string `json:"expires_at"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDTemporaryPasswordResponse) String() string {
	return "api.PostAdminUsersByUIDTemporaryPasswordResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDTemporaryPasswordResponse) GoString() string { return value.String() }

// PostAdminUsersByUIDTemporaryPasswordBody 提供载荷以创建临时密码访问权限
type PostAdminUsersByUIDTemporaryPasswordBody struct {
	// Password 提供所选身份验证操作所需的密码
	Password string `json:"password"`
	// DurationMinutes 指定临时访问或暂停的持续时间，单位为分钟
	DurationMinutes int64 `json:"duration_minutes"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDTemporaryPasswordBody) String() string {
	return "api.PostAdminUsersByUIDTemporaryPasswordBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDTemporaryPasswordBody) GoString() string { return value.String() }

// PostAdminUsersByUIDTemporaryPasswordInput 提供 postAdminUsersByUidTemporaryPassword 操作的参数
type PostAdminUsersByUIDTemporaryPasswordInput struct {
	// UID 提供路径参数 uid
	UID string
	// Body 提供载荷以创建临时密码访问权限
	Body PostAdminUsersByUIDTemporaryPasswordBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDTemporaryPasswordInput) String() string {
	return "api.PostAdminUsersByUIDTemporaryPasswordInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDTemporaryPasswordInput) GoString() string { return value.String() }

// PostAdminUsersByUIDTemporaryPassword 调用 postAdminUsersByUidTemporaryPassword 操作
func (c *Client) PostAdminUsersByUIDTemporaryPassword(
	ctx context.Context, input PostAdminUsersByUIDTemporaryPasswordInput,
) (PostAdminUsersByUIDTemporaryPasswordResponse, error) {
	return Call[PostAdminUsersByUIDTemporaryPasswordResponse](ctx, c, OpPostAdminUsersByUIDTemporaryPassword, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// DeleteAdminUsersByUIDTemporaryPasswordResponse 返回数据以移除临时密码访问权限
type DeleteAdminUsersByUIDTemporaryPasswordResponse = PostAdminUsersByUIDTemporaryPasswordResponse

// DeleteAdminUsersByUIDTemporaryPasswordInput 提供 deleteAdminUsersByUidTemporaryPassword 操作的参数
type DeleteAdminUsersByUIDTemporaryPasswordInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDTemporaryPasswordInput) String() string {
	return "api.DeleteAdminUsersByUIDTemporaryPasswordInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDTemporaryPasswordInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDTemporaryPassword 调用 deleteAdminUsersByUidTemporaryPassword 操作
func (c *Client) DeleteAdminUsersByUIDTemporaryPassword(
	ctx context.Context, input DeleteAdminUsersByUIDTemporaryPasswordInput,
) (DeleteAdminUsersByUIDTemporaryPasswordResponse, error) {
	return Call[DeleteAdminUsersByUIDTemporaryPasswordResponse](ctx, c, OpDeleteAdminUsersByUIDTemporaryPassword, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// PostAdminUsersByUIDTOTPPauseResponse 返回临时第二因素暂停的数据
type PostAdminUsersByUIDTOTPPauseResponse = PostAdminUsersByUIDTemporaryPasswordResponse

// PostAdminUsersByUIDTOTPPauseBody 为临时第二因素暂停提供载荷
type PostAdminUsersByUIDTOTPPauseBody struct {
	// DurationMinutes 指定临时访问或暂停的持续时间，单位为分钟
	DurationMinutes int64 `json:"duration_minutes"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDTOTPPauseBody) String() string {
	return "api.PostAdminUsersByUIDTOTPPauseBody"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDTOTPPauseBody) GoString() string { return value.String() }

// PostAdminUsersByUIDTOTPPauseInput 提供 postAdminUsersByUidTotpPause 操作的参数
type PostAdminUsersByUIDTOTPPauseInput struct {
	// UID 提供路径参数 uid
	UID string
	// Body 为临时第二因素暂停提供载荷
	Body PostAdminUsersByUIDTOTPPauseBody
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDTOTPPauseInput) String() string {
	return "api.PostAdminUsersByUIDTOTPPauseInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDTOTPPauseInput) GoString() string { return value.String() }

// PostAdminUsersByUIDTOTPPause 调用 postAdminUsersByUidTotpPause 操作
func (c *Client) PostAdminUsersByUIDTOTPPause(
	ctx context.Context, input PostAdminUsersByUIDTOTPPauseInput,
) (PostAdminUsersByUIDTOTPPauseResponse, error) {
	return Call[PostAdminUsersByUIDTOTPPauseResponse](ctx, c, OpPostAdminUsersByUIDTOTPPause, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// DeleteAdminUsersByUIDTOTPPauseResponse 返回数据以结束临时的第二因素暂停
type DeleteAdminUsersByUIDTOTPPauseResponse = PostAdminUsersByUIDTemporaryPasswordResponse

// DeleteAdminUsersByUIDTOTPPauseInput 提供 deleteAdminUsersByUidTotpPause 操作的参数
type DeleteAdminUsersByUIDTOTPPauseInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDTOTPPauseInput) String() string {
	return "api.DeleteAdminUsersByUIDTOTPPauseInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDTOTPPauseInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDTOTPPause 调用 deleteAdminUsersByUidTotpPause 操作
func (c *Client) DeleteAdminUsersByUIDTOTPPause(
	ctx context.Context, input DeleteAdminUsersByUIDTOTPPauseInput,
) (DeleteAdminUsersByUIDTOTPPauseResponse, error) {
	return Call[DeleteAdminUsersByUIDTOTPPauseResponse](ctx, c, OpDeleteAdminUsersByUIDTOTPPause, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// PostAdminUsersByUIDPasswordResponse 返回数据，用于管理员更换账号密码
type PostAdminUsersByUIDPasswordResponse struct {
	// InitialPassword 包含新颁发的账号密码
	InitialPassword string `json:"initial_password"`
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDPasswordResponse) String() string {
	return "api.PostAdminUsersByUIDPasswordResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDPasswordResponse) GoString() string { return value.String() }

// PostAdminUsersByUIDPasswordInput 提供 postAdminUsersByUidPassword 操作的参数
type PostAdminUsersByUIDPasswordInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDPasswordInput) String() string {
	return "api.PostAdminUsersByUIDPasswordInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDPasswordInput) GoString() string { return value.String() }

// PostAdminUsersByUIDPassword 调用 postAdminUsersByUidPassword 操作
func (c *Client) PostAdminUsersByUIDPassword(
	ctx context.Context, input PostAdminUsersByUIDPasswordInput,
) (PostAdminUsersByUIDPasswordResponse, error) {
	return Call[PostAdminUsersByUIDPasswordResponse](ctx, c, OpPostAdminUsersByUIDPassword, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// PostAdminUsersByUIDLogoutAllResponse 返回数据，用于管理员终止账号会话
type PostAdminUsersByUIDLogoutAllResponse = MutationResult

// PostAdminUsersByUIDLogoutAllInput 提供 postAdminUsersByUidLogoutAll 操作的参数
type PostAdminUsersByUIDLogoutAllInput struct {
	// UID 提供路径参数 uid
	UID string
}

// String 返回省略字段值的类型描述
func (value PostAdminUsersByUIDLogoutAllInput) String() string {
	return "api.PostAdminUsersByUIDLogoutAllInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminUsersByUIDLogoutAllInput) GoString() string { return value.String() }

// PostAdminUsersByUIDLogoutAll 调用 postAdminUsersByUidLogoutAll 操作
func (c *Client) PostAdminUsersByUIDLogoutAll(
	ctx context.Context, input PostAdminUsersByUIDLogoutAllInput,
) (PostAdminUsersByUIDLogoutAllResponse, error) {
	return Call[PostAdminUsersByUIDLogoutAllResponse](ctx, c, OpPostAdminUsersByUIDLogoutAll, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
	})
}

// DeleteAdminUsersByUIDIdentitiesByIDResponse 返回数据以允许管理员解除平台身份关联
type DeleteAdminUsersByUIDIdentitiesByIDResponse = MutationResult

// DeleteAdminUsersByUIDIdentitiesByIDInput 提供 deleteAdminUsersByUidIdentitiesById 操作的参数
type DeleteAdminUsersByUIDIdentitiesByIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDIdentitiesByIDInput) String() string {
	return "api.DeleteAdminUsersByUIDIdentitiesByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDIdentitiesByIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDIdentitiesByID 调用 deleteAdminUsersByUidIdentitiesById 操作
func (c *Client) DeleteAdminUsersByUIDIdentitiesByID(
	ctx context.Context, input DeleteAdminUsersByUIDIdentitiesByIDInput,
) (DeleteAdminUsersByUIDIdentitiesByIDResponse, error) {
	return Call[DeleteAdminUsersByUIDIdentitiesByIDResponse](ctx, c, OpDeleteAdminUsersByUIDIdentitiesByID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
			"id":  input.ID,
		},
	})
}

// DeleteAdminUsersByUIDSessionsByIDResponse 返回数据以允许管理员终止一个会话
type DeleteAdminUsersByUIDSessionsByIDResponse = MutationResult

// DeleteAdminUsersByUIDSessionsByIDInput 提供 deleteAdminUsersByUidSessionsById 操作的参数
type DeleteAdminUsersByUIDSessionsByIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDSessionsByIDInput) String() string {
	return "api.DeleteAdminUsersByUIDSessionsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDSessionsByIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDSessionsByID 调用 deleteAdminUsersByUidSessionsById 操作
func (c *Client) DeleteAdminUsersByUIDSessionsByID(
	ctx context.Context, input DeleteAdminUsersByUIDSessionsByIDInput,
) (DeleteAdminUsersByUIDSessionsByIDResponse, error) {
	return Call[DeleteAdminUsersByUIDSessionsByIDResponse](ctx, c, OpDeleteAdminUsersByUIDSessionsByID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
			"id":  input.ID,
		},
	})
}

// DeleteAdminUsersByUIDAppsByIDResponse 返回数据以用于管理员撤销应用的授权
type DeleteAdminUsersByUIDAppsByIDResponse = MutationResult

// DeleteAdminUsersByUIDAppsByIDInput 提供 deleteAdminUsersByUidAppsById 操作的参数
type DeleteAdminUsersByUIDAppsByIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDAppsByIDInput) String() string {
	return "api.DeleteAdminUsersByUIDAppsByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDAppsByIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDAppsByID 调用 deleteAdminUsersByUidAppsById 操作
func (c *Client) DeleteAdminUsersByUIDAppsByID(
	ctx context.Context, input DeleteAdminUsersByUIDAppsByIDInput,
) (DeleteAdminUsersByUIDAppsByIDResponse, error) {
	return Call[DeleteAdminUsersByUIDAppsByIDResponse](ctx, c, OpDeleteAdminUsersByUIDAppsByID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
			"id":  input.ID,
		},
	})
}

// DeleteAdminUsersByUIDFactorsByKindResponse 返回数据以移除账号身份验证因素
type DeleteAdminUsersByUIDFactorsByKindResponse = MutationResult

// DeleteAdminUsersByUIDFactorsByKindInput 提供 deleteAdminUsersByUidFactorsByKind 操作的参数
type DeleteAdminUsersByUIDFactorsByKindInput struct {
	// UID 提供路径参数 uid
	UID string
	// Kind 提供路径参数 kind
	Kind string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDFactorsByKindInput) String() string {
	return "api.DeleteAdminUsersByUIDFactorsByKindInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDFactorsByKindInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDFactorsByKind 调用 deleteAdminUsersByUidFactorsByKind 操作
func (c *Client) DeleteAdminUsersByUIDFactorsByKind(
	ctx context.Context, input DeleteAdminUsersByUIDFactorsByKindInput,
) (DeleteAdminUsersByUIDFactorsByKindResponse, error) {
	return Call[DeleteAdminUsersByUIDFactorsByKindResponse](ctx, c, OpDeleteAdminUsersByUIDFactorsByKind, Arguments{
		Params: map[string]string{
			"uid":  input.UID,
			"kind": input.Kind,
		},
	})
}

// DeleteAdminUsersByUIDFactorsByKindByIDResponse 返回数据以移除一个账号验证因素凭据
type DeleteAdminUsersByUIDFactorsByKindByIDResponse = MutationResult

// DeleteAdminUsersByUIDFactorsByKindByIDInput 提供 deleteAdminUsersByUidFactorsByKindById 操作的参数
type DeleteAdminUsersByUIDFactorsByKindByIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// Kind 提供路径参数 kind
	Kind string
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminUsersByUIDFactorsByKindByIDInput) String() string {
	return "api.DeleteAdminUsersByUIDFactorsByKindByIDInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminUsersByUIDFactorsByKindByIDInput) GoString() string { return value.String() }

// DeleteAdminUsersByUIDFactorsByKindByID 调用 deleteAdminUsersByUidFactorsByKindById 操作
func (c *Client) DeleteAdminUsersByUIDFactorsByKindByID(
	ctx context.Context, input DeleteAdminUsersByUIDFactorsByKindByIDInput,
) (DeleteAdminUsersByUIDFactorsByKindByIDResponse, error) {
	return Call[DeleteAdminUsersByUIDFactorsByKindByIDResponse](ctx, c, OpDeleteAdminUsersByUIDFactorsByKindByID, Arguments{
		Params: map[string]string{
			"uid":  input.UID,
			"kind": input.Kind,
			"id":   input.ID,
		},
	})
}

// PatchAdminUsersByUIDResponse 返回管理员账号更新所需的数据
type PatchAdminUsersByUIDResponse = AdminUser

// PatchAdminUsersByUIDBody 为管理员账号更新提供载荷信息
type PatchAdminUsersByUIDBody = AdminUserInput

// PatchAdminUsersByUIDInput 提供 patchAdminUsersByUid 操作的参数
type PatchAdminUsersByUIDInput struct {
	// UID 提供路径参数 uid
	UID string
	// Body 为管理员账号更新提供载荷信息
	Body PatchAdminUsersByUIDBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminUsersByUIDInput) String() string { return "api.PatchAdminUsersByUIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminUsersByUIDInput) GoString() string { return value.String() }

// PatchAdminUsersByUID 调用 patchAdminUsersByUid 操作
func (c *Client) PatchAdminUsersByUID(
	ctx context.Context, input PatchAdminUsersByUIDInput,
) (PatchAdminUsersByUIDResponse, error) {
	return Call[PatchAdminUsersByUIDResponse](ctx, c, OpPatchAdminUsersByUID, Arguments{
		Params: map[string]string{
			"uid": input.UID,
		},
		Body: input.Body,
	})
}

// GetAdminClientsResponse 返回已注册的应用程序摘要页面
type GetAdminClientsResponse = Page[ApplicationSummary]

// GetAdminClientsSort 选择按注册时间或显示名称进行排序
type GetAdminClientsSort string

const (
	// GetAdminClientsSortNewest 选择 newest 选项
	GetAdminClientsSortNewest GetAdminClientsSort = "newest"
	// GetAdminClientsSortOldest 选择 oldest 选项
	GetAdminClientsSortOldest GetAdminClientsSort = "oldest"
	// GetAdminClientsSortNameAscending 选择 name_ascending 选项
	GetAdminClientsSortNameAscending GetAdminClientsSort = "name_ascending"
	// GetAdminClientsSortNameDescending 选择 name_descending 选项
	GetAdminClientsSortNameDescending GetAdminClientsSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminClientsSort) String() string { return "api.GetAdminClientsSort" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsSort) GoString() string { return value.String() }

// GetAdminClientsApplicationType 根据平台和交互模式过滤应用
type GetAdminClientsApplicationType string

const (
	// GetAdminClientsApplicationTypeTraditionalWeb 选择 traditional_web 选项
	GetAdminClientsApplicationTypeTraditionalWeb GetAdminClientsApplicationType = "traditional_web"
	// GetAdminClientsApplicationTypeSpa 选择 spa 选项
	GetAdminClientsApplicationTypeSpa GetAdminClientsApplicationType = "spa"
	// GetAdminClientsApplicationTypeNative 选择 native 选项
	GetAdminClientsApplicationTypeNative GetAdminClientsApplicationType = "native"
	// GetAdminClientsApplicationTypeWechatMini 选择 wechat_mini 选项
	GetAdminClientsApplicationTypeWechatMini GetAdminClientsApplicationType = "wechat_mini"
	// GetAdminClientsApplicationTypeAlipayMini 选择 alipay_mini 选项
	GetAdminClientsApplicationTypeAlipayMini GetAdminClientsApplicationType = "alipay_mini"
)

// String 返回省略字段值的类型描述
func (value GetAdminClientsApplicationType) String() string {
	return "api.GetAdminClientsApplicationType"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsApplicationType) GoString() string { return value.String() }

// GetAdminClientsQuery 提供该操作的 URL 查询参数
type GetAdminClientsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供最多 200 个字符的字面搜索词
	Q *string
	// Sort 选择按注册时间或显示名称进行排序
	Sort *GetAdminClientsSort
	// PageSize 选择页面大小为 25、50 或 100 个应用
	PageSize *int64
	// ApplicationType 根据平台和交互模式过滤应用
	ApplicationType *GetAdminClientsApplicationType
	// Disabled 通过禁用状态过滤应用
	Disabled *bool
	// AllowImpersonation 通过支持访问过滤应用
	AllowImpersonation *bool
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsQuery) String() string { return "api.GetAdminClientsQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminClientsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	if query.ApplicationType != nil {
		values.Set("application_type", string(*query.ApplicationType))
	}
	setQuery(values, "disabled", query.Disabled)
	setQuery(values, "allow_impersonation", query.AllowImpersonation)
	return values
}

// GetAdminClientsInput 提供 getAdminClients 操作的参数
type GetAdminClientsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminClientsQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsInput) String() string { return "api.GetAdminClientsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsInput) GoString() string { return value.String() }

// GetAdminClients 调用 getAdminClients 操作
func (c *Client) GetAdminClients(
	ctx context.Context, input GetAdminClientsInput,
) (GetAdminClientsResponse, error) {
	return Call[GetAdminClientsResponse](ctx, c, OpGetAdminClients, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// GetAdminClientsByIDMiniProgramsResponse 返回属于该应用的平台连接列表页面
type GetAdminClientsByIDMiniProgramsResponse = MiniProgramConnectionPage

// GetAdminClientsByIDMiniProgramsSort 选择按注册时间或显示名称进行排序
type GetAdminClientsByIDMiniProgramsSort string

const (
	// GetAdminClientsByIDMiniProgramsSortNewest 选择 newest 选项
	GetAdminClientsByIDMiniProgramsSortNewest GetAdminClientsByIDMiniProgramsSort = "newest"
	// GetAdminClientsByIDMiniProgramsSortOldest 选择 oldest 选项
	GetAdminClientsByIDMiniProgramsSortOldest GetAdminClientsByIDMiniProgramsSort = "oldest"
	// GetAdminClientsByIDMiniProgramsSortNameAscending 选择 name_ascending 选项
	GetAdminClientsByIDMiniProgramsSortNameAscending GetAdminClientsByIDMiniProgramsSort = "name_ascending"
	// GetAdminClientsByIDMiniProgramsSortNameDescending 选择 name_descending 选项
	GetAdminClientsByIDMiniProgramsSortNameDescending GetAdminClientsByIDMiniProgramsSort = "name_descending"
)

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDMiniProgramsSort) String() string {
	return "api.GetAdminClientsByIDMiniProgramsSort"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDMiniProgramsSort) GoString() string { return value.String() }

// GetAdminClientsByIDMiniProgramsPlatform 根据外部身份平台过滤连接
type GetAdminClientsByIDMiniProgramsPlatform string

const (
	// GetAdminClientsByIDMiniProgramsPlatformWechat 选择 wechat 选项
	GetAdminClientsByIDMiniProgramsPlatformWechat GetAdminClientsByIDMiniProgramsPlatform = "wechat"
	// GetAdminClientsByIDMiniProgramsPlatformAlipay 选择 alipay 选项
	GetAdminClientsByIDMiniProgramsPlatformAlipay GetAdminClientsByIDMiniProgramsPlatform = "alipay"
)

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDMiniProgramsPlatform) String() string {
	return "api.GetAdminClientsByIDMiniProgramsPlatform"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDMiniProgramsPlatform) GoString() string { return value.String() }

// GetAdminClientsByIDMiniProgramsQuery 提供该操作的 URL 查询参数
type GetAdminClientsByIDMiniProgramsQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Q 提供最多 200 个字符的字面搜索词
	Q *string
	// Sort 选择按注册时间或显示名称进行排序
	Sort *GetAdminClientsByIDMiniProgramsSort
	// PageSize 选择页面大小为 25、50 或 100 个连接
	PageSize *int64
	// Platform 根据外部身份平台过滤连接
	Platform *GetAdminClientsByIDMiniProgramsPlatform
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDMiniProgramsQuery) String() string {
	return "api.GetAdminClientsByIDMiniProgramsQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDMiniProgramsQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminClientsByIDMiniProgramsQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "q", query.Q)
	if query.Sort != nil {
		values.Set("sort", string(*query.Sort))
	}
	setQuery(values, "page_size", query.PageSize)
	if query.Platform != nil {
		values.Set("platform", string(*query.Platform))
	}
	return values
}

// GetAdminClientsByIDMiniProgramsInput 提供 getAdminClientsByIdMiniPrograms 操作的参数
type GetAdminClientsByIDMiniProgramsInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminClientsByIDMiniProgramsQuery
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDMiniProgramsInput) String() string {
	return "api.GetAdminClientsByIDMiniProgramsInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDMiniProgramsInput) GoString() string { return value.String() }

// GetAdminClientsByIDMiniPrograms 调用 getAdminClientsByIdMiniPrograms 操作
func (c *Client) GetAdminClientsByIDMiniPrograms(
	ctx context.Context, input GetAdminClientsByIDMiniProgramsInput,
) (GetAdminClientsByIDMiniProgramsResponse, error) {
	return Call[GetAdminClientsByIDMiniProgramsResponse](ctx, c, OpGetAdminClientsByIDMiniPrograms, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAdminClientsByIDMiniProgramsDirectResponse 返回属于该小程序凭据绑定的数据
type PostAdminClientsByIDMiniProgramsDirectResponse = MiniProgramConnection

// PostAdminClientsByIDMiniProgramsDirectBody 为拥有的小程序凭据绑定提供载荷
type PostAdminClientsByIDMiniProgramsDirectBody = DirectMiniProgramInput

// PostAdminClientsByIDMiniProgramsDirectInput 提供 postAdminClientsByIdMiniProgramsDirect 操作的参数
type PostAdminClientsByIDMiniProgramsDirectInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为拥有的小程序凭据绑定提供载荷
	Body PostAdminClientsByIDMiniProgramsDirectBody
}

// String 返回省略字段值的类型描述
func (value PostAdminClientsByIDMiniProgramsDirectInput) String() string {
	return "api.PostAdminClientsByIDMiniProgramsDirectInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminClientsByIDMiniProgramsDirectInput) GoString() string { return value.String() }

// PostAdminClientsByIDMiniProgramsDirect 调用 postAdminClientsByIdMiniProgramsDirect 操作
func (c *Client) PostAdminClientsByIDMiniProgramsDirect(
	ctx context.Context, input PostAdminClientsByIDMiniProgramsDirectInput,
) (PostAdminClientsByIDMiniProgramsDirectResponse, error) {
	return Call[PostAdminClientsByIDMiniProgramsDirectResponse](ctx, c, OpPostAdminClientsByIDMiniProgramsDirect, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// GetAdminClientsByIDResponse 返回已注册应用的相关数据信息
type GetAdminClientsByIDResponse = Application

// GetAdminClientsByIDInput 提供 getAdminClientsById 操作的参数
type GetAdminClientsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDInput) String() string { return "api.GetAdminClientsByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDInput) GoString() string { return value.String() }

// GetAdminClientsByID 调用 getAdminClientsById 操作
func (c *Client) GetAdminClientsByID(
	ctx context.Context, input GetAdminClientsByIDInput,
) (GetAdminClientsByIDResponse, error) {
	return Call[GetAdminClientsByIDResponse](ctx, c, OpGetAdminClientsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAdminClientsByIDLogoutDeliveriesResponse 返回一份隐去内容的注销通知投递结果页面
type GetAdminClientsByIDLogoutDeliveriesResponse = Page[ApplicationLogoutDelivery]

// GetAdminClientsByIDLogoutDeliveriesQuery 提供该操作的 URL 查询参数
type GetAdminClientsByIDLogoutDeliveriesQuery struct {
	// Page 标识请求的页码
	Page *int64
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDLogoutDeliveriesQuery) String() string {
	return "api.GetAdminClientsByIDLogoutDeliveriesQuery"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDLogoutDeliveriesQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminClientsByIDLogoutDeliveriesQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	return values
}

// GetAdminClientsByIDLogoutDeliveriesInput 提供 getAdminClientsByIdLogoutDeliveries 操作的参数
type GetAdminClientsByIDLogoutDeliveriesInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminClientsByIDLogoutDeliveriesQuery
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetAdminClientsByIDLogoutDeliveriesInput) String() string {
	return "api.GetAdminClientsByIDLogoutDeliveriesInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminClientsByIDLogoutDeliveriesInput) GoString() string { return value.String() }

// GetAdminClientsByIDLogoutDeliveries 调用 getAdminClientsByIdLogoutDeliveries 操作
func (c *Client) GetAdminClientsByIDLogoutDeliveries(
	ctx context.Context, input GetAdminClientsByIDLogoutDeliveriesInput,
) (GetAdminClientsByIDLogoutDeliveriesResponse, error) {
	return Call[GetAdminClientsByIDLogoutDeliveriesResponse](ctx, c, OpGetAdminClientsByIDLogoutDeliveries, Arguments{
		Query: input.Query.Values(),
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// PostAdminClientsResponse 返回应用注册的数据
type PostAdminClientsResponse struct {
	Application
	// ClientSecret 包含新颁发的客户端身份验证密钥
	ClientSecret *string `json:"client_secret,omitempty"`
}

// String 返回省略字段值的类型描述
func (value PostAdminClientsResponse) String() string { return "api.PostAdminClientsResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminClientsResponse) GoString() string { return value.String() }

// PostAdminClientsBody 为应用注册提供载荷信息
type PostAdminClientsBody = ApplicationInput

// PostAdminClientsInput 提供 postAdminClients 操作的参数
type PostAdminClientsInput struct {
	// Body 为应用注册提供载荷信息
	Body PostAdminClientsBody
}

// String 返回省略字段值的类型描述
func (value PostAdminClientsInput) String() string { return "api.PostAdminClientsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminClientsInput) GoString() string { return value.String() }

// PostAdminClients 调用 postAdminClients 操作
func (c *Client) PostAdminClients(
	ctx context.Context, input PostAdminClientsInput,
) (PostAdminClientsResponse, error) {
	return Call[PostAdminClientsResponse](ctx, c, OpPostAdminClients, Arguments{
		Params: map[string]string{},
		Body:   input.Body,
	})
}

// PatchAdminClientsByIDResponse 返回已注册应用的数据更新信息
type PatchAdminClientsByIDResponse = Application

// PatchAdminClientsByIDBody 为已注册的应用更新提供载荷信息
type PatchAdminClientsByIDBody = ApplicationUpdateInput

// PatchAdminClientsByIDInput 提供 patchAdminClientsById 操作的参数
type PatchAdminClientsByIDInput struct {
	// ID 提供路径参数 id
	ID string
	// Body 为已注册的应用更新提供载荷信息
	Body PatchAdminClientsByIDBody
}

// String 返回省略字段值的类型描述
func (value PatchAdminClientsByIDInput) String() string { return "api.PatchAdminClientsByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value PatchAdminClientsByIDInput) GoString() string { return value.String() }

// PatchAdminClientsByID 调用 patchAdminClientsById 操作
func (c *Client) PatchAdminClientsByID(
	ctx context.Context, input PatchAdminClientsByIDInput,
) (PatchAdminClientsByIDResponse, error) {
	return Call[PatchAdminClientsByIDResponse](ctx, c, OpPatchAdminClientsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
		Body: input.Body,
	})
}

// PostAdminClientsByIDRotateSecretResponse 返回应用程序身份验证密钥轮换的数据
type PostAdminClientsByIDRotateSecretResponse struct {
	// ClientSecret 包含新颁发的客户端身份验证密钥
	ClientSecret string `json:"client_secret"`
}

// String 返回省略字段值的类型描述
func (value PostAdminClientsByIDRotateSecretResponse) String() string {
	return "api.PostAdminClientsByIDRotateSecretResponse"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminClientsByIDRotateSecretResponse) GoString() string { return value.String() }

// PostAdminClientsByIDRotateSecretInput 提供 postAdminClientsByIdRotateSecret 操作的参数
type PostAdminClientsByIDRotateSecretInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value PostAdminClientsByIDRotateSecretInput) String() string {
	return "api.PostAdminClientsByIDRotateSecretInput"
}

// GoString 返回省略字段值的 Go 格式表示
func (value PostAdminClientsByIDRotateSecretInput) GoString() string { return value.String() }

// PostAdminClientsByIDRotateSecret 调用 postAdminClientsByIdRotateSecret 操作
func (c *Client) PostAdminClientsByIDRotateSecret(
	ctx context.Context, input PostAdminClientsByIDRotateSecretInput,
) (PostAdminClientsByIDRotateSecretResponse, error) {
	return Call[PostAdminClientsByIDRotateSecretResponse](ctx, c, OpPostAdminClientsByIDRotateSecret, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// DeleteAdminClientsByIDResponse 返回数据以移除已注册的应用
type DeleteAdminClientsByIDResponse = MutationResult

// DeleteAdminClientsByIDInput 提供 deleteAdminClientsById 操作的参数
type DeleteAdminClientsByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value DeleteAdminClientsByIDInput) String() string { return "api.DeleteAdminClientsByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value DeleteAdminClientsByIDInput) GoString() string { return value.String() }

// DeleteAdminClientsByID 调用 deleteAdminClientsById 操作
func (c *Client) DeleteAdminClientsByID(
	ctx context.Context, input DeleteAdminClientsByIDInput,
) (DeleteAdminClientsByIDResponse, error) {
	return Call[DeleteAdminClientsByIDResponse](ctx, c, OpDeleteAdminClientsByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}

// GetAdminAuditResponse 返回实例审计页面的数据
type GetAdminAuditResponse = Page[AuditRecord]

// GetAdminAuditQuery 提供该操作的 URL 查询参数
type GetAdminAuditQuery struct {
	// Page 标识请求的页码
	Page *int64
	// Event 根据操作标识符过滤审计记录
	Event *string
	// User 通过执行账号或受影响的资源过滤审计记录
	User *string
	// ClientID 通过关联的应用来过滤记录
	ClientID *string
	// Outcome 根据行动结果筛选审计记录
	Outcome *string
	// From 设置查询中包含的最早时间戳
	From *string
	// To 设置查询中包含的最新时间戳
	To *string
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditQuery) String() string { return "api.GetAdminAuditQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminAuditQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "page", query.Page)
	setQuery(values, "event", query.Event)
	setQuery(values, "user", query.User)
	setQuery(values, "client_id", query.ClientID)
	setQuery(values, "outcome", query.Outcome)
	setQuery(values, "from", query.From)
	setQuery(values, "to", query.To)
	return values
}

// GetAdminAuditInput 提供 getAdminAudit 操作的参数
type GetAdminAuditInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminAuditQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditInput) String() string { return "api.GetAdminAuditInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditInput) GoString() string { return value.String() }

// GetAdminAudit 调用 getAdminAudit 操作
func (c *Client) GetAdminAudit(
	ctx context.Context, input GetAdminAuditInput,
) (GetAdminAuditResponse, error) {
	return Call[GetAdminAuditResponse](ctx, c, OpGetAdminAudit, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// GetAdminAuditEventsResponse 返回记录审计事件的数据目录
type GetAdminAuditEventsResponse struct {
	// Groups 列出按标题分类的已记录审计事件
	Groups []AuditEventGroup `json:"groups"`
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditEventsResponse) String() string { return "api.GetAdminAuditEventsResponse" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditEventsResponse) GoString() string { return value.String() }

// GetAdminAuditEventsInput 提供 getAdminAuditEvents 操作的参数
type GetAdminAuditEventsInput struct {
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditEventsInput) String() string { return "api.GetAdminAuditEventsInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditEventsInput) GoString() string { return value.String() }

// GetAdminAuditEvents 调用 getAdminAuditEvents 操作
func (c *Client) GetAdminAuditEvents(
	ctx context.Context, input GetAdminAuditEventsInput,
) (GetAdminAuditEventsResponse, error) {
	return Call[GetAdminAuditEventsResponse](ctx, c, OpGetAdminAuditEvents, Arguments{
		Params: map[string]string{},
	})
}

// GetAdminAuditExportResponse 返回实例审计下载的数据
type GetAdminAuditExportResponse = []byte

// GetAdminAuditExportQuery 提供该操作的 URL 查询参数
type GetAdminAuditExportQuery struct {
	// Event 根据操作标识符过滤审计记录
	Event *string
	// User 通过执行账号或受影响的资源过滤审计记录
	User *string
	// ClientID 通过关联的应用来过滤记录
	ClientID *string
	// Outcome 根据行动结果筛选审计记录
	Outcome *string
	// From 设置查询中包含的最早时间戳
	From *string
	// To 设置查询中包含的最新时间戳
	To *string
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditExportQuery) String() string { return "api.GetAdminAuditExportQuery" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditExportQuery) GoString() string { return value.String() }

// Values 使用协议字段名对查询参数进行编码
func (query GetAdminAuditExportQuery) Values() url.Values {
	values := url.Values{}
	setQuery(values, "event", query.Event)
	setQuery(values, "user", query.User)
	setQuery(values, "client_id", query.ClientID)
	setQuery(values, "outcome", query.Outcome)
	setQuery(values, "from", query.From)
	setQuery(values, "to", query.To)
	return values
}

// GetAdminAuditExportInput 提供 getAdminAuditExport 操作的参数
type GetAdminAuditExportInput struct {
	// Query 提供该操作的 URL 查询参数
	Query GetAdminAuditExportQuery
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditExportInput) String() string { return "api.GetAdminAuditExportInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditExportInput) GoString() string { return value.String() }

// GetAdminAuditExport 调用 getAdminAuditExport 操作
func (c *Client) GetAdminAuditExport(
	ctx context.Context, input GetAdminAuditExportInput,
) (GetAdminAuditExportResponse, error) {
	return Call[GetAdminAuditExportResponse](ctx, c, OpGetAdminAuditExport, Arguments{
		Query:  input.Query.Values(),
		Params: map[string]string{},
	})
}

// GetAdminAuditByIDResponse 返回所选审计记录的数据
type GetAdminAuditByIDResponse = AuditRecord

// GetAdminAuditByIDInput 提供 getAdminAuditById 操作的参数
type GetAdminAuditByIDInput struct {
	// ID 提供路径参数 id
	ID string
}

// String 返回省略字段值的类型描述
func (value GetAdminAuditByIDInput) String() string { return "api.GetAdminAuditByIDInput" }

// GoString 返回省略字段值的 Go 格式表示
func (value GetAdminAuditByIDInput) GoString() string { return value.String() }

// GetAdminAuditByID 调用 getAdminAuditById 操作
func (c *Client) GetAdminAuditByID(
	ctx context.Context, input GetAdminAuditByIDInput,
) (GetAdminAuditByIDResponse, error) {
	return Call[GetAdminAuditByIDResponse](ctx, c, OpGetAdminAuditByID, Arguments{
		Params: map[string]string{
			"id": input.ID,
		},
	})
}
