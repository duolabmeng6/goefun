package queue_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/queue"
)

// 创建队列并取回首个任务。
func ExampleNew存取队列() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("任务")
	fmt.Println(q.E弹出队列())
	// Output:
	// 任务
}

// 初始化零值队列。
func ExampleE存取队列_E初始化() {
	var q queue.E存取队列
	q.E初始化()
	defer q.E清空()
	fmt.Println(q.E取数量())
	// Output:
	// 0
}

// 关闭空队列，让后续读取返回。
func ExampleE存取队列_E清空() {
	q := queue.New存取队列()
	q.E清空()
	fmt.Println(q.E弹出队列() == nil)
	// Output:
	// true
}

// 查看消费完毕后的队列长度。
func ExampleE存取队列_E取数量() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列(1)
	q.E弹出队列()
	fmt.Println(q.E取数量())
	// Output:
	// 0
}

// 按写入顺序读取两项。
func ExampleE存取队列_E压入队列() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	fmt.Println(q.E弹出队列(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// 按写入顺序读取两项。
func ExampleE存取队列_E弹出队列() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	fmt.Println(q.E弹出队列(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// 队首写入的元素会被优先取出。
func ExampleE存取队列_E压入顶部() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入顶部("乙")
	fmt.Println(q.E弹出队列(), q.E弹出队列())
	// Output:
	// 乙 甲
}

// 从队尾开始取出后写入的元素。
func ExampleE存取队列_E弹出尾部() {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	fmt.Println(q.E弹出尾部(), q.E弹出队列())
	// Output:
	// 乙 甲
}

// TestNew存取队列 核对初始长度。
func TestNew存取队列(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	if got := q.E取数量(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE存取队列_E初始化 检查关闭后重新初始化的队列。
func TestE存取队列_E初始化(t *testing.T) {
	q := queue.New存取队列()
	q.E清空()
	q.E初始化()
	defer q.E清空()
	q.E压入队列("新任务")
	if got := q.E弹出队列(); got != "新任务" {
		t.Errorf("得到 %v，期望 %v", got, "新任务")
	}
}

// TestE存取队列_E清空 验证关闭后空队列不再等待新元素。
func TestE存取队列_E清空(t *testing.T) {
	q := queue.New存取队列()
	q.E清空()
	done := make(chan any, 1)
	go func() { done <- q.E弹出队列() }()
	select {
	case v := <-done:
		if v != nil {
			t.Fatalf("关闭后得到 %v", v)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("关闭后仍阻塞")
	}
}

// TestE存取队列_E取数量 验证待取数量直接反映写入。
func TestE存取队列_E取数量(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列(1)
	q.E压入队列(2)
	if q.E取数量() != 2 {
		t.Fatalf("队列长度为 %d", q.E取数量())
	}
	if q.E弹出队列() != 1 || q.E弹出队列() != 2 {
		t.Fatal("队列顺序错误")
	}
}

// TestE存取队列_E压入队列 验证混用队列入口时的先后顺序。
func TestE存取队列_E压入队列(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	if got := q.E弹出队列(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := q.E弹出尾部(); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestE存取队列_E弹出队列 验证混用队列入口时的先后顺序。
func TestE存取队列_E弹出队列(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	if got := q.E弹出队列(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := q.E弹出尾部(); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestE存取队列_E压入顶部 验证混用队列入口时的先后顺序。
func TestE存取队列_E压入顶部(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入顶部("乙")
	if got := q.E弹出尾部(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := q.E弹出尾部(); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestE存取队列_E弹出尾部 验证混用队列入口时的先后顺序。
func TestE存取队列_E弹出尾部(t *testing.T) {
	q := queue.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入顶部("乙")
	if got := q.E弹出尾部(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := q.E弹出尾部(); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// Test双端次序 检查头部优先、尾部弹出、清空和关闭后写入。
func Test双端次序(t *testing.T) {
	var q queue.E存取队列
	q.E压入队列("甲")
	q.E压入队列("乙")
	q.E压入顶部("丙")
	if q.E弹出队列() != "丙" || q.E弹出尾部() != "乙" || q.E弹出队列() != "甲" {
		t.Fatal("双端次序有误")
	}
	q.E压入队列(1)
	q.E清空()
	q.E清空()
	q.E压入顶部(2)
	if q.E取数量() != 0 || q.E弹出尾部() != nil {
		t.Fatal("关闭后仍有元素")
	}
}

// Test并发队列 检查并发读取和写入不会漏掉元素或重复消费。
func Test并发队列(t *testing.T) {
	const count = 128
	q := queue.New存取队列()
	defer q.E清空()
	results := make(chan any, count)
	for i := 0; i < count; i++ {
		go func() { results <- q.E弹出队列() }()
	}
	for i := 0; i < count; i++ {
		go q.E压入队列(i)
	}
	seen := make(map[any]bool)
	limit := time.After(3 * time.Second)
	for len(seen) < count {
		select {
		case v := <-results:
			if v == nil || seen[v] {
				t.Fatalf("重复或为空 %v", v)
			}
			seen[v] = true
		case <-limit:
			t.Fatalf("只收到 %d 项", len(seen))
		}
	}
}
