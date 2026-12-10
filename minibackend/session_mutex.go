package minibackend

import "context"

// sessionMutex 串行处理对同一业务会话的访问
type sessionMutex chan struct{}

// lock 获取会话
func (m sessionMutex) lock() { m <- struct{}{} }

// unlock 释放会话
func (m sessionMutex) unlock() { <-m }

// tryLock 无需等待即可获取一个空闲会话
func (m sessionMutex) tryLock() bool {
	select {
	case m <- struct{}{}:
		return true
	default:
		return false
	}
}

// acquire 等待会话直到上下文失效
func (m sessionMutex) acquire(ctx context.Context) bool {
	select {
	case m <- struct{}{}:
		if ctx.Err() == nil {
			return true
		}
		m.unlock()

	// 调用方取消等待时返回上下文错误
	case <-ctx.Done():
	}
	return false
}
