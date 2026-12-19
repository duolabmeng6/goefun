package core_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v3/core"
)

// 创建计时器后即可读取耗时。
func ExampleNew时间统计类() {
	计时 := core.New时间统计类()
	fmt.Println(计时.E取毫秒() != "")
	// Output:
	// true
}

// TestNew时间统计类 确认构造时已经开始计时。
func TestNew时间统计类(t *testing.T) {
	before := time.Now()
	timer := core.New时间统计类()
	ms, err := strconv.ParseInt(timer.E取毫秒(), 10, 64)
	if err != nil || ms < 0 || ms > time.Since(before).Milliseconds() {
		t.Fatalf("初始耗时 %d，错误 %v", ms, err)
	}
}
