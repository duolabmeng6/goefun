// Copyright 2018 gf Author(https://github.com/gogf/gf/v2/). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf/v2/.

package rwmutex_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/rwmutex"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 比较默认设置与显式启用的锁。
func ExampleNew() {
	fmt.Println(rwmutex.New().IsSafe(), rwmutex.New(true).IsSafe())
	// Output:
	// false true
}

// 确认锁已启用。
func ExampleRWMutex_IsSafe() {
	mu := rwmutex.New(true)
	fmt.Println(mu.IsSafe())
	// Output:
	// true
}

// 写锁保护下更新计数器。
func ExampleRWMutex_Lock() {
	mu := rwmutex.New(true)
	n := 1
	mu.Lock()
	n++
	v := n
	mu.Unlock()
	fmt.Println(v)
	// Output:
	// 2
}

// 释放写锁后使用快照。
func ExampleRWMutex_Unlock() {
	mu := rwmutex.New(true)
	n := 1
	mu.Lock()
	n++
	v := n
	mu.Unlock()
	fmt.Println(v)
	// Output:
	// 2
}

// 读锁保护下读取快照。
func ExampleRWMutex_RLock() {
	mu := rwmutex.New(true)
	n := 1
	mu.RLock()
	v := n
	mu.RUnlock()
	fmt.Println(v)
	// Output:
	// 1
}

// 释放读锁后使用快照。
func ExampleRWMutex_RUnlock() {
	mu := rwmutex.New(true)
	n := 1
	mu.RLock()
	v := n
	mu.RUnlock()
	fmt.Println(v)
	// Output:
	// 1
}

// TestNew 确认只使用第一个开关参数。
func TestNew(t *testing.T) {
	for _, tc := range []struct {
		options []bool
		want    bool
	}{{nil, false}, {[]bool{false, true}, false}, {[]bool{true, false}, true}} {
		if got := rwmutex.New(tc.options...).IsSafe(); got != tc.want {
			t.Errorf("开关 %v 得到 %v", tc.options, got)
		}
	}
}

// TestRWMutex_IsSafe 关闭时封装方法不占用底层锁。
func TestRWMutex_IsSafe(t *testing.T) {
	mu := rwmutex.New(false)
	mu.Lock()
	mu.RLock()
	testcheck.Requiref(t, !mu.IsSafe() && mu.RWMutex.TryLock(), "禁用锁时底层锁被占用")
	mu.RWMutex.Unlock()
	mu.RUnlock()
	mu.Unlock()
}

// TestRWMutex_Lock 验证持锁期间阻止其他写入。
func TestRWMutex_Lock(t *testing.T) {
	mu := rwmutex.New(true)
	mu.Lock()
	defer mu.Unlock()
	if mu.RWMutex.TryLock() {
		mu.RWMutex.Unlock()
		t.Fatal("持有锁时又取得了写锁")
	}
}

// TestRWMutex_Unlock 验证解锁后可以再次取得写锁。
func TestRWMutex_Unlock(t *testing.T) {
	mu := rwmutex.New(true)
	mu.Lock()
	mu.Unlock()
	testcheck.Requiref(t, mu.RWMutex.TryLock(), "释放后无法取得写锁")
	mu.RWMutex.Unlock()
}

// TestRWMutex_RLock 验证持锁期间阻止其他写入。
func TestRWMutex_RLock(t *testing.T) {
	mu := rwmutex.New(true)
	mu.RLock()
	defer mu.RUnlock()
	if mu.RWMutex.TryLock() {
		mu.RWMutex.Unlock()
		t.Fatal("持有锁时又取得了写锁")
	}
	testcheck.Requiref(t, mu.RWMutex.TryRLock(), "共享读锁被阻塞")
	mu.RWMutex.RUnlock()
}

// TestRWMutex_RUnlock 验证解锁后可以再次取得写锁。
func TestRWMutex_RUnlock(t *testing.T) {
	mu := rwmutex.New(true)
	mu.RLock()
	mu.RUnlock()
	testcheck.Requiref(t, mu.RWMutex.TryLock(), "释放后无法取得写锁")
	mu.RWMutex.Unlock()
}
