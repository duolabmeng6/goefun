//go:build go1.25

package clock_test

import (
	"math"
	"os"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/duolabmeng6/goefun/v3/clock"
)

// Test时钟间隔属性 用虚拟时钟核对两种公开入口，非正周期不启动，超大正延时不会立即执行。
func Test时钟间隔属性(t *testing.T) {
	t.Setenv("GODEBUG", os.Getenv("GODEBUG")+",asynctimerchan=0")
	synctest.Test(t, func(t *testing.T) {
		obj := clock.New时钟()
		var periodic, delayed atomic.Int32
		for _, ms := range []int64{math.MinInt64 + 1, -1, 0, math.MaxInt64} {
			cb := func() bool { periodic.Add(1); return false }
			if ms <= 0 {
				clock.E时钟_创建(cb, ms)
				obj.E创建(cb, ms)
			}
			clock.E时钟_创建执行一次(func() { delayed.Add(1) }, ms)
			obj.E创建执行一次(func() { delayed.Add(1) }, ms)
		}
		time.Sleep(10 * time.Millisecond)
		synctest.Wait()
		if periodic.Load() != 0 || delayed.Load() != 6 {
			t.Fatalf("周期回调 %d 次，单次回调 %d 次", periodic.Load(), delayed.Load())
		}
	})
}

// Test时钟节流属性 验证首次同步执行、连续触发合并及延后执行时间。
func Test时钟节流属性(t *testing.T) {
	t.Setenv("GODEBUG", os.Getenv("GODEBUG")+",asynctimerchan=0")
	for _, makeRun := range []func(func(), int64) func(){clock.E时钟_创建周期函数, clock.New时钟().E时钟周期函数} {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			var times []int64
			run := makeRun(func() { times = append(times, time.Since(start).Milliseconds()) }, 10)
			run()
			if !slices.Equal(times, []int64{0}) {
				t.Fatalf("首次未立即执行 %v", times)
			}
			for _, ms := range []int64{1, 5, 9, 20, 21} {
				time.Sleep(time.Duration(ms)*time.Millisecond - time.Since(start))
				synctest.Wait()
				run()
			}
			time.Sleep(20 * time.Millisecond)
			synctest.Wait()
			if want := []int64{0, 19, 20, 31}; !slices.Equal(times, want) {
				t.Fatalf("实际 %v，期望 %v", times, want)
			}
		})
	}
}
