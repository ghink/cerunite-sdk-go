package oidc

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/url"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// retryableRefreshError 在凭据消耗前保留已知的失败记录
type retryableRefreshError struct{ cause error }

// Error 返回原始的稳定 SDK 失败消息
func (e *retryableRefreshError) Error() string { return e.Unwrap().Error() }

// Unwrap 保留原始的依赖或协议失败
func (e *retryableRefreshError) Unwrap() error {
	if e == nil || e.cause == nil {
		return sdkerrors.ErrSDKFailure
	}
	return e.cause
}

// String 返回无凭据的 SDK 失败消息
func (e *retryableRefreshError) String() string { return e.Error() }

// GoString 返回无凭据的 SDK 失败表示
func (e *retryableRefreshError) GoString() string { return e.Error() }

// IsRefreshRetryable 报告刷新是否可以安全地重试未使用的凭据
func IsRefreshRetryable(err error) bool {
	var retryable *retryableRefreshError
	return errors.As(err, &retryable) && retryable != nil && retryable.cause != nil
}

// temporaryRefreshRejection 识别明确的临时令牌端点拒绝
func temporaryRefreshRejection(err error) bool {
	var rejection *OAuthError

	if !errors.As(err, &rejection) || rejection == nil || rejection.Code != OAuthCodeTemporarilyUnavailable {
		return false
	}

	return rejection.Status == http.StatusBadRequest || rejection.Status == http.StatusTooManyRequests || rejection.Status == http.StatusServiceUnavailable
}

// RefreshResult 通过刷新返回的验证令牌结果名称
type RefreshResult = TokenVerificationResult

// Refresh 验证返回的身份声明，如果验证失败，则保留已颁发的凭据
func (c *Client) Refresh(ctx context.Context, refreshToken, expectedSubject string) (*RefreshResult, error) {
	if refreshToken == "" || expectedSubject == "" {
		return nil, sdkerrors.ErrInvalidRefreshInput.WithContext("refresh.input")
	}
	if err := ctx.Err(); err != nil {
		return nil, &retryableRefreshError{cause: sdkerrors.WithContext(err, "refresh.before_request")}
	}

	key := sha256.Sum256([]byte(refreshToken))
	c.refreshMu.Lock()
	active := c.refreshCalls[key]
	if active != nil && active.subject != expectedSubject {
		c.refreshMu.Unlock()
		return nil, sdkerrors.ErrInvalidRefreshInput.WithContext("refresh.subject")
	}
	if active == nil {
		if c.refreshCalls == nil {
			c.refreshCalls = make(map[[32]byte]*refreshCall)
		}
		work, cancel := context.WithCancel(context.WithoutCancel(ctx))
		active = &refreshCall{subject: expectedSubject, done: make(chan struct{}), cancel: cancel}
		c.refreshCalls[key] = active
		go c.runRefresh(work, key, active, refreshToken)
	}
	active.waiters++
	c.refreshMu.Unlock()

	select {
	case <-active.done:
		return active.result.copy(), active.err

	// 调用方取消等待时返回上下文错误
	case <-ctx.Done():
		return c.cancelRefreshWait(key, active, ctx.Err())
	}
}

// refreshCall 保存一个正在进行的令牌交换的结果
type refreshCall struct {
	subject    string
	done       chan struct{}
	cancel     context.CancelFunc
	waiters    int
	exchanging bool
	result     *RefreshResult
	err        error
}

// runRefresh 将签发方的结果发布给所有剩余的调用者
func (c *Client) runRefresh(ctx context.Context, key [32]byte, call *refreshCall, refreshToken string) {
	defer call.cancel()
	result, err := c.refresh(ctx, refreshToken, call)
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()
	if c.refreshCalls[key] == call {
		delete(c.refreshCalls, key)
	}
	call.result, call.err = result, err
	close(call.done)
}

// cancelRefreshWait 当最后一个调用者离开时，取消共享工作，同时保留交流的不确定性
func (c *Client) cancelRefreshWait(key [32]byte, call *refreshCall, failure error) (*RefreshResult, error) {
	c.refreshMu.Lock()
	select {
	case <-call.done:
		c.refreshMu.Unlock()
		return call.result.copy(), call.err
	default:
	}

	cause := sdkerrors.WithContext(failure, "refresh.wait")
	call.waiters--
	if call.waiters != 0 {
		c.refreshMu.Unlock()
		return nil, cause
	}
	call.cancel()
	if call.exchanging {
		// 当签发方已经返回了旋转的凭据时，保留该结果
		c.refreshMu.Unlock()
		<-call.done
		return call.result.copy(), call.err
	}
	delete(c.refreshCalls, key)
	c.refreshMu.Unlock()
	return nil, &retryableRefreshError{cause: cause}
}

// copy 在调用者之间隔离公共结果及其可变的声明
func (r *TokenVerificationResult) copy() *TokenVerificationResult {
	if r == nil {
		return nil
	}
	out := *r
	if r.Claims != nil {
		claims := *r.Claims
		claims.Audience = append([]byte(nil), claims.Audience...)
		claims.Values = cloneClaimMap(claims.Values)
		out.Claims = &claims
	}
	return &out
}

// cloneClaimMap 复制 JSON 声明对象的字段
func cloneClaimMap(source map[string]any) map[string]any {
	copied := make(map[string]any, len(source))
	for key, item := range source {
		copied[key] = cloneClaimValue(item)
	}
	return copied
}

// cloneClaimValue 复制嵌套的 JSON 声明容器
func cloneClaimValue(value any) any {
	// 递归复制声明中的对象和数组，调用方修改副本时不会影响已保存的身份信息
	switch source := value.(type) {
	case map[string]any:
		return cloneClaimMap(source)
	case []any:
		copied := make([]any, len(source))
		for index, item := range source {
			copied[index] = cloneClaimValue(item)
		}
		return copied
	default:
		return value
	}
}

// refresh 准备签发方的依赖项，交换凭据并验证结果
func (c *Client) refresh(ctx context.Context, refreshToken string, call *refreshCall) (*RefreshResult, error) {
	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, err := c.Discover(ctx)

	if err != nil {
		return nil, &retryableRefreshError{cause: err}
	}

	if err = c.prepareSigningKeys(ctx, doc); err != nil {
		cause := sdkerrors.WithContext(err, "refresh_preparation")
		return nil, &retryableRefreshError{cause: cause}
	}

	// 仅在依赖项验证完成后才轮换凭据
	c.refreshMu.Lock()
	err = ctx.Err()
	call.exchanging = err == nil
	c.refreshMu.Unlock()
	if err != nil {
		return nil, &retryableRefreshError{cause: sdkerrors.WithContext(err, "refresh.before_request")}
	}

	started := time.Now()
	tokens, err := c.exchangeTokens(ctx, doc, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})

	if err != nil {
		if temporaryRefreshRejection(err) {
			return nil, &retryableRefreshError{cause: err}
		}

		return nil, err
	}

	if tokens.RefreshToken == "" && tokens.validBearer() {
		tokens.RefreshToken = refreshToken
	}

	recovery := &tokenVerification{
		client: c, tokens: &tokens, subject: call.subject, operation: "refresh", expiresAt: tokenDeadline(started, tokens.ExpiresIn),
	}
	return recovery.retry(ctx)
}
