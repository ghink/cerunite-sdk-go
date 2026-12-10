package transport

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// RetryAfter 读取一个有限范围的增量或 HTTP 日期，并报告服务器是否提供了有效的提示信息
func RetryAfter(response *http.Response) (time.Duration, bool) {
	value := strings.TrimSpace(response.Header.Get("Retry-After"))
	if value == "" || len(value) > 128 {
		return 0, false
	}
	if strings.Trim(value, "0123456789") == "" {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return 24 * time.Hour, true
		}
		return time.Duration(min(seconds, 86400)) * time.Second, true
	}

	date, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	now := time.Now()
	if strings.Contains(value, "-") {
		// 根据接收方的时钟，解释这个两位数的年份
		limit := now.UTC().AddDate(50, 0, 0)
		if next := date.AddDate(100, 0, 0); !next.After(limit) {
			date = next
		} else if date.After(limit) {
			date = date.AddDate(-100, 0, 0)
		}
	}
	return min(max(date.Sub(now), 0), 24*time.Hour), true
}

// RateLimit 在不替换原始协议失败的情况下，附加一个常见的配额类别
func RateLimit(response *http.Response, failure error) error {
	if response.StatusCode != http.StatusTooManyRequests {
		return failure
	}
	delay, valid := RetryAfter(response)
	if !valid {
		delay = time.Minute
	}
	return sdkerrors.RateLimited(delay, failure)
}
