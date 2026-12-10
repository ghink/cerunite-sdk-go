package oidc

import (
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// checkRegistration 验证会话的生命周期和签发的身份有效性
func (s *MemorySessionRegistry) checkRegistration(id string, claims *Claims, expires, now time.Time) (time.Time, error) {
	// 验证已验证的身份和应用会话生命周期
	if id == "" ||
		len(id) > 256 ||
		claims == nil ||
		claims.Issuer != s.issuer ||
		claims.Subject == "" ||
		len(claims.Subject) > 256 ||
		claims.SessionID == "" ||
		len(claims.SessionID) > 256 ||
		claims.IssuedAt <= 0 ||
		claims.ExpiresAt <= now.Unix()-60 ||
		claims.IssuedAt > now.Unix()+60 ||
		claims.ExpiresAt <= claims.IssuedAt ||
		claims.ExpiresAt-claims.IssuedAt > 3600 ||
		!expires.After(now) ||
		expires.After(now.Add(90*24*time.Hour)) {
		return time.Time{}, sdkerrors.ErrInvalidSessionRegistration
	}

	matched, err := trustedIDAudience(claims.Audience, s.client, claims.AuthorizedParty, s.trustedAudiences)
	if err != nil {
		return time.Time{}, sdkerrors.ErrInvalidSessionRegistration.WithContext("session_registration.audience").WithCause(err)
	}

	if !matched {
		return time.Time{}, sdkerrors.ErrInvalidSessionRegistration
	}

	authenticated := time.Unix(claims.IssuedAt, 0)

	if claims.AuthTime != 0 {
		if claims.AuthTime < 0 || claims.AuthTime > claims.IssuedAt+60 {
			return time.Time{}, sdkerrors.ErrInvalidSessionRegistration
		}

		authenticated = time.Unix(claims.AuthTime, 0)
	}

	return authenticated, nil
}
