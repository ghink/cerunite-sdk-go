package minibackend

import (
	"context"
	"errors"
	"net/http"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// beginSessionLogin 为锁定的业务会话启动平台登录
func (b *Backend) beginSessionLogin(w http.ResponseWriter, r *http.Request, s *miniBusinessSession) {
	var in struct {
		Code string `json:"code"`
	}
	if !miniBackendBody(w, r, &in) {
		miniBackendError(w, 400, "invalid_request")
		return
	}

	// 同一业务会话只保留一个登录或验证流程，新的登录不能覆盖未完成的操作
	if s.flow != nil || s.login != nil || s.verification != nil {
		miniBackendError(w, 409, "login_already_started")
		return
	}

	flow, e := b.config.Client.BeginMiniLogin(r.Context(), oidc.MiniLoginOptions{
		ConnectionID: b.config.ConnectionID, PlatformCode: in.Code, RedirectURI: b.config.RedirectURI,
		Scopes: []string{"openid", "profile", "offline_access"},
	})
	if e != nil {
		miniBackendFailure(w, 502, "login_start_failed", e)
		return
	}
	s.flow = flow
	info := flow.Info()
	miniBackendJSON(w, 200, map[string]any{"status": info.Status, "expires_at": info.ExpiresAt.Unix()})
}

// associateSession 为锁定的会话完成原生账号交互
func (b *Backend) associateSession(w http.ResponseWriter, r *http.Request, s *miniBusinessSession) {
	var input oidc.MiniInteractionInput
	if !miniBackendBody(w, r, &input) || s.flow == nil || s.login != nil {
		miniBackendError(w, 400, "invalid_interaction")
		return
	}
	result, err := s.flow.Interaction(r.Context(), input)
	if err != nil {
		miniBackendFailure(w, 400, "interaction_failed", err)
		return
	}
	miniBackendJSON(w, 200, result)
}

// pollSession 完成登录后，轮换其业务凭据
func (b *Backend) pollSession(w http.ResponseWriter, r *http.Request, key string, s *miniBusinessSession) {
	if s.login != nil {
		b.identity(w, r, s)
		return
	}
	if s.flow == nil && s.verification == nil {
		miniBackendJSON(w, 200, map[string]string{"status": "anonymous"})
		return
	}

	result, deadline, err := b.verifySessionLogin(r.Context(), s)
	if errors.Is(err, sdkerrors.ErrDevicePending) {
		miniBackendJSON(w, 200, map[string]string{"status": "pending"})
		return
	}
	if err != nil {
		miniBackendFailure(w, 502, "login_check_failed", err)
		return
	}

	// 在登录完成后替换匿名会话凭据
	token, e := oidc.NewBrowserBinding()
	if e != nil {
		s.login = result
		s.flow = nil
		s.closing = true
		miniBackendError(w, 500, "session_rotation_failed")
		return
	}

	s.flow = nil
	s.login = result
	s.accessDeadline = deadline
	b.mu.Lock()
	completed := b.now()
	if b.closed || !completed.Before(s.expires) || result.Tokens.RefreshToken == "" {
		b.mu.Unlock()
		s.closing = true
		miniBackendError(w, 401, "business_session_expired")
		return
	}
	s.expires = completed.Add(b.config.SessionTTL)
	delete(b.sessions, key)
	b.sessions[businessTokenHash(token)] = s
	b.mu.Unlock()
	miniBackendJSON(w, 200, map[string]any{
		"status": "signed_in", "session_token": token, "expires_in": int(b.config.SessionTTL.Seconds()),
		"user": map[string]string{"uid": result.Claims.Subject},
	})
}

// verifySessionLogin 在交换后，对保留的响应进行实时验证或确认
func (b *Backend) verifySessionLogin(ctx context.Context, s *miniBusinessSession) (*oidc.LoginResult, time.Time, error) {
	if s.verification != nil {
		// 手中已有待验证的令牌时先重试验证，避免再次轮询并重复领取
		verified, err := s.verification.Retry(ctx)
		if err != nil {
			return nil, time.Time{}, err
		}
		s.verification = nil
		return &oidc.LoginResult{Tokens: verified.Tokens, Claims: verified.Claims}, verified.ExpiresAt, nil
	}

	started := b.now()
	result, err := s.flow.Poll(ctx)
	if err != nil {
		if errors.As(err, &s.verification) || s.flow.Closed() {
			s.flow = nil
		}
		return nil, time.Time{}, err
	}
	return result, started.Add(time.Duration(result.Tokens.ExpiresIn) * time.Second), nil
}
