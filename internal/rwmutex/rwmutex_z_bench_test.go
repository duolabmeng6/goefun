// Copyright 2018 gf Author(https://github.com/gogf/gf/v2/). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf/v2/.

package rwmutex_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v3/internal/rwmutex"
)

var (
	safeLock   = rwmutex.New(true)
	unsafeLock = rwmutex.New(false)
)

// Benchmark_Safe_LockUnlock 测量启用锁时的写锁开销。
func Benchmark_Safe_LockUnlock(b *testing.B) {
	for i := 0; i < b.N; i++ {
		safeLock.Lock()
		safeLock.Unlock()
	}
}

// Benchmark_Safe_RLockRUnlock 测量启用锁时的读锁开销。
func Benchmark_Safe_RLockRUnlock(b *testing.B) {
	for i := 0; i < b.N; i++ {
		safeLock.RLock()
		safeLock.RUnlock()
	}
}

// Benchmark_UnSafe_LockUnlock 测量关闭锁后的写锁调用开销。
func Benchmark_UnSafe_LockUnlock(b *testing.B) {
	for i := 0; i < b.N; i++ {
		unsafeLock.Lock()
		unsafeLock.Unlock()
	}
}

// Benchmark_UnSafe_RLockRUnlock 测量关闭锁后的读锁调用开销。
func Benchmark_UnSafe_RLockRUnlock(b *testing.B) {
	for i := 0; i < b.N; i++ {
		unsafeLock.RLock()
		unsafeLock.RUnlock()
	}
}
