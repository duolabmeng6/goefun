package workerpool

import (
	"github.com/duolabmeng6/goefun/v3/internal/sizedwaitgroup"
)

// E线程池 通过任务登记和完成配对限制并发量。使用前请调用 [New线程池] 或 [E线程池.E初始化]。
type E线程池 struct {
	swg sizedwaitgroup.SizedWaitGroup
}

// New线程池 创建限制同时在途任务数的计数器。非正上限表示使用内部最大值。
//
// 调用者自行启动协程。每个任务开始前登记一次，结束时调用 [E线程池.E完成]。
func New线程池(最大任务数量 int) *E线程池 {
	this := new(E线程池)
	this.E初始化(最大任务数量)
	return this
}

// E初始化 按指定的任务上限重新初始化计数器。必须在没有活动任务或等待者时调用。
func (this *E线程池) E初始化(最大任务数量 int) {
	this.swg = sizedwaitgroup.New(最大任务数量)
}

// E加入任务 登记一个任务并占用名额。达到并发上限时会阻塞，应在启动任务协程前调用。
func (this *E线程池) E加入任务() {
	this.swg.Add()
}

// E等待任务完成 等待所有已登记的任务调用 [E线程池.E完成]。首批任务应先登记再等待。
func (this *E线程池) E等待任务完成() {
	this.swg.Wait()
}

// E完成 释放一个任务名额并减少等待计数。每次成功登记应且仅应调用一次，多余的调用可能阻塞。
func (this *E线程池) E完成() {
	this.swg.Done()
}
