package sdkerrors

import "time"

// ErrRateLimited 标识被服务配额拒绝的请求
var ErrRateLimited = newFault("request rate limited")

// RateLimitError 具有有限的重试延迟，并且原始协议失败
type RateLimitError struct {
	// RetryAfter 在再次尝试之前限制延迟
	RetryAfter time.Duration `json:"retry_after"`
	cause      error
}

// RateLimited 以有限的延迟和保留的原因引发配额失败
func RateLimited(delay time.Duration, cause error) *RateLimitError {
	return &RateLimitError{RetryAfter: min(max(delay, time.Second), 24*time.Hour), cause: cause}
}

// Error 返回稳定的配额失败消息
func (e *RateLimitError) Error() string { return ErrRateLimited.Error() }

// Unwrap 暴露配额哨兵错误和任何原始协议故障
func (e *RateLimitError) Unwrap() []error {
	if e == nil || e.cause == nil {
		return []error{ErrRateLimited}
	}

	return []error{ErrRateLimited, e.cause}
}

// String 返回带有诊断信息的响应，但不包含协议数据
func (e *RateLimitError) String() string { return e.Error() }

// GoString 返回 Go 诊断信息，不包括协议响应数据
func (e *RateLimitError) GoString() string { return e.Error() }
