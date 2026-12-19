// Rémy Mathieu © 2016

// Package sizedwaitgroup 在等待整批任务完成的同时限制并发任务数。
//
// 用 [New] 创建等待组。需要在等待名额时响应取消信号，可用 [SizedWaitGroup.AddWithContext]。
// 每次成功登记都应配对调用 [SizedWaitGroup.Done]。
package sizedwaitgroup

import (
	"context"
	"math"
	"sync"
)

// SizedWaitGroup 将等待计数和并发名额组合在一起。请用 [New] 初始化，使用后不要复制。
type SizedWaitGroup struct {
	Size int

	current chan struct{}
	wg      sync.WaitGroup
}

// New 创建限制并发任务数的等待组。limit 为正时指定上限，非正时采用 [math.MaxInt32]。
func New(limit int) SizedWaitGroup {
	size := math.MaxInt32
	if limit > 0 {
		size = limit
	}
	return SizedWaitGroup{
		Size: size,

		current: make(chan struct{}, size),
		wg:      sync.WaitGroup{},
	}
}

// Add 登记任务，在达到并发上限时阻塞。启动协程前调用，并在协程结束时调用 [SizedWaitGroup.Done]。
func (s *SizedWaitGroup) Add() {
	s.AddWithContext(context.Background())
}

// AddWithContext 等待并登记任务，成功时返回 nil。
//
// 等待名额时如果选中取消信号则返回上下文错误。只有成功登记的任务才应调用 [SizedWaitGroup.Done]。
func (s *SizedWaitGroup) AddWithContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.current <- struct{}{}:
		break
	}
	s.wg.Add(1)
	return nil
}

// Done 释放一个名额并减少等待计数。每个成功登记的任务须恰好调用一次，否则可能阻塞。
func (s *SizedWaitGroup) Done() {
	<-s.current
	s.wg.Done()
}

// Wait 等待所有已登记任务完成。复用前须等上一批 Wait 返回。
func (s *SizedWaitGroup) Wait() {
	s.wg.Wait()
}
