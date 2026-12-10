package api

import (
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Error 无需响应体或凭据即可保持稳定的协议状态
type Error = sdkerrors.APIError[ErrorCode]

// Detail 返回已发布的类以及失败代码的 HTTP 状态，并报告该 SDK 是否知晓此情况
func (code ErrorCode) Detail() (ErrorCodeDetail, bool) {
	detail, known := errorCodeDetails[code]
	return detail, known
}

// CodeError 返回一个比较目标，该目标与携带给定失败代码的拒绝情况相匹配
func CodeError(code ErrorCode) error { return &Error{ErrorCode: code} }

// responseFailure 报告一个无法使用的响应，包括其 HTTP 状态和信封状态
func responseFailure(status, code int, stage string, cause error) *Error {
	return sdkerrors.NewAPIError[ErrorCode](status, code, sdkerrors.ErrAPIResponse.WithContext(stage).WithCause(cause))
}
