package etool

import (
	"github.com/duolabmeng6/goefun/v2/ecore"
	"github.com/gogf/gf/v2/container/gqueue"
)

// E存取队列 包装先进先出的队列。使用前先通过 [New存取队列] 或 [E存取队列.E初始化] 创建内部队列。
type E存取队列 struct {
	queue *gqueue.Queue
}

// New存取队列 创建一个先进先出的内存队列。使用完毕后调用 [E存取队列.E清空] 关闭队列。
func New存取队列() *E存取队列 {
	this := new(E存取队列)
	this.E初始化()
	return this
}

// E初始化 创建新的底层队列。对旧队列应先停止生产和消费，再调用 [E存取队列.E清空]。
func (this *E存取队列) E初始化() {
	this.queue = gqueue.New()
}

// E清空 关闭底层队列并通知等待中的消费者。关闭后不要继续写入，需要复用时先重新初始化。
func (this *E存取队列) E清空() {
	this.queue.Close()
}

// E取数量 返回底层队列当前报告的待取数量。异步转移元素时数量可能变化，不宜据此判断下一次读取是否阻塞。
func (this *E存取队列) E取数量() int64 {
	return ecore.E到整数(this.queue.Len())
}

// E压入队列 把值加入队尾。应在队列关闭前完成写入。
func (this *E存取队列) E压入队列(v interface{}) {
	this.queue.Push(v)
}

// E压入顶部 将值加入队尾，当前实现和 [E存取队列.E压入队列] 一样采用先进先出顺序。
func (this *E存取队列) E压入顶部(v interface{}) {
	this.queue.Push(v)
}

// E弹出队列 取出最先加入的元素。空队列会等待，关闭且没有剩余元素时返回 nil。
func (this *E存取队列) E弹出队列() interface{} {
	return this.queue.Pop()
}

// E弹出尾部 取出最先加入的元素，与 [E存取队列.E弹出队列] 使用同一个阻塞读取操作。
func (this *E存取队列) E弹出尾部() interface{} {
	return this.queue.Pop()
}
