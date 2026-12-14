package sdkerrors

import "time"

// APIError 在浏览器 API 出现失败时，带有有限响应时间的元数据
type APIError[FailureCode ~string] struct {
	// ErrorKey 包含服务器建议的恢复操作
	ErrorKey string `json:"error_key"`
	// ErrorCode 包含故障的稳定标识符
	ErrorCode FailureCode `json:"error_code"`
	// Status 包含响应 HTTP 状态
	Status int `json:"status"`
	// Code 包含 JSON 信封状态
	Code int `json:"code"`
	// PublicMessage 包含服务器为拒绝操作发布的本地化限制消息
	PublicMessage string `json:"-"`
	// RetryAfter 携带有界服务器重试延迟
	RetryAfter time.Duration `json:"retry_after"`
	// Validation 标识被拒绝的配置字段及其可选的边界
	Validation *FieldValidation `json:"validation"`
	category   *ContextError
}

// NewAPIError 携带带有机密传输或响应失败的消息，支持以下状态：
func NewAPIError[FailureCode ~string](status, code int, category *ContextError) *APIError[FailureCode] {
	return &APIError[FailureCode]{Status: status, Code: code, category: category}
}

// Error 返回稳定的 SDK 失败类别
func (e *APIError[FailureCode]) Error() string { return e.Unwrap().Error() }

// Unwrap 保留分类及其原因
func (e *APIError[FailureCode]) Unwrap() error {
	if e == nil || e.category == nil {
		return ErrAPIRejected
	}
	return e.category
}

// Is 报告目标是否携带相同的失败代码
func (e *APIError[FailureCode]) Is(target error) bool {
	other, ok := target.(*APIError[FailureCode])
	return ok && e != nil && other != nil && other.ErrorCode != "" && other.ErrorCode == e.ErrorCode
}

// String 返回稳定的错误类别，不返回响应文本
func (e *APIError[FailureCode]) String() string { return e.Error() }

// GoString 返回稳定的错误类别，不返回响应文本
func (e *APIError[FailureCode]) GoString() string { return e.Error() }

// PersonalError 包含被拒绝的个人 API 请求的清理后的状态信息
type PersonalError struct {
	// Status 包含被拒绝的 HTTP 状态
	Status int `json:"status"`
}

// Error 返回稳定的 SDK 失败类别
func (e *PersonalError) Error() string { return ErrPersonalRejected.Error() }

// Unwrap 返回稳定的 SDK 失败类别
func (e *PersonalError) Unwrap() error { return ErrPersonalRejected }

// ManagementError 包含被拒绝的管理 API 请求的清理后的状态信息
type ManagementError struct {
	// Status 包含被拒绝的响应状态码
	Status int `json:"status"`
	// Code 包含被拒绝的令牌或撤销请求的受限 OAuth 错误代码
	Code string `json:"code"`
	// Validation 标识被拒绝的配置字段
	Validation *FieldValidation `json:"validation"`
}

// Error 返回稳定的 SDK 失败类别
func (e *ManagementError) Error() string { return ErrManagementRejected.Error() }

// Unwrap 返回稳定的 SDK 失败类别
func (e *ManagementError) Unwrap() error { return ErrManagementRejected }

// OAuthError 包含经过清理的签发方拒绝信息
type OAuthError struct {
	// Code 包含允许的自助授权拒绝代码
	Code string `json:"code"`
	// Status 包含签发方 HTTP 状态
	Status int `json:"status"`
	// Source 确定拒绝消息的接收位置
	Source string `json:"source"`
}

// Error 返回稳定的 SDK 失败类别
func (e *OAuthError) Error() string { return ErrOAuthRejected.Error() }

// Unwrap 返回稳定的 SDK 失败类别
func (e *OAuthError) Unwrap() error { return ErrOAuthRejected }

// NativeError 包含经过清理的本地身份协议拒绝处理
type NativeError struct {
	// Status 记录签发方的 HTTP 状态
	Status int `json:"status"`
	// Code 记录验证后的响应代码或信封无效时的 HTTP 状态
	Code int `json:"code"`
	// ErrorKey 按已识别的错误键选择原生登录恢复操作，省略签发方的消息原文
	ErrorKey string `json:"error_key"`
}

// Error 返回稳定的原生拒绝类别
func (e *NativeError) Error() string { return ErrNativeRejected.Error() }

// Unwrap 返回稳定的 SDK 失败类别
func (e *NativeError) Unwrap() error { return ErrNativeRejected }

// String 返回无故障的原生拒绝消息
func (e *NativeError) String() string { return e.Error() }

// GoString 返回一个无故障的本地拒绝表示形式
func (e *NativeError) GoString() string { return e.Error() }

// ErrIssuerMetadataRejected 检查签发方元数据时的 HTTP 响应是否失败
var ErrIssuerMetadataRejected = newFault("issuer metadata rejected")

// IssuerMetadataError 保存发现文档或 JWKS 请求被拒绝时的 HTTP 状态码
type IssuerMetadataError struct {
	// Status 记录签发方的 HTTP 状态
	Status int `json:"status"`
}

// Error 返回稳定的元数据拒绝类别
func (e *IssuerMetadataError) Error() string { return ErrIssuerMetadataRejected.Error() }

// Unwrap 返回稳定的元数据拒绝类别
func (e *IssuerMetadataError) Unwrap() error { return ErrIssuerMetadataRejected }
