package ecore

import (
	"fmt"
	"time"
)

// E时间统计类 用于统计代码执行时间的类
type E时间统计类 struct {
	t time.Time
}

// New时间统计类 创建计时器，并立即以当前时刻为起点开始计时。
func New时间统计类() *E时间统计类 {
	t := new(E时间统计类)
	t.E开始()
	return t
}

// E开始 重置计时起点，之前的耗时不再计入。
func (this *E时间统计类) E开始() {
	this.t = time.Now()
}

// E取毫秒 返回从最近一次开始计时到现在经过的整毫秒数，以十进制文本表示。
func (this *E时间统计类) E取毫秒() string {
	return fmt.Sprintf("%d", time.Since(this.t).Milliseconds())
}

// E取秒 以秒为单位返回耗时文本，按整毫秒计算并保留三位小数。
func (this *E时间统计类) E取秒() string {
	return fmt.Sprintf("%.3f", float64(time.Since(this.t).Milliseconds())/float64(1000))
}
