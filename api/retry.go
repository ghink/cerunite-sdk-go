package api

import (
	"net/http"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
)

// responseRetryAfter 从 API 响应中读取一个有限的重试延迟
func responseRetryAfter(response *http.Response) time.Duration {
	delay, _ := transport.RetryAfter(response)
	return delay
}
