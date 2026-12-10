package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestAPIQuotaRetryMetadata 在不改变 API 错误类别的情况下保留有界重试提示
func TestAPIQuotaRetryMetadata(t *testing.T) {
	for _, fixture := range []struct {
		header string
		hint   time.Duration
		wait   time.Duration
	}{
		{"125", 125 * time.Second, 125 * time.Second}, {"0", 0, time.Second},
		{"", 0, time.Minute}, {"-1", 0, time.Minute}, {"1.5", 0, time.Minute}, {"Infinity", 0, time.Minute},
		{"7200", 2 * time.Hour, 2 * time.Hour}, {"9999999999", 24 * time.Hour, 24 * time.Hour},
		{strings.Repeat("9", 60), 24 * time.Hour, 24 * time.Hour}, {fmt.Sprintf("%sx", strings.Repeat("9", 60)), 0, time.Minute},
	} {
		response := &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{fixture.header}}}
		err := decode(response, []byte(`{"code":429,"msg":"Try again later","data":null}`), nil)
		var failure *Error
		var limited *sdkerrors.RateLimitError

		if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) || failure.Status != 429 || failure.RetryAfter != fixture.hint {
			t.Fatal("API retry metadata or classification changed", fixture.header, err)
		}
		if !errors.Is(err, sdkerrors.ErrRateLimited) || !errors.As(err, &limited) || limited.RetryAfter != fixture.wait {
			t.Errorf("quota delay for %q should be %s", fixture.header, fixture.wait)
		}
	}
}

// TestAPIQuotaRetryDate 在支持的时长范围内读取一个 HTTP 重试日期
func TestAPIQuotaRetryDate(t *testing.T) {
	deadline := time.Now().Add(90 * time.Second).UTC().Truncate(time.Second)
	response := &http.Response{Header: http.Header{"Retry-After": []string{deadline.Format(http.TimeFormat)}}}
	before := time.Now()
	delay := responseRetryAfter(response)

	if delay < time.Until(deadline) || delay > deadline.Sub(before) {
		t.Fatal("HTTP retry date lost its remaining duration", delay)
	}

	const historical = "Monday, 02-Jan-06 15:04:05 GMT"
	for _, years := range []int{-45, 45} {
		response.Header.Set("Retry-After", before.UTC().AddDate(years, 0, 0).Format(historical))
		want := time.Duration(0)
		if years > 0 {
			want = 24 * time.Hour
		}
		if responseRetryAfter(response) != want {
			t.Fatal("two-digit HTTP date selected the wrong century")
		}
	}
}
