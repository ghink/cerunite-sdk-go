package oidc

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// DeviceLoginInfo 包含面向用户的设备码和验证说明
type DeviceLoginInfo struct {
	// UserCode 在批准前，用户必须对比的代码
	UserCode string
	// VerificationURI 包含可信浏览器验证页面
	VerificationURI string
	// VerificationURIComplete 包含带有用户代码的验证页面
	VerificationURIComplete string
	// ExpiresAt 设置本地设备请求截止时间
	ExpiresAt time.Time
	// PollInterval 包含两次轮询之间的当前延迟
	PollInterval time.Duration
	// NextPollAt 设置允许的最早下一次轮询时间
	NextPollAt time.Time
}

// DeviceLogin 保留私有设备凭据并同步本地轮询
type DeviceLogin struct {
	mu      sync.Mutex
	polling chan struct{}
	client  *Client
	code    string
	info    DeviceLoginInfo
	closed  bool
}

// Info 返回可公开的登录事务信息
func (d *DeviceLogin) Info() DeviceLoginInfo {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.info
}

// validDeviceUserCode 验证设备验证码格式
func validDeviceUserCode(code string) bool {
	if len(code) != 9 || code[4] != '-' {
		return false
	}
	for i, c := range code {
		if i != 4 && !strings.ContainsRune("BCDFGHJKLMNPQRSTVWXZ", c) {
			return false
		}
	}
	return true
}

// Poll 验证已获批准的登录，遇到临时错误时延迟重试
// 验证失败时，TokenVerificationError 保留已经完成的令牌交换结果
func (d *DeviceLogin) Poll(ctx context.Context) (*LoginResult, error) {
	if d.polling == nil {
		return nil, sdkerrors.ErrInvalidDeviceLogin.WithContext("device.poll")
	}
	select {
	case d.polling <- struct{}{}:
		defer func() { <-d.polling }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	info := d.Info()
	if d.closed || !info.ExpiresAt.After(time.Now()) {
		d.close()
		return nil, sdkerrors.ErrInvalidDeviceLogin.WithContext("device.poll")
	}
	if time.Now().Before(info.NextPollAt) {
		return nil, sdkerrors.ErrDevicePending.WithContext("device.poll")
	}

	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, e := d.client.Discover(ctx)
	if e != nil {
		if ctx.Err() == nil && transientDeviceFailure(e) {
			return nil, d.deferPoll(e)
		}
		d.close()
		return nil, e
	}

	// 仅保留设备凭据以应对待处理的或临时性的故障
	started := time.Now()
	tokens, e := d.client.exchangeTokens(ctx, doc, url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "device_code": {d.code}})
	if e != nil {
		return nil, d.pollFailure(ctx, e)
	}

	d.close()
	return d.client.verifyLoginTokens(ctx, tokens, started, "", "device")
}

// pollFailure 在交换失败之后，更新下一次轮询或清除凭据
func (d *DeviceLogin) pollFailure(ctx context.Context, e error) error {
	var oauth *OAuthError
	if errors.As(e, &oauth) && oauth != nil && oauth.Status == http.StatusBadRequest &&
		(oauth.Code == OAuthCodeAuthorisationPending || oauth.Code == OAuthCodeSlowDown) {
		d.mu.Lock()
		defer d.mu.Unlock()
		if oauth.Code == OAuthCodeSlowDown {
			// 服务端要求放慢轮询时延长下一次等待时间，保留当前设备授权
			d.info.PollInterval += 5 * time.Second
		}
		d.info.NextPollAt = time.Now().Add(d.info.PollInterval)
		return sdkerrors.ErrDevicePending.WithContext("device.poll").WithCause(e)
	}
	if ctx.Err() == nil && transientDeviceFailure(e) {
		return d.deferPoll(e)
	}
	d.close()
	return e
}

// transientDeviceFailure 标识限流、服务器中断和可重试的传输失败
func transientDeviceFailure(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, sdkerrors.ErrRateLimited) || errors.Is(err, sdkerrors.ErrIssuerRequestFailed) {
		return true
	}
	var metadata *sdkerrors.IssuerMetadataError
	if errors.As(err, &metadata) && metadata != nil {
		return metadata.Status == http.StatusRequestTimeout || metadata.Status >= 500
	}
	var oauth *OAuthError
	return errors.As(err, &oauth) && oauth != nil &&
		(oauth.Code == OAuthCodeTemporarilyUnavailable || oauth.Code == OAuthCodeServerError || oauth.Code == OAuthCodeRequestFailed) &&
		(oauth.Status == http.StatusTooManyRequests || oauth.Status == http.StatusRequestTimeout || oauth.Status >= 500)
}

// deferPoll 保留设备凭据并增加再次轮询前的延迟时间
func (d *DeviceLogin) deferPoll(err error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.info.PollInterval = min(d.info.PollInterval*2, max(d.info.PollInterval, time.Minute))
	delay := d.info.PollInterval
	var limited *sdkerrors.RateLimitError
	if errors.As(err, &limited) {
		delay = max(delay, limited.RetryAfter)
	}
	d.info.NextPollAt = time.Now().Add(delay)
	return sdkerrors.ErrDevicePending.WithContext("device.poll").WithCause(err)
}

// Wait 持续查询，直至获得批准、被最终拒绝、到期或调用者取消
func (d *DeviceLogin) Wait(ctx context.Context) (*LoginResult, error) {
	for {
		info := d.Info()
		delay := time.Until(info.NextPollAt)
		if until := time.Until(info.ExpiresAt); until < delay {
			delay = until
		}
		if delay < 0 {
			delay = 0
		}

		timer := time.NewTimer(delay)
		select {
		// 调用方取消等待时返回上下文错误
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}

		result, e := d.Poll(ctx)
		if !errors.Is(e, sdkerrors.ErrDevicePending) {
			return result, e
		}
	}
}

// close 标记设备登录事务已完成
func (d *DeviceLogin) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	d.code = ""
	d.info.NextPollAt = time.Time{}
}

// Forget 清除本地保留的设备凭据
func (d *DeviceLogin) Forget() {
	if d.polling != nil {
		d.polling <- struct{}{}
		defer func() { <-d.polling }()
	}
	d.close()
}
