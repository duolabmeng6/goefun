package ecore

import (
	"testing"
	"time"
)

// TestNew时钟 验证单次回调、周期回调和节流函数在超时前完成。
func TestNew时钟(t *testing.T) {
	clock := New时钟()
	once, interval, throttled := make(chan struct{}), make(chan struct{}), make(chan struct{})
	clock.E创建执行一次(func() { close(once) }, 1)
	clock.E创建(func() bool { close(interval); return false }, 1)
	run := clock.E时钟周期函数(func() { close(throttled) }, 100)
	run()
	for name, done := range map[string]chan struct{}{"单次": once, "周期": interval, "节流": throttled} {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("%s回调超时", name)
		}
	}
}
