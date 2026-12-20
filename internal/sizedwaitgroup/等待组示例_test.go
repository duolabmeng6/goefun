package sizedwaitgroup_test

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/duolabmeng6/goefun/v2/internal/sizedwaitgroup"
)

// 指定最多四个并发任务。
func ExampleNew() {
	g := sizedwaitgroup.New(4)
	fmt.Println(g.Size)
	// Output:
	// 4
}

// 先登记再启动协程。
func ExampleSizedWaitGroup_Add() {
	g := sizedwaitgroup.New(1)
	g.Add()
	var result int
	go func() { defer g.Done(); result = 7 }()
	g.Wait()
	fmt.Println(result)
	// Output:
	// 7
}

// 名额已占用时，用上下文取消等待。
func ExampleSizedWaitGroup_AddWithContext() {
	g := sizedwaitgroup.New(1)
	g.Add()
	defer g.Done()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fmt.Println(g.AddWithContext(ctx) == context.Canceled)
	// Output:
	// true
}

// 在任务返回时释放名额。
func ExampleSizedWaitGroup_Done() {
	g := sizedwaitgroup.New(1)
	g.Add()
	done := make(chan string, 1)
	go func() { defer g.Done(); done <- "完成" }()
	g.Wait()
	fmt.Println(<-done)
	// Output:
	// 完成
}

// 读取所有任务完成后的结果。
func ExampleSizedWaitGroup_Wait() {
	g := sizedwaitgroup.New(1)
	var count atomic.Int32
	for i := 0; i < 3; i++ {
		g.Add()
		go func() { defer g.Done(); count.Add(1) }()
	}
	g.Wait()
	fmt.Println(count.Load())
	// Output:
	// 3
}
