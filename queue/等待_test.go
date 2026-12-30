package queue

import (
	"runtime"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test重新打开唤醒等待者 确认旧的等待者不会取走重新打开后写入的任务。
func Test重新打开唤醒等待者(t *testing.T) {
	q := New存取队列()
	defer q.E清空()
	got := make(chan any, 1)
	go func() { got <- q.E弹出尾部() }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		q.mu.Lock()
		waiting := q.ready != nil
		q.mu.Unlock()
		if waiting {
			break
		}
		testcheck.Requiref(t, !time.Now().After(deadline), "读取未开始等待")
		runtime.Gosched()
	}
	q.E初始化()
	q.E压入队列(1)
	select {
	case v := <-got:
		testcheck.Requiref(t, v == nil && q.E取数量() == 1, "旧队列读到 %v", v)
	case <-time.After(3 * time.Second):
		t.Fatal("旧队列仍在等待")
	}
}
