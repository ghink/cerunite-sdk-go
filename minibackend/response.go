package minibackend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// miniBackendJSON 输出大小受限的业务 API JSON 响应
func miniBackendJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// miniBackendFailure 在业务 API 返回错误时保留已脱敏的原生错误类别和限流重试时间
func miniBackendFailure(w http.ResponseWriter, status int, code string, err error) {
	payload := map[string]string{"error": code}
	var native *oidc.NativeError
	if errors.As(err, &native) && native.Status >= 400 && native.Status <= 599 {
		status = native.Status
		if native.ErrorKey != "" {
			payload["error_key"] = native.ErrorKey
		}
	}
	var limited *sdkerrors.RateLimitError
	if errors.As(err, &limited) {
		// 将限流等待时长向上取整为秒，供客户端决定下一次尝试时间
		seconds := int64((limited.RetryAfter + time.Second - 1) / time.Second)
		w.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
		status, payload["error"] = http.StatusTooManyRequests, "rate_limited"
	}
	miniBackendJSON(w, status, payload)
}

// miniBackendError 输出脱敏后的业务 API 错误响应
func miniBackendError(w http.ResponseWriter, status int, code string) {
	miniBackendJSON(w, status, map[string]string{"error": code})
}

// miniBackendBody 解码并校验业务 API 的请求正文
func miniBackendBody(w http.ResponseWriter, r *http.Request, dest any) bool {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if (err != nil && !errors.Is(err, io.EOF)) || !json.Valid(raw) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(dest) == nil
}
