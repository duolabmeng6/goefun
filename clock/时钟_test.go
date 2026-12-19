package clock

import (
	"math"
	"math/big"
	"math/rand"
	"sync/atomic"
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

// Test时钟节流进度 在延后回调到期前后连续触发，观察串行调用能否全部返回。
func Test时钟节流进度(t *testing.T) {
	var n atomic.Int32
	run := E时钟_创建周期函数(func() { n.Add(1) }, 1)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 50000; i++ {
			run()
			if i%100 == 0 {
				time.Sleep(time.Millisecond)
			}
		}
		close(done)
	}()
	select {
	case <-done:
		if got := n.Load(); got < 1 || got > 50000 {
			t.Fatalf("调用五万次后执行了 %d 次回调", got)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("节流调用未能返回")
	}
}

// Test毫秒间隔属性 对照任意精度乘法，验证从毫秒到纳秒在边界两侧都不回绕。
func Test毫秒间隔属性(t *testing.T) {
	const max = math.MaxInt64 / int64(time.Millisecond)
	values := []int64{math.MinInt64, math.MinInt64 + 1, -max, -1, 0, 1, max - 1, max, max + 1, math.MaxInt64}
	rng := rand.New(rand.NewSource(366))
	for i := 0; i < 1000; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	for _, ms := range values {
		want := new(big.Int).Mul(big.NewInt(ms), big.NewInt(1000000))
		if want.Sign() < 0 {
			want.SetInt64(0)
		}
		if !want.IsInt64() {
			want.SetInt64(math.MaxInt64)
		}
		if got := 毫秒间隔(ms); int64(got) != want.Int64() {
			t.Fatalf("%d 毫秒得到 %d 纳秒，期望 %s", ms, got, want)
		}
	}
}
