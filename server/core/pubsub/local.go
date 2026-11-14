package pubsub

import "sync"

// localEmitter 本地（进程内）后端：基于内存 registry 直接分发，无网络传输。
//
// 适用于单机部署或测试场景，事件只在当前进程内广播，不跨实例。
// Emit 同步分发到本地订阅者，因此不会发生传输层错误（恒定返回 nil）。
type localEmitter struct {
	reg *registry

	closeOnce sync.Once
	mu        sync.RWMutex
	closed    bool
}

func (l *localEmitter) On(eventType string, h Handler) func() {
	return l.reg.on(eventType, h)
}

func (l *localEmitter) Off(eventType string) {
	l.reg.off(eventType)
}

// Emit 在进程内同步分发事件，直接调用 registry.dispatch。
// 已关闭时直接返回 nil。
func (l *localEmitter) Emit(eventType string, payload []byte) error {
	l.mu.RLock()
	closed := l.closed
	l.mu.RUnlock()
	if closed {
		return nil
	}
	l.reg.dispatch(eventType, payload)
	return nil
}

func (l *localEmitter) Close() error {
	l.closeOnce.Do(func() {
		l.mu.Lock()
		l.closed = true
		l.mu.Unlock()
		l.reg.reset()
	})
	return nil
}
