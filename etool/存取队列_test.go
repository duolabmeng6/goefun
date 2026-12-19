package etool_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/etool"
)

// 创建队列并取回首个任务。
func ExampleNew存取队列() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列("任务")
	fmt.Println(q.E弹出队列())
	// Output:
	// 任务
}

// 初始化零值队列。
func ExampleE存取队列_E初始化() {
	var q etool.E存取队列
	q.E初始化()
	defer q.E清空()
	fmt.Println(q.E取数量())
	// Output:
	// 0
}

// 关闭空队列，让后续读取返回。
func ExampleE存取队列_E清空() {
	q := etool.New存取队列()
	q.E清空()
	fmt.Println(q.E弹出队列() == nil)
	// Output:
	// true
}

// 查看消费完毕后的队列长度。
func ExampleE存取队列_E取数量() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列(1)
	q.E弹出队列()
	fmt.Println(q.E取数量())
	// Output:
	// 0
}

// 按写入顺序读取两项。
func ExampleE存取队列_E压入队列() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	fmt.Println(q.E弹出队列(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// 按写入顺序读取两项。
func ExampleE存取队列_E弹出队列() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入队列("乙")
	fmt.Println(q.E弹出队列(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// 该入口仍以先进先出的顺序处理成员。
func ExampleE存取队列_E压入顶部() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入顶部("乙")
	fmt.Println(q.E弹出尾部(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// 该入口仍以先进先出的顺序处理成员。
func ExampleE存取队列_E弹出尾部() {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列("甲")
	q.E压入顶部("乙")
	fmt.Println(q.E弹出尾部(), q.E弹出队列())
	// Output:
	// 甲 乙
}

// TestNew存取队列 核对初始长度。
func TestNew存取队列(t *testing.T) {
	q := etool.New存取队列()
	defer q.E清空()
	if got := q.E取数量(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE存取队列_E初始化 检查关闭后重新初始化的队列。
func TestE存取队列_E初始化(t *testing.T) {
	q := etool.New存取队列()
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
	q := etool.New存取队列()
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

// TestE存取队列_E取数量 等待后台搬运结束，再核对元素数。
func TestE存取队列_E取数量(t *testing.T) {
	q := etool.New存取队列()
	defer q.E清空()
	q.E压入队列(1)
	q.E压入队列(2)
	deadline := time.Now().Add(3 * time.Second)
	for q.E取数量() != 2 {
		if time.Now().After(deadline) {
			t.Fatalf("队列长度为 %d", q.E取数量())
		}
		runtime.Gosched()
	}
	if q.E弹出队列() != 1 || q.E弹出队列() != 2 {
		t.Fatal("队列顺序错误")
	}
}

// TestE存取队列_E压入队列 验证混用队列入口时的先后顺序。
func TestE存取队列_E压入队列(t *testing.T) {
	q := etool.New存取队列()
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
	q := etool.New存取队列()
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
	q := etool.New存取队列()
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
	q := etool.New存取队列()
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
