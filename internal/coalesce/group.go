// Package coalesce 在并发调用者之间共享一个正在加载的数据
package coalesce

import (
	"context"
	"sync"
)

// call 记录一次加载的共享结果
type call[T any] struct {
	done  chan struct{}
	value T
	err   error
}

// Group 合并单个缓存资源的并发负载
type Group[T any] struct {
	mu      sync.Mutex
	current *call[T]
}

// Do 共享负载并返回结果，或者调用者可以取消操作
func (g *Group[T]) Do(ctx context.Context, load func(context.Context) (T, error), abandoned func(error) error) (T, error) {
	if err := ctx.Err(); err != nil {
		var zero T
		return zero, abandoned(err)
	}

	g.mu.Lock()
	active := g.current
	if active == nil {
		active = &call[T]{done: make(chan struct{})}
		g.current = active
		go g.run(context.WithoutCancel(ctx), active, load)
	}
	g.mu.Unlock()

	select {
	case <-active.done:
		return active.value, active.err

	// 调用方取消等待时返回上下文错误
	case <-ctx.Done():
		var zero T
		return zero, abandoned(ctx.Err())
	}
}

// run 完成一次加载，并为下一个调用者释放资源
func (g *Group[T]) run(ctx context.Context, active *call[T], load func(context.Context) (T, error)) {
	active.value, active.err = load(ctx)

	g.mu.Lock()
	g.current = nil
	g.mu.Unlock()
	close(active.done)
}
