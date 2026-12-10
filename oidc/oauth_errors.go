package oidc

import "net/http"

const (
	// OAuthSourceCallback 在浏览器回调中标识的拒绝情况
	OAuthSourceCallback = "callback"
	// OAuthSourceTokenEndpoint 从令牌交换中识别拒绝
	OAuthSourceTokenEndpoint = "token_endpoint"
	// OAuthSourceIssuerEndpoint 标识来自其他签发方端点的拒绝
	OAuthSourceIssuerEndpoint = "issuer_endpoint"
	// OAuthSourceNativeResult 标识被拒绝的本地事务
	OAuthSourceNativeResult = "native_result"
	// OAuthCodeAuthorisationPending 标识 authorization_pending 拒绝原因码
	OAuthCodeAuthorisationPending = "authorization_pending"
	// OAuthCodeSlowDown 标识 slow_down 拒绝原因码
	OAuthCodeSlowDown = "slow_down"
	// OAuthCodeExpiredToken 标识 expired_token 拒绝原因码
	OAuthCodeExpiredToken = "expired_token"
	// OAuthCodeInvalidRequest 标识 invalid_request 拒绝原因码
	OAuthCodeInvalidRequest = "invalid_request"
	// OAuthCodeRequestURIUnsupported 标识 request_uri_not_supported 回调错误
	OAuthCodeRequestURIUnsupported = "request_uri_not_supported"
	// OAuthCodeInvalidClient 标识 invalid_client 拒绝原因码
	OAuthCodeInvalidClient = "invalid_client"
	// OAuthCodeInvalidGrant 标识 invalid_grant 拒绝原因码
	OAuthCodeInvalidGrant = "invalid_grant"
	// OAuthCodeUnauthorisedClient 标识 unauthorized_client 拒绝原因码
	OAuthCodeUnauthorisedClient = "unauthorized_client"
	// OAuthCodeUnsupportedGrantType 标识 unsupported_grant_type 拒绝原因码
	OAuthCodeUnsupportedGrantType = "unsupported_grant_type"
	// OAuthCodeInvalidScope 标识 invalid_scope 拒绝原因码
	OAuthCodeInvalidScope = "invalid_scope"
	// OAuthCodeInvalidToken 标识 invalid_token 拒绝原因码
	OAuthCodeInvalidToken = "invalid_token"
	// OAuthCodeAccessDenied 标识 access_denied 拒绝原因码
	OAuthCodeAccessDenied = "access_denied"
	// OAuthCodeServerError 标识 server_error 拒绝原因码
	OAuthCodeServerError = "server_error"
	// OAuthCodeTemporarilyUnavailable 标识 temporarily_unavailable 拒绝原因码
	OAuthCodeTemporarilyUnavailable = "temporarily_unavailable"
	// OAuthCodeLoginRequired 标识 login_required 拒绝原因码
	OAuthCodeLoginRequired = "login_required"
	// OAuthCodeInteractionRequired 标识 interaction_required 拒绝原因码
	OAuthCodeInteractionRequired = "interaction_required"
	// OAuthCodeConsentRequired 标识 consent_required 拒绝原因码
	OAuthCodeConsentRequired = "consent_required"
	// OAuthCodeAccountSelectionRequired 标识 account_selection_required 拒绝原因码
	OAuthCodeAccountSelectionRequired = "account_selection_required"
	// OAuthCodeUnsupportedResponseType 标识 unsupported_response_type 拒绝原因码
	OAuthCodeUnsupportedResponseType = "unsupported_response_type"
	// OAuthCodeRequestFailed 标识 request_failed 拒绝原因码
	OAuthCodeRequestFailed = "request_failed"
)

// callbackFailure 仅保留已识别的协议拒绝代码
func callbackFailure(code string) *OAuthError {
	switch code {
	case OAuthCodeAccessDenied, OAuthCodeLoginRequired, OAuthCodeInteractionRequired,
		OAuthCodeConsentRequired, OAuthCodeAccountSelectionRequired, OAuthCodeInvalidRequest,
		OAuthCodeInvalidScope, OAuthCodeUnauthorisedClient, OAuthCodeUnsupportedResponseType,
		OAuthCodeServerError, OAuthCodeTemporarilyUnavailable, OAuthCodeRequestURIUnsupported:
	default:
		code = OAuthCodeRequestFailed
	}
	return &OAuthError{Code: code, Status: http.StatusBadRequest, Source: OAuthSourceCallback}
}
