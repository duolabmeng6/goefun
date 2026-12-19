package clock

import (
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/cable"
)

// E时钟 时钟类，用于创建定时任务和延时执行
type E时钟 struct {
}

// New时钟 创建时钟对象。需要调用定时方法后才会安排回调。
func New时钟() *E时钟 {
	this := new(E时钟)
	return this
}

// E创建 每隔指定的正毫秒数调用一次 fn。回调返回 false 后停止，首次调用发生在第一个周期结束时。
func (this *E时钟) E创建(fn func() bool, 时钟周期 int64) {
	cable.SetInterval(fn, time.Duration(时钟周期)*time.Millisecond)
}

// E创建执行一次 等待指定毫秒数后在独立协程调用一次 fn。非正延时不等待。
func (this *E时钟) E创建执行一次(fn func(), 时钟周期 int64) {
	cable.SetTimeout(fn, time.Duration(时钟周期)*time.Millisecond)
}

// E时钟周期函数 返回限制调用频率的函数，间隔单位为毫秒。
//
// 首次调用直接执行，间隔内的重复调用会重新安排一次延后执行。创建时不会自动启动定时任务。
func (this *E时钟) E时钟周期函数(fn func(), 时钟周期 int64) func() {
	return cable.Throttle(fn, time.Duration(时钟周期)*time.Millisecond, cable.ThrottleOptions{})
}

// E时钟_创建 按指定的正毫秒数间隔执行回调，回调返回 false 后停止。
func E时钟_创建(fn func() bool, 时钟周期 int64) {
	cable.SetInterval(fn, time.Duration(时钟周期)*time.Millisecond)
}

// E时钟_创建执行一次 经过指定毫秒数后在独立协程执行一次回调。
func E时钟_创建执行一次(fn func(), 时钟周期 int64) {
	cable.SetTimeout(fn, time.Duration(时钟周期)*time.Millisecond)
}

// E时钟_创建周期函数 返回节流函数，间隔以毫秒计。首次调用立即执行，间隔内的重复调用会合并为一次延后执行。
func E时钟_创建周期函数(fn func(), 时钟周期 int64) func() {
	return cable.Throttle(fn, time.Duration(时钟周期)*time.Millisecond, cable.ThrottleOptions{})
}
