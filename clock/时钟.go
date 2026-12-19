package clock

import (
	"math"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/cable"
)

// E时钟 用于创建周期任务和单次回调。零值可用。
type E时钟 struct{}

// New时钟 创建时钟对象。需要调用定时方法后才会安排回调。
func New时钟() *E时钟 {
	return &E时钟{}
}

// E创建 按指定的毫秒周期串行调用 fn，规则同 [E时钟_创建]。
func (*E时钟) E创建(fn func() bool, 时钟周期 int64) {
	E时钟_创建(fn, 时钟周期)
}

// E创建执行一次 等待指定毫秒数后在独立协程调用一次 fn。非正延时不等待。
func (*E时钟) E创建执行一次(fn func(), 时钟周期 int64) {
	E时钟_创建执行一次(fn, 时钟周期)
}

// E时钟周期函数 返回以毫秒为间隔的节流函数，规则同 [E时钟_创建周期函数]。
func (*E时钟) E时钟周期函数(fn func(), 时钟周期 int64) func() {
	return E时钟_创建周期函数(fn, 时钟周期)
}

// E时钟_创建 按毫秒周期串行调用 fn，首次调用需等一个周期。
// 回调较慢时会跳过部分周期。周期非正时不启动任务，fn 返回 false 后停止。
func E时钟_创建(fn func() bool, 时钟周期 int64) {
	cable.SetInterval(fn, 毫秒间隔(时钟周期))
}

// E时钟_创建执行一次 经过指定毫秒数后在独立协程执行一次回调。非正延时不等待。
func E时钟_创建执行一次(fn func(), 时钟周期 int64) {
	cable.SetTimeout(fn, 毫秒间隔(时钟周期))
}

// E时钟_创建周期函数 返回节流函数，间隔以毫秒计。首次调用同步执行。
// 间隔内再次调用会安排一次延后执行，后续调用可以取消尚未开始的回调。
// 请勿在回调中再次调用返回的函数。
func E时钟_创建周期函数(fn func(), 时钟周期 int64) func() {
	return cable.Throttle(fn, 毫秒间隔(时钟周期), cable.ThrottleOptions{})
}

// 毫秒间隔 将非正间隔归零，超出 time.Duration 范围时取最大值。
func 毫秒间隔(ms int64) time.Duration {
	if ms <= 0 {
		return 0
	}
	if ms > math.MaxInt64/int64(time.Millisecond) {
		return math.MaxInt64
	}
	return time.Duration(ms) * time.Millisecond
}
