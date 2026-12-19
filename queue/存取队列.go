package queue

import (
	"container/list"
	"sync"
)

// E存取队列 是可并发使用的无界双端队列。零值为空队列，使用后不能复制。
// 需要停止等待读取时调用 [E存取队列.E清空]，用 [E存取队列.E初始化] 重新打开。
type E存取队列 struct {
	mu     sync.Mutex
	items  list.List
	ready  *sync.Cond
	closed bool
}

// New存取队列 创建一个空队列，默认从队尾加入、从队首取出。
func New存取队列() *E存取队列 {
	return new(E存取队列)
}

// E初始化 丢弃已有元素并打开空队列。旧队列中仍在等待的读取返回 nil。
func (q *E存取队列) E初始化() { q.reset(false) }

// E清空 丢弃所有元素，唤醒等待者并关闭队列。重复调用有效，关闭后的写入被忽略。
func (q *E存取队列) E清空() { q.reset(true) }

// reset 替换等待条件，使重新打开前已经阻塞的读取不会消费新任务。
func (q *E存取队列) reset(closed bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items.Init()
	q.closed = closed
	if q.ready != nil {
		q.ready.Broadcast()
		q.ready = nil
	}
}

// E取数量 返回调用时队列内的元素个数，其他协程可在返回后继续增减元素。
func (q *E存取队列) E取数量() int64 {
	q.mu.Lock()
	defer q.mu.Unlock()
	return int64(q.items.Len())
}

// E压入队列 把值加入队尾。关闭后的写入被忽略。
func (q *E存取队列) E压入队列(v any) { q.push(v, false) }

// E压入顶部 把值加入队首，使下一次 [E存取队列.E弹出队列] 优先读到它。
func (q *E存取队列) E压入顶部(v any) { q.push(v, true) }

// push 在同一把锁下写入队首或队尾，并通知一名等待者。
func (q *E存取队列) push(v any, front bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	if front {
		q.items.PushFront(v)
	} else {
		q.items.PushBack(v)
	}
	if q.ready != nil {
		q.ready.Signal()
	}
}

// E弹出队列 从队首取出一项。空队列会等待，关闭时返回 nil。
func (q *E存取队列) E弹出队列() any { return q.pop(false) }

// E弹出尾部 从队尾取出一项。空队列会等待，关闭时返回 nil。
func (q *E存取队列) E弹出尾部() any { return q.pop(true) }

// pop 等待可读取的元素，只从本次调用对应的队列取值。
func (q *E存取队列) pop(back bool) any {
	q.mu.Lock()
	defer q.mu.Unlock()
	for !q.closed && q.items.Len() == 0 {
		if q.ready == nil {
			q.ready = sync.NewCond(&q.mu)
		}
		ready := q.ready
		ready.Wait()
		if ready != q.ready {
			return nil
		}
	}
	if q.closed {
		return nil
	}
	if back {
		return q.items.Remove(q.items.Back())
	}
	return q.items.Remove(q.items.Front())
}
