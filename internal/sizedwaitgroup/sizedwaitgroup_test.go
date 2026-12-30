package sizedwaitgroup

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestWait 验证所有已登记的任务结束后才返回。
func TestWait(t *testing.T) {
	swg := New(10)
	var c uint32

	for i := 0; i < 10000; i++ {
		swg.Add()
		go func(c *uint32) {
			defer swg.Done()
			atomic.AddUint32(c, 1)
		}(&c)
	}

	swg.Wait()

	testcheck.Requiref(t, c == 10000, "%d, not all routines have been executed.", c)
}

// TestThrottling 检查同时使用的名额不超过上限。
func TestThrottling(t *testing.T) {
	var c uint32

	swg := New(4)

	testcheck.Requiref(t, len(swg.current) == 0, "the SizedWaitGroup should start with zero.")

	for i := 0; i < 10000; i++ {
		swg.Add()
		go func(c *uint32) {
			defer swg.Done()
			atomic.AddUint32(c, 1)
			if len(swg.current) > 4 {
				t.Error("not the good amount of routines spawned.")
				return
			}
		}(&c)
	}

	swg.Wait()
}

// TestNoThrottling 检查未设置上限时的批量任务完成情况。
func TestNoThrottling(t *testing.T) {
	var c uint32
	swg := New(0)
	testcheck.Requiref(t, len(swg.current) == 0, "the SizedWaitGroup should start with zero.")
	for i := 0; i < 10000; i++ {
		swg.Add()
		go func(c *uint32) {
			defer swg.Done()
			atomic.AddUint32(c, 1)
		}(&c)
	}
	swg.Wait()
	testcheck.Requiref(t, c == 10000, "%d, not all routines have been executed.", c)
}

// TestAddWithContext 验证没有可用名额时能够取消等待。
func TestAddWithContext(t *testing.T) {
	ctx, cancelFunc := context.WithCancel(context.TODO())

	swg := New(1)

	if err := swg.AddWithContext(ctx); err != nil {
		t.Fatalf("AddContext returned error: %v", err)
	}

	cancelFunc()
	if err := swg.AddWithContext(ctx); err != context.Canceled {
		t.Fatalf("AddContext returned non-context.Canceled error: %v", err)
	}

	swg.Done()
	swg.Wait()
}
