package queue

import "sync"

const (
	front = iota
	back

	// 在 64 位平台，一个块连同两个方向的指针共 128 字节。
	blockSize = 7
	// 短队列直接分配小块，避免为少量任务初始化共享池。
	poolThreshold = 128
)

// block 的元素从队首到队尾连续排列，只有两个端块可能没有放满。
type block struct {
	data [blockSize]any
	next [2]*block
}

// 跨队列复用前，所有元素和两端的链接都已清空。
var blocks = sync.Pool{New: func() any { return new(block) }}

// E存取队列 是可并发使用的无界双端队列。零值为空队列，使用后不能复制。
// 需要停止等待读取时调用 [E存取队列.E清空]，用 [E存取队列.E初始化] 重新打开。
type E存取队列 struct {
	mu     sync.Mutex
	ends   [2]*block
	at     [2]int // 非空时分别指向队首和队尾元素
	n      int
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
	q.ends = [2]*block{}
	q.at = [2]int{}
	q.n = 0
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
	return int64(q.n)
}

// E压入队列 把值加入队尾。关闭后的写入被忽略。
func (q *E存取队列) E压入队列(v any) { q.push(v, back) }

// E压入顶部 把值加入队首，使下一次 [E存取队列.E弹出队列] 优先读到它。
func (q *E存取队列) E压入顶部(v any) { q.push(v, front) }

// push 在同一把锁下写入队首或队尾，并通知一名等待者。
func (q *E存取队列) push(v any, side int) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	b := q.ends[side]
	// 队首向左、队尾向右。空队列从中间开始，两个方向都有余地。
	pos := q.at[side] + (2*side - 1)
	if q.n == 0 {
		if b == nil {
			b = new(block)
			q.ends = [2]*block{b, b}
		}
		pos = blockSize / 2
		q.at[1-side] = pos
	} else if uint(pos) >= blockSize {
		var next *block
		if q.n < poolThreshold {
			next = new(block)
		} else {
			next = blocks.Get().(*block)
		}
		b.next[side], next.next[1-side] = next, b
		q.ends[side], b = next, next
		pos = (1 - side) * (blockSize - 1)
	}
	q.at[side] = pos
	b.data[pos] = v
	q.n++
	if q.ready != nil {
		q.ready.Signal()
	}
	q.mu.Unlock()
}

// E弹出队列 从队首取出一项。空队列会等待，关闭时返回 nil。
func (q *E存取队列) E弹出队列() any { return q.pop(front) }

// E弹出尾部 从队尾取出一项。空队列会等待，关闭时返回 nil。
func (q *E存取队列) E弹出尾部() any { return q.pop(back) }

// pop 等待可读取的元素，只从本次调用对应的队列取值。
func (q *E存取队列) pop(side int) any {
	q.mu.Lock()
	for !q.closed && q.n == 0 {
		if q.ready == nil {
			q.ready = sync.NewCond(&q.mu)
		}
		ready := q.ready
		ready.Wait()
		if ready != q.ready {
			q.mu.Unlock()
			return nil
		}
	}
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	b, pos := q.ends[side], q.at[side]
	value := b.data[pos]
	b.data[pos] = nil
	q.n--
	// 弹出时向队列内部移动。排空时只留最后一个空块。
	pos -= 2*side - 1
	if q.n > 0 && uint(pos) >= blockSize {
		next := b.next[1-side]
		next.next[side] = nil
		q.ends[side] = next
		b.next[1-side] = nil
		if q.n >= poolThreshold {
			blocks.Put(b)
		}
		pos = side * (blockSize - 1)
	}
	q.at[side] = pos
	q.mu.Unlock()
	return value
}
