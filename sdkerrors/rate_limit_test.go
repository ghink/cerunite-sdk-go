package sdkerrors

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestRateLimitErrorPreservesItsCause 检查配额错误，同时支持哨兵错误和类型化检查
func TestRateLimitErrorPreservesItsCause(t *testing.T) {
	failure := RateLimited(7*time.Second, context.DeadlineExceeded)
	var typed *RateLimitError
	if !errors.Is(failure, ErrRateLimited) || !errors.Is(failure, context.DeadlineExceeded) || !errors.As(failure, &typed) || typed.RetryAfter != 7*time.Second {
		t.Fatal("quota error lost classification, delay or cause")
	}
	for _, bound := range []struct{ delay, want time.Duration }{{-1, time.Second}, {48 * time.Hour, 24 * time.Hour}} {
		if RateLimited(bound.delay, nil).RetryAfter != bound.want {
			t.Fatal("unbounded retry delay")
		}
	}
}
