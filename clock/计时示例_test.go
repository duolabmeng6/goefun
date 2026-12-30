package clock_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/clock"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 创建计时器后即可读取耗时。
func ExampleNew时间统计类() {
	计时 := clock.New时间统计类()
	fmt.Println(计时.E取毫秒() != "")
	// Output:
	// true
}

// 确认毫秒是整数文本。
func ExampleE时间统计类_E取毫秒() {
	计时 := clock.New时间统计类()
	fmt.Println(regexp.MustCompile("^[0-9]+$").MatchString(计时.E取毫秒()))
	// Output:
	// true
}

// 确认秒数保留三位小数。
func ExampleE时间统计类_E取秒() {
	计时 := clock.New时间统计类()
	fmt.Println(regexp.MustCompile("^[0-9]+[.][0-9]{3}$").MatchString(计时.E取秒()))
	// Output:
	// true
}

// 把计时起点重置到当前时刻。
func ExampleE时间统计类_E开始() {
	计时 := clock.New时间统计类()
	计时.E开始()
	fmt.Println(计时.E取秒() != "")
	// Output:
	// true
}

// TestNew时间统计类 确认构造时已经开始计时。
func TestNew时间统计类(t *testing.T) {
	before := time.Now()
	timer := clock.New时间统计类()
	ms, err := strconv.ParseInt(timer.E取毫秒(), 10, 64)
	testcheck.Requiref(t, err == nil && ms >= 0 && ms <= time.Since(before).Milliseconds(), "初始耗时 %d，错误 %v", ms, err)
}

// TestE时间统计类_E取毫秒 读取并解析非负耗时。
func TestE时间统计类_E取毫秒(t *testing.T) {
	timer := clock.New时间统计类()
	text := timer.E取毫秒()
	if n, err := strconv.ParseFloat(text, 64); err != nil || n < 0 {
		t.Fatalf("耗时文本 %q，错误 %v", text, err)
	}
}

// TestE时间统计类_E取秒 读取并解析非负耗时。
func TestE时间统计类_E取秒(t *testing.T) {
	timer := clock.New时间统计类()
	text := timer.E取秒()
	if n, err := strconv.ParseFloat(text, 64); err != nil || n < 0 {
		t.Fatalf("耗时文本 %q，错误 %v", text, err)
	}
}
