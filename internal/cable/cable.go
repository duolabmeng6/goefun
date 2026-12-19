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
	var calls sync.Mutex
	var last time.Time
	var cancel func()

	return func() {
		calls.Lock()
		defer calls.Unlock()

		if options.Immediate {
			f()
			options.Immediate = false
		}
		now := time.Now()
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if last.IsZero() || now.Sub(last) > interval {
			last = now
			f()
			return
		}
		cancel = SetTimeout(func() {
			last = now
			f()
		}, interval)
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

// SetTimeout 等待 interval 后在独立协程执行一次 f，返回取消函数。非正延时不等待。
//
// 取消会阻止尚未开始的回调，或等待已开始的回调结束。可以重复取消，不能在回调内部取消自身。
func SetTimeout(f func(), interval time.Duration) func() {
	var once sync.Once
	timer := time.AfterFunc(interval, func() { once.Do(f) })
	return func() {
		once.Do(func() { timer.Stop() })
	}
}

// SetInterval 按 interval 周期调用 f，直到 f 返回 false 或外部调用取消函数。
//
// 非正周期不启动任务。首次执行需等待一个周期，回调串行运行，耗时较长时可能跳过部分周期。
// 可以重复取消，取消会等待正在执行的回调结束，不能在回调内部取消自身。
func SetInterval(f func() bool, interval time.Duration) func() {
	if interval <= 0 {
		return func() {}
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
			select {
			case <-stop:
				return
			default:
			}
			if !f() {
				return
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() { close(stop) })
		<-done
	}
}
