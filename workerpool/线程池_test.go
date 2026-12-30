package workerpool_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/workerpool"
)

// waitPool 为等待设置超时，便于定位未释放的名额。
func waitPool(t *testing.T, p *workerpool.E线程池) {
	t.Helper()
	done := make(chan struct{})
	go func() { p.E等待任务完成(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("等待任务完成超时")
	}
}

// TestNew线程池 统计并发峰值及完成数量。
func TestNew线程池(t *testing.T) {
	p := workerpool.New线程池(2)
	var active, completed atomic.Int32
	for i := 0; i < 64; i++ {
		p.E加入任务()
		go func() {
			defer p.E完成()
			if n := active.Add(1); n > 2 {
				t.Errorf("并发数 %d 超出上限", n)
			}
			runtime.Gosched()
			active.Add(-1)
			completed.Add(1)
		}()
	}
	p.E等待任务完成()
	if n := completed.Load(); n != 64 {
		t.Fatalf("完成了 %d 个任务", n)
	}
}

// TestE线程池_E初始化 在一批任务结束后更改上限。
func TestE线程池_E初始化(t *testing.T) {
	p := workerpool.New线程池(2)
	p.E加入任务()
	p.E完成()
	p.E等待任务完成()
	p.E初始化(1)
	p.E加入任务()
	p.E完成()
	waitPool(t, p)
}

// TestE线程池_E加入任务 确认名额释放后下一项任务可以登记。
func TestE线程池_E加入任务(t *testing.T) {
	p := workerpool.New线程池(1)
	p.E加入任务()
	ready := make(chan struct{})
	go func() { p.E加入任务(); close(ready); p.E完成() }()
	p.E完成()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("任务未获得空闲名额")
	}
	waitPool(t, p)
}

// TestE线程池_E等待任务完成 确认等待结束后可见任务的写入。
func TestE线程池_E等待任务完成(t *testing.T) {
	p := workerpool.New线程池(2)
	p.E加入任务()
	var result int
	go func() { defer p.E完成(); result = 42 }()
	waitPool(t, p)
	testcheck.Requiref(t, result == 42, "任务结果 %d", result)
}

// TestE线程池_E完成 完成后允许重用计数器。
func TestE线程池_E完成(t *testing.T) {
	p := workerpool.New线程池(2)
	for i := 0; i < 3; i++ {
		p.E加入任务()
		p.E完成()
		waitPool(t, p)
	}
}

// TestNew读写共享锁 用独占锁保护共享计数器。
func TestNew读写共享锁(t *testing.T) {
	mu := workerpool.New读写共享锁()
	var wg sync.WaitGroup
	var n int
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); mu.E开始写(); defer mu.E结束写(); n++ }()
	}
	wg.Wait()
	testcheck.Requiref(t, n == 32, "计数 %d", n)
}

// TestE读写共享锁_E开始读 验证可同时持有多个读锁。
func TestE读写共享锁_E开始读(t *testing.T) {
	mu := workerpool.New读写共享锁()
	mu.E开始读()
	defer mu.E结束读()
	done := make(chan struct{})
	go func() { mu.E开始读(); mu.E结束读(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("取得后续锁超时")
	}
}

// TestE读写共享锁_E结束读 验证读锁释放后可以获取写锁。
func TestE读写共享锁_E结束读(t *testing.T) {
	mu := workerpool.New读写共享锁()
	mu.E开始读()
	mu.E结束读()
	done := make(chan struct{})
	go func() { mu.E开始写(); mu.E结束写(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("取得后续锁超时")
	}
}

// TestE读写共享锁_E开始写 验证写锁释放后可以获取读锁。
func TestE读写共享锁_E开始写(t *testing.T) {
	mu := workerpool.New读写共享锁()
	mu.E开始写()
	mu.E结束写()
	done := make(chan struct{})
	go func() { mu.E开始读(); mu.E结束读(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("取得后续锁超时")
	}
}

// TestE读写共享锁_E结束写 验证写锁释放后可以获取写锁。
func TestE读写共享锁_E结束写(t *testing.T) {
	mu := workerpool.New读写共享锁()
	mu.E开始写()
	mu.E结束写()
	done := make(chan struct{})
	go func() { mu.E开始写(); mu.E结束写(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("取得后续锁超时")
	}
}

// Test读写互斥属性 在不同并发上限下检查成对字段的可见性，所有写操作恰好计入一次。
func Test读写互斥属性(t *testing.T) {
	for _, limit := range []int{1, 2, 4, 7, 16} {
		for _, lock := range []*workerpool.E读写共享锁{new(workerpool.E读写共享锁), workerpool.New读写共享锁()} {
			pool := workerpool.New线程池(limit)
			first, second := 0, 0
			for j := 0; j < 96; j++ {
				write := j%3 == 0
				pool.E加入任务()
				go func() {
					defer pool.E完成()
					for i := 0; i < 8; i++ {
						if write {
							lock.E开始写()
							first++
							runtime.Gosched()
							second++
							lock.E结束写()
						} else {
							lock.E开始读()
							a := first
							runtime.Gosched()
							b := second
							lock.E结束读()
							if a != b {
								t.Errorf("并发上限 %d，读取了部分更新 %d %d", limit, a, b)
							}
						}
					}
				}()
			}
			waitPool(t, pool)
			if first != 256 || second != 256 {
				t.Fatalf("并发上限 %d，更新计数 %d %d", limit, first, second)
			}
		}
	}
}
