// * cable <https://github.com/jahnestacado/cable>
// * Copyright (c) 2018 Ioannis Tzanellis
// * Licensed under the MIT License (MIT).

// Package cable 提供定时回调、防抖和节流函数。
//
// 需要等连续输入停止后再处理时可用 [Debounce]。需要限制执行频率时可用 [Throttle]。
// 一次和周期回调分别使用 [SetTimeout]、[SetInterval]，都返回取消函数。
package cable

import (
	"sync"
	"time"
)

// ThrottleOptions 控制首次调用节流函数时是否额外执行一次回调。
type ThrottleOptions struct {
	Immediate bool
}

// Throttle 返回限制调用频率的函数。默认首次调用立即执行，间隔内的重复调用会重新安排一次延后执行。
//
// 启用 Immediate 时首次调用还会额外执行一次。请串行调用返回的函数，并避免在回调中再次调用它。
func Throttle(f func(), interval time.Duration, options ThrottleOptions) func() {
	var last time.Time
	noop := func() {}
	var access sync.Mutex
	cancel := noop

	immediateDone := false
	handleImmediate := func() {
		if options.Immediate && !immediateDone {
			f()
			immediateDone = true
		}
	}

	return func() {
		handleImmediate()
		now := time.Now()
		access.Lock()
		delta := now.Sub(last)
		cancel()
		if delta > interval || last.IsZero() {
			last = now
			f()
			access.Unlock()
		} else {
			cancel = SetTimeout(func() {
				access.Lock()
				last = now
				f()
				access.Unlock()
			}, interval)
			access.Unlock()
		}
	}
}

// DebounceOptions 控制防抖函数首次调用时是否立即执行回调。
type DebounceOptions struct {
	Immediate bool
}

// Debounce 返回防抖函数。连续调用会取消前一次尚未执行的延时回调，并在最后一次调用经过 interval 后执行 f。
//
// 启用 Immediate 时，第一次调用还会立即执行 f。返回的函数需要由调用者串行使用。
func Debounce(f func(), interval time.Duration, options DebounceOptions) func() {
	handleImmediateCall := func() {
		if options.Immediate {
			f()
		}
	}
	cancel := handleImmediateCall
	return func() {
		cancel()
		cancel = SetTimeout(f, interval)
	}
}

// SetTimeout 在单独的协程中等待 interval 后执行一次 f，返回取消函数。
//
// 取消可以阻止尚未开始的回调。回调执行时持有内部锁，不能在回调自身调用取消函数。
func SetTimeout(f func(), interval time.Duration) func() {
	var isCanceled bool
	var access sync.Mutex
	go (func() {
		time.Sleep(interval)
		access.Lock()
		defer access.Unlock()
		if !isCanceled {
			f()
		}
	})()

	cancel := func() {
		access.Lock()
		isCanceled = true
		access.Unlock()
	}
	return cancel
}

// SetInterval 每经过一个正的 interval 调用 f，直到 f 返回 false 或外部调用取消函数。
//
// 首次执行需等待一个周期。回调串行运行，不能在回调内部调用取消函数。
func SetInterval(f func() bool, interval time.Duration) func() {
	var access sync.Mutex
	shouldContinue := true
	go (func() {
		for range time.Tick(interval) {
			access.Lock()
			if !shouldContinue {
				access.Unlock()
				break
			}
			shouldContinue = f()
			access.Unlock()
		}
	})()

	cancel := func() {
		access.Lock()
		shouldContinue = false
		access.Unlock()
	}

	return cancel
}
