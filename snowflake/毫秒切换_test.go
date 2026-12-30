package snowflake_test

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/snowflake"
)

// Test毫秒用尽 固定时钟，在连续三个毫秒内每轮取满 4096 个编号。
func Test毫秒用尽(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		g, err := snowflake.E创建(341)
		testcheck.NoError(t, err)
		first := (start.UnixMilli()-1288834974657)<<22 | 341<<12
		for i := range int64(3*4096 + 1) {
			want := first + (i>>12)<<22 + (i & 4095)
			if got := g.E取ID(); got != want {
				t.Fatalf("第 %d 个编号为 %d，期望 %d", i+1, got, want)
			}
		}
		testcheck.Equal(t, time.Since(start), 3*time.Millisecond)
	})
}

// Test并发跨毫秒 本毫秒号用完后，八个窗口各等到下个毫秒，按序号检查是否重复。
func Test并发跨毫秒(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// synctest 从 2000 年开始，将虚拟时间移至雪花纪元之后，覆盖短等待。
		time.Sleep(20*365*24*time.Hour + 750*time.Microsecond)
		g, err := snowflake.E创建(17)
		testcheck.NoError(t, err)
		for range 4096 {
			g.E取ID()
		}
		start := time.Now()
		out := make(chan int64, 8)
		for range cap(out) {
			go func() { out <- g.E取ID() }()
		}
		var ids [8]int64
		for i := range ids {
			ids[i] = <-out
		}
		slices.Sort(ids[:])
		first := (start.UnixMilli()+1-1288834974657)<<22 | 17<<12
		for i, id := range ids {
			testcheck.Equal(t, id, first+int64(i))
		}
		testcheck.Equal(t, time.Since(start), 250*time.Microsecond)
	})
}
