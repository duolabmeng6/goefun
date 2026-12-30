package queue_test

import (
	"container/list"
	"math/rand"
	"reflect"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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

// Test双端队列跨块 对照双端链表，验证积压、排空、两端交错和重新打开后的内容。
func Test双端队列跨块(t *testing.T) {
	var q queue.E存取队列
	var ref list.List
	rng := rand.New(rand.NewSource(72411))
	for step := range 95000 {
		n := ref.Len()
		if n == 0 || step < 40000 && step%6 != 0 || step >= 80000 && rng.Intn(2) == 0 {
			var item any = step
			if step%17 == 0 {
				item = nil
			}
			if step%29 == 0 {
				item = []byte{byte(step)}
			}
			if rng.Intn(2) == 0 {
				q.E压入顶部(item)
				ref.PushFront(item)
			} else {
				q.E压入队列(item)
				ref.PushBack(item)
			}
		} else {
			var got, want any
			if rng.Intn(2) == 0 {
				got = q.E弹出队列()
				want = ref.Remove(ref.Front())
			} else {
				got = q.E弹出尾部()
				want = ref.Remove(ref.Back())
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("第 %d 步得到 %v，期望 %v", step, got, want)
			}
		}
		if q.E取数量() != int64(ref.Len()) {
			t.Fatalf("第 %d 步数量不符", step)
		}
	}
	q.E初始化()
	q.E压入顶部(386)
	testcheck.Requiref(t, q.E弹出尾部() == 386 && q.E取数量() == 0, "重新打开后的内容有误")
}

// Test多队列交错 在多个队列上同时积压任务，验证释放和复用不会导致重复、丢失或串单。
func Test多队列交错(t *testing.T) {
	var all sync.WaitGroup
	for id := range 8 {
		all.Go(func() {
			q := queue.New存取队列()
			defer q.E清空()
			for round := range 100 {
				const n = 257
				for k := range n {
					q.E压入队列([3]int{id, round, k})
				}
				if round%2 == 1 {
					q.E初始化()
					continue
				}
				for k := range n {
					if got := q.E弹出队列(); got != [3]int{id, round, k} {
						t.Errorf("队列 %d 第 %d 轮 %d 得到 %v", id, round, k, got)
						return
					}
				}
			}
		})
	}
	all.Wait()
}
