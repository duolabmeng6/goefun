// Copyright 2018 gf Author(https://github.com/gogf/gf/v2/). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf/v2/.

// Package rwmutex 封装可选择是否启用的读写锁。
//
// [New] 不传参数时关闭加锁。需要同步并发读写时，用 New(true) 创建并共享同一把锁。
package rwmutex

import "sync"

// RWMutex 通过开关控制读写加锁。关闭时需要调用者自行保证并发安全。
type RWMutex struct {
	sync.RWMutex
	safe bool
}

// New 创建可选启用的读写锁。省略参数时关闭加锁，只有首个参数为 true 时才启用。
func New(safe ...bool) *RWMutex {
	mu := new(RWMutex)
	if len(safe) > 0 {
		mu.safe = safe[0]
	} else {
		mu.safe = false
	}
	return mu
}

// IsSafe 报告创建时是否启用了内部读写锁。
func (mu *RWMutex) IsSafe() bool {
	return mu.safe
}

// Lock 在启用锁时取得独占写锁，关闭时直接返回。
func (mu *RWMutex) Lock() {
	if mu.safe {
		mu.RWMutex.Lock()
	}
}

// Unlock 在启用锁时释放写锁，须与 [RWMutex.Lock] 配对。关闭时直接返回。
func (mu *RWMutex) Unlock() {
	if mu.safe {
		mu.RWMutex.Unlock()
	}
}

// RLock 在启用锁时取得共享读锁，关闭时直接返回。
func (mu *RWMutex) RLock() {
	if mu.safe {
		mu.RWMutex.RLock()
	}
}

// RUnlock 在启用锁时释放一次读锁，须与 [RWMutex.RLock] 配对。关闭时直接返回。
func (mu *RWMutex) RUnlock() {
	if mu.safe {
		mu.RWMutex.RUnlock()
	}
}
