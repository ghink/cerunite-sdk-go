package coalesce

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// abandonedCaller 为断言保留调用者的上下文信息
func abandonedCaller(err error) error { return err }

// waitingCaller 当调用者加入飞行加载并可以观察到取消时，会进行报告
type waitingCaller struct {
	context.Context
	joined func()
}

// Done 表示进入等待状态并保留调用者的取消通道
func (caller waitingCaller) Done() <-chan struct{} {
	caller.joined()
	return caller.Context.Done()
}

// awaitResult 限制调用者加入或返回的等待时间
func awaitResult[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case result := <-channel:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for a caller")
		var zero T
		return zero
	}
}

// TestGroupSharesOneLoad 验证放弃第一个调用者不会影响所有后续调用者的结果
func TestGroupSharesOneLoad(t *testing.T) {
	var group Group[string]
	var loads atomic.Int32
	release := make(chan struct{})
	finish := sync.OnceFunc(func() { close(release) })
	defer finish()
	load := func(ctx context.Context) (string, error) {
		loads.Add(1)
		<-release
		return "loaded", ctx.Err()
	}

	// 在取消启动器之前，请确保每个调用者都连接到了相同的负载上
	type outcome struct {
		value string
		err   error
	}
	joined := make(chan struct{}, 1)
	call := func(ctx context.Context, results chan<- outcome) {
		caller := waitingCaller{ctx, sync.OnceFunc(func() { joined <- struct{}{} })}
		value, err := group.Do(caller, load, abandonedCaller)
		results <- outcome{value, err}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	abandoned := make(chan outcome, 1)
	go call(ctx, abandoned)
	awaitResult(t, joined)

	const remaining = 19
	patient := make(chan outcome, remaining)
	for range remaining {
		go call(context.Background(), patient)
	}
	for range remaining {
		awaitResult(t, joined)
	}

	cancel()
	if result := awaitResult(t, abandoned); !errors.Is(result.err, context.Canceled) {
		t.Fatal("abandoned caller lost its context failure", result.err)
	}
	finish()
	for range remaining {
		if result := awaitResult(t, patient); result.err != nil || result.value != "loaded" {
			t.Fatal("caller lost the shared outcome", result.value, result.err)
		}
	}
	if loads.Load() != 1 {
		t.Fatal("concurrent callers started multiple loads", loads.Load())
	}
}

// TestGroupStartsAFreshLoadAfterCompletion 验证结果在加载之间不会被保留
func TestGroupStartsAFreshLoadAfterCompletion(t *testing.T) {
	var group Group[int]
	var loads atomic.Int32
	// 对每次连续调用进行计数
	load := func(context.Context) (int, error) { return int(loads.Add(1)), nil }

	for want := 1; want <= 3; want++ {
		value, err := group.Do(context.Background(), load, abandonedCaller)
		if err != nil || value != want {
			t.Fatal("completed load was reused", value, err)
		}
	}
}
