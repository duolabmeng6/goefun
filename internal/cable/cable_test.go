// * cable <https://github.com/jahnestacado/cable>
// * Copyright (c) 2018 Ioannis Tzanellis
// * Licensed under the MIT License (MIT).

package cable_test

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/cable"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 首次调用时立即执行回调。
func ExampleThrottle() {
	n := 0
	run := cable.Throttle(func() { n++ }, time.Second, cable.ThrottleOptions{})
	run()
	fmt.Println(n)
	// Output:
	// 1
}

// 停止输入后才提交搜索。
func ExampleDebounce() {
	done := make(chan string, 1)
	run := cable.Debounce(func() { done <- "已提交" }, time.Millisecond, cable.DebounceOptions{})
	run()
	select {
	case v := <-done:
		fmt.Println(v)
	case <-time.After(3 * time.Second):
		panic("等待超时")
	}
	// Output:
	// 已提交
}

// 延迟执行一次任务。
func ExampleSetTimeout() {
	done := make(chan string, 1)
	cancel := cable.SetTimeout(func() { done <- "完成" }, time.Millisecond)
	defer cancel()
	select {
	case v := <-done:
		fmt.Println(v)
	case <-time.After(3 * time.Second):
		panic("等待超时")
	}
	// Output:
	// 完成
}

// 让回调执行两次后自行停止。
func ExampleSetInterval() {
	done := make(chan int, 1)
	n := 0
	cancel := cable.SetInterval(func() bool {
		n++
		if n < 2 {
			return true
		}
		done <- n
		return false
	}, time.Millisecond)
	defer cancel()
	select {
	case v := <-done:
		fmt.Println(v)
	case <-time.After(3 * time.Second):
		panic("等待超时")
	}
	// Output:
	// 2
}

// TestThrottle 核对普通首调及 Immediate 开关的实际调用次数。
func TestThrottle(t *testing.T) {
	for _, immediate := range []bool{false, true} {
		n := 0
		run := cable.Throttle(func() { n++ }, time.Second, cable.ThrottleOptions{Immediate: immediate})
		run()
		want := 1
		if immediate {
			want++
		}
		if n != want {
			t.Errorf("Immediate=%v 时调用 %d 次，期望 %d", immediate, n, want)
		}
	}
}

// TestDebounce 核对连续触发后回调执行，以及首次立即调用的行为。
func TestDebounce(t *testing.T) {
	done := make(chan int, 4)
	var count atomic.Int32
	run := cable.Debounce(func() { done <- int(count.Add(1)) }, 10*time.Millisecond, cable.DebounceOptions{Immediate: true})
	run()
	if got := <-done; got != 1 {
		t.Fatalf("首次回调序号 %d", got)
	}
	run()
	select {
	case got := <-done:
		testcheck.Requiref(t, got == 2, "延后回调序号 %d", got)
	case <-time.After(3 * time.Second):
		t.Fatal("延后回调超时")
	}
}

// TestSetTimeout 检查回调不会提前触发，取消另一项延时任务。
func TestSetTimeout(t *testing.T) {
	start := time.Now()
	done := make(chan time.Duration, 1)
	cancel := cable.SetTimeout(func() { done <- time.Since(start) }, time.Millisecond)
	defer cancel()
	select {
	case d := <-done:
		testcheck.Requiref(t, d >= time.Millisecond, "回调过早 %v", d)
	case <-time.After(3 * time.Second):
		t.Fatal("延时回调超时")
	}
	stop := cable.SetTimeout(func() { done <- 0 }, 20*time.Millisecond)
	stop()
	select {
	case <-done:
		t.Fatal("取消后仍触发回调")
	case <-time.After(40 * time.Millisecond):
	}
}

// TestSetInterval 验证继续执行和主动停止两条路径。
func TestSetInterval(t *testing.T) {
	var n atomic.Int32
	done := make(chan int32, 1)
	cancel := cable.SetInterval(func() bool {
		count := n.Add(1)
		if count < 3 {
			return true
		}
		done <- count
		return false
	}, time.Millisecond)
	defer cancel()
	select {
	case got := <-done:
		testcheck.Requiref(t, got == 3, "回调次数 %d", got)
	case <-time.After(3 * time.Second):
		t.Fatal("周期回调超时")
	}
	cancel()
	testcheck.Requiref(t, n.Load() == 3, "停止后仍触发回调")
}

// TestCancelReleasesGoroutines 检查取消长定时任务和传入非正周期时不会积累等待中的协程。
func TestCancelReleasesGoroutines(t *testing.T) {
	var calls atomic.Int32
	once := func() { calls.Add(1) }
	tick := func() bool { once(); return false }
	for _, tt := range []struct {
		name  string
		start func() func()
	}{
		{"延时", func() func() { return cable.SetTimeout(once, time.Hour) }},
		{"周期", func() func() { return cable.SetInterval(tick, time.Hour) }},
		{"零周期", func() func() { return cable.SetInterval(tick, 0) }},
		{"负周期", func() func() { return cable.SetInterval(tick, -time.Second) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := runtime.NumGoroutine()
			for i := 0; i < 64; i++ {
				cancel := tt.start()
				cancel()
				cancel()
			}
			deadline := time.Now().Add(time.Second)
			for runtime.NumGoroutine() > before+4 {
				if time.Now().After(deadline) {
					t.Fatalf("取消后协程数从 %d 增至 %d", before, runtime.NumGoroutine())
				}
				runtime.Gosched()
			}
			if n := calls.Load(); n != 0 {
				t.Fatalf("意外执行了 %d 次回调", n)
			}
		})
	}
}

// TestCancelWaitsForCallback 验证并发取消均会等到已开始的回调结束。
func TestCancelWaitsForCallback(t *testing.T) {
	for _, tt := range []struct {
		name  string
		start func(func()) func()
	}{
		{"延时", func(f func()) func() { return cable.SetTimeout(f, 0) }},
		{"周期", func(f func()) func() {
			return cable.SetInterval(func() bool { f(); return false }, time.Millisecond)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entered := make(chan struct{})
			release := make(chan struct{})
			cancel := tt.start(func() {
				close(entered)
				<-release
			})
			select {
			case <-entered:
			case <-time.After(3 * time.Second):
				close(release)
				t.Fatal("回调未启动")
			}

			stopping := make(chan struct{}, 2)
			stopped := make(chan struct{}, 2)
			for i := 0; i < 2; i++ {
				go func() {
					stopping <- struct{}{}
					cancel()
					stopped <- struct{}{}
				}()
			}
			<-stopping
			<-stopping
			select {
			case <-stopped:
				close(release)
				t.Fatal("回调还在运行，取消已返回")
			case <-time.After(10 * time.Millisecond):
				close(release)
			}
			for i := 0; i < 2; i++ {
				select {
				case <-stopped:
				case <-time.After(3 * time.Second):
					t.Fatal("回调结束后取消仍未返回")
				}
			}
		})
	}
}
