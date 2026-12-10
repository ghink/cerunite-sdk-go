package minibackend

import (
	"errors"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
	"net/http"
	"time"
)

// routeSession 在业务会话锁下处理经过验证的操作
func (b *Backend) routeSession(w http.ResponseWriter, r *http.Request, key string, s *miniBusinessSession) {
	if !miniBackendBody(w, r, new(struct{})) {
		miniBackendError(w, 400, "invalid_request")
		return
	}

	// 在调用者持有会话锁的情况下执行操作
	switch r.URL.Path {
	case "/status":
		b.pollSession(w, r, key, s)
	case "/cancel":
		if s.login != nil {
			miniBackendError(w, 409, "already_signed_in")
			return
		}

		if s.flow != nil {
			if e := s.flow.Cancel(r.Context()); e != nil {
				if s.flow.Closed() {
					s.flow = nil
				}
				miniBackendFailure(w, 502, "login_cancel_failed", e)
				return
			}
			s.flow = nil
		}

		if s.verification != nil {
			if err := b.revokeSession(r.Context(), s); err != nil {
				miniBackendFailure(w, 502, "login_cancel_failed", err)
				return
			}
		}
		miniBackendJSON(w, 200, map[string]string{"status": "anonymous"})

	case "/me":
		b.identity(w, r, s)
	case "/logout":

		s.closing = true
		if s.flow != nil {
			if e := s.flow.Cancel(r.Context()); e != nil && !errors.Is(e, sdkerrors.ErrInvalidMiniLogin) && !s.flow.Closed() {
				miniBackendError(w, 502, "logout_retry_required")
				return
			}
			s.flow.Forget()
			s.flow = nil
		}

		if s.login != nil || s.verification != nil {
			if e := b.revokeSession(r.Context(), s); e != nil {
				miniBackendError(w, 502, "logout_retry_required")
				return
			}
			s.login = nil
		}
		b.remove(key, s)
		miniBackendJSON(w, 200, map[string]string{"status": "signed_out"})
	}
}

// identity 验证并返回业务会话的账号身份
func (b *Backend) identity(w http.ResponseWriter, r *http.Request, s *miniBusinessSession) {
	if s.login == nil {
		miniBackendError(w, 401, "login_required")
		return
	}
	if s.verification != nil || !b.now().Add(15*time.Second).Before(s.accessDeadline) {
		if err := b.refreshSession(r.Context(), s); err != nil {
			miniBackendError(w, 502, "session_refresh_failed")
			return
		}
	}

	// 用刷新后的访问令牌核对业务身份，确认成功后才返回已登录状态
	if _, e := b.config.Client.UserInfo(r.Context(), s.login.Tokens.AccessToken, s.login.Claims.Subject); e != nil {
		var oauth *oidc.OAuthError
		if errors.Is(e, sdkerrors.ErrInvalidUserInfoResponse) || errors.As(e, &oauth) && (oauth.Status == 400 || oauth.Status == 401) {
			s.closing = true
			miniBackendError(w, 401, "business_identity_expired")
			return
		}
		miniBackendError(w, 502, "identity_check_failed")
		return
	}
	b.signedIn(w, s)
}
