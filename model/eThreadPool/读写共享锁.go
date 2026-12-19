package eThreadPool

import "sync"

// E读写共享锁 封装标准库读写锁，零值可直接使用。
type E读写共享锁 struct {
	lock sync.RWMutex
}

// New读写共享锁 创建一个未加锁的读写锁。使用后不要复制锁。
func New读写共享锁() *E读写共享锁 {
	return &E读写共享锁{}
}

// E开始读 获取共享读锁。写锁被占用或有写入者等待时可能阻塞，结束时调用 [E读写共享锁.E结束读]。
func (this *E读写共享锁) E开始读() {
	this.lock.RLock()
}

// E结束读 释放一次读锁。调用前必须已获取读锁。
func (this *E读写共享锁) E结束读() {
	this.lock.RUnlock()
}

// E开始写 获取独占写锁。持有读锁时不可直接升级，完成写入后调用 [E读写共享锁.E结束写]。
func (this *E读写共享锁) E开始写() {
	this.lock.Lock()
}

// E结束写 释放已持有的写锁，使等待中的读写操作可以继续。
func (this *E读写共享锁) E结束写() {
	this.lock.Unlock()
}
