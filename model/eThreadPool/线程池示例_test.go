package eThreadPool_test

import (
	"fmt"
	"sync/atomic"

	"github.com/duolabmeng6/goefun/v2/model/eThreadPool"
)

// 把并发任务上限设为两个。
func ExampleNew线程池() {
	p := eThreadPool.New线程池(2)
	var total atomic.Int32
	for i := 0; i < 4; i++ {
		p.E加入任务()
		go func() { defer p.E完成(); total.Add(1) }()
	}
	p.E等待任务完成()
	fmt.Println(total.Load())
	// Output:
	// 4
}

// 在零值对象上设置并发上限。
func ExampleE线程池_E初始化() {
	var p eThreadPool.E线程池
	p.E初始化(1)
	p.E加入任务()
	p.E完成()
	p.E等待任务完成()
	fmt.Println("任务完成")
	// Output:
	// 任务完成
}

// 先占用名额，再启动一个任务。
func ExampleE线程池_E加入任务() {
	p := eThreadPool.New线程池(2)
	done := make(chan int, 1)
	p.E加入任务()
	go func() { defer p.E完成(); done <- 1 }()
	p.E等待任务完成()
	fmt.Println(<-done)
	// Output:
	// 1
}

// 完成所有分片后再读取结果。
func ExampleE线程池_E等待任务完成() {
	p := eThreadPool.New线程池(2)
	items := []int{2, 3}
	for i := range items {
		p.E加入任务()
		go func(i int) { defer p.E完成(); items[i] *= 2 }(i)
	}
	p.E等待任务完成()
	fmt.Println(items)
	// Output:
	// [4 6]
}

// 用 defer 保证任务返回时释放名额。
func ExampleE线程池_E完成() {
	p := eThreadPool.New线程池(2)
	p.E加入任务()
	var result string
	go func() { defer p.E完成(); result = "完成" }()
	p.E等待任务完成()
	fmt.Println(result)
	// Output:
	// 完成
}

// 创建锁并在写入结束后读取结果。
func ExampleNew读写共享锁() {
	mu := eThreadPool.New读写共享锁()
	mu.E开始写()
	n := 42
	mu.E结束写()
	mu.E开始读()
	defer mu.E结束读()
	fmt.Println(n)
	// Output:
	// 42
}

// 在读锁内读取共享值。
func ExampleE读写共享锁_E开始读() {
	mu := eThreadPool.New读写共享锁()
	n := 1
	mu.E开始读()
	defer mu.E结束读()
	fmt.Println(n)
	// Output:
	// 1
}

// 读取后释放锁，再执行写操作。
func ExampleE读写共享锁_E结束读() {
	mu := eThreadPool.New读写共享锁()
	n := 1
	mu.E开始读()
	snapshot := n
	mu.E结束读()
	mu.E开始写()
	n++
	mu.E结束写()
	fmt.Println(snapshot, n)
	// Output:
	// 1 2
}

// 在独占锁内更新计数器。
func ExampleE读写共享锁_E开始写() {
	mu := eThreadPool.New读写共享锁()
	n := 1
	mu.E开始写()
	defer mu.E结束写()
	n++
	fmt.Println(n)
	// Output:
	// 2
}

// 释放写锁后再打印快照。
func ExampleE读写共享锁_E结束写() {
	mu := eThreadPool.New读写共享锁()
	n := 1
	mu.E开始写()
	n++
	snapshot := n
	mu.E结束写()
	fmt.Println(snapshot)
	// Output:
	// 2
}
