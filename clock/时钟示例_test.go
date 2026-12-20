package clock_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/clock"
)

// 创建一个时钟对象，用它安排单次回调。
func ExampleNew时钟() {
	时钟 := clock.New时钟()
	完成 := make(chan struct{})
	时钟.E创建执行一次(func() { close(完成) }, 1)
	select {
	case <-完成:
		fmt.Println("已执行")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 已执行
}

// 在首次周期回调中返回 false 停止。
func ExampleE时钟_E创建() {
	done := make(chan struct{})
	clock.New时钟().E创建(func() bool { close(done); return false }, 1)
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// 等到延迟回调完成。
func ExampleE时钟_E创建执行一次() {
	done := make(chan struct{})
	clock.New时钟().E创建执行一次(func() { close(done) }, 1)
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// 调用节流函数，首次立即执行。
func ExampleE时钟_E时钟周期函数() {
	done := make(chan struct{})
	run := clock.New时钟().E时钟周期函数(func() { close(done) }, 100)
	run()
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// 在首次周期回调中返回 false 停止。
func ExampleE时钟_创建() {
	done := make(chan struct{})
	clock.E时钟_创建(func() bool { close(done); return false }, 1)
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// 等到延迟回调完成。
func ExampleE时钟_创建执行一次() {
	done := make(chan struct{})
	clock.E时钟_创建执行一次(func() { close(done) }, 1)
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// 调用节流函数，首次立即执行。
func ExampleE时钟_创建周期函数() {
	done := make(chan struct{})
	run := clock.E时钟_创建周期函数(func() { close(done) }, 100)
	run()
	select {
	case <-done:
		fmt.Println("完成")
	case <-time.After(3 * time.Second):
		panic("回调超时")
	}
	// Output:
	// 完成
}

// E时钟 以共同前缀组织包级定时命令，供测试逐项验证。
var E时钟 = struct {
	*clock.E时钟
	创建     func(func() bool, int64)
	创建执行一次 func(func(), int64)
	创建周期函数 func(func(), int64) func()
}{clock.New时钟(), clock.E时钟_创建, clock.E时钟_创建执行一次, clock.E时钟_创建周期函数}

// TestE时钟_创建 检查回调在限定时间内执行。
func TestE时钟_创建(t *testing.T) {
	done := make(chan struct{})
	E时钟.创建(func() bool { close(done); return false }, 1)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("回调超时")
	}
}

// TestE时钟_创建执行一次 检查回调在限定时间内执行。
func TestE时钟_创建执行一次(t *testing.T) {
	done := make(chan struct{})
	E时钟.创建执行一次(func() { close(done) }, 1)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("回调超时")
	}
}

// TestE时钟_创建周期函数 检查回调在限定时间内执行。
func TestE时钟_创建周期函数(t *testing.T) {
	done := make(chan struct{})
	run := E时钟.创建周期函数(func() { close(done) }, 100)
	run()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("回调超时")
	}
}
