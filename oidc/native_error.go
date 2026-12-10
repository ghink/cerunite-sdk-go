package oidc

import (
	"encoding/json"
	"errors"
	"net/http"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// NativeError 包含经过清理的本地身份协议拒绝处理
type NativeError = sdkerrors.NativeError

// nativeResponseFailure 仅保留与响应状态一致的已知恢复密钥
func nativeResponseFailure(response *http.Response, body []byte) error {
	failure := &NativeError{Status: response.StatusCode, Code: response.StatusCode}
	var envelope struct {
		Code     int    `json:"code"`
		ErrorKey string `json:"error_key"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Code == response.StatusCode && nativeFailureStatus(envelope.ErrorKey) == response.StatusCode {
		failure.ErrorKey = envelope.ErrorKey
	}
	return sdkerrors.WithContext(failure, "native_response")
}

// nativeFailureStatus 标识支持的本地恢复密钥所返回的预期 HTTP 状态
func nativeFailureStatus(key string) int {
	switch key {
	case "native_login_expired", "native_platform_login_rejected", "request_invalid", "contact_identifier_invalid", "authentication_verification":
		return 400
	case "access_forbidden", "account_security_setup_required", "application_registration_unavailable", "contact_registration_unavailable":
		return 403
	case "native_interaction_changed", "association_account_changed", "association_account_exists", "platform_identity_linked":
		return 409
	case "rate_limited", "verification_delivery_limited":
		return 429
	case "platform_unavailable", "service_unavailable":
		return 503
	}
	return 0
}

// nativeFailure 在签发方确认凭证无效或过期后，才丢弃凭证
func (f *MiniLogin) nativeFailure(err error) error {
	var rejection *NativeError
	if errors.As(err, &rejection) && rejection.Status == 400 && rejection.ErrorKey == "native_login_expired" {
		f.forget()
	}
	return err
}
