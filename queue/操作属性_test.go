package queue_test

import (
	"math/rand"
	"testing"

	"github.com/duolabmeng6/goefun/v2/queue"
)

// Test双端队列状态属性 逐步比较切片模型和双端队列，覆盖清空后忽略写入和重新初始化。
func Test双端队列状态属性(t *testing.T) {
	r := rand.New(rand.NewSource(381))
	q := queue.New存取队列()
	var items []int
	closed := false
	for i := 0; i < 12000; i++ {
		switch op := r.Intn(12); op {
		case 0:
			q.E清空()
			items, closed = nil, true
		case 1:
			q.E初始化()
			items, closed = nil, false
		case 2, 3, 4:
			q.E压入顶部(i)
			if !closed {
				items = append([]int{i}, items...)
			}
		case 5, 6, 7:
			q.E压入队列(i)
			if !closed {
				items = append(items, i)
			}
		default:
			if !closed && len(items) == 0 {
				continue
			}
			var got, want any
			if op%2 == 0 {
				got = q.E弹出队列()
				if !closed {
					want, items = items[0], items[1:]
				}
			} else {
				got = q.E弹出尾部()
				if !closed {
					last := len(items) - 1
					want, items = items[last], items[:last]
				}
			}
			if got != want {
				t.Fatalf("第 %d 步得到 %v，期望 %v", i, got, want)
			}
		}
		if size := q.E取数量(); size != int64(len(items)) {
			t.Fatalf("第 %d 步长度 %d，期望 %d", i, size, len(items))
		}
	}
}
