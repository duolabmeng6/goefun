package testcheck_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 操作成功时继续测试。
func ExampleNoError() {
	var t testing.T
	testcheck.NoError(&t, nil)
	fmt.Println(t.Failed())
	// Output:
	// false
}

// 核对订单号。
func ExampleEqual() {
	var t testing.T
	testcheck.Equal(&t, "0386", "0386")
	fmt.Println(t.Failed())
	// Output:
	// false
}

// 核对切片中的元素及顺序。
func ExampleDeepEqual() {
	var t testing.T
	testcheck.DeepEqual(&t, []int{1, 2}, []int{1, 2})
	fmt.Println(t.Failed())
	// Output:
	// false
}

// report 只记录错误和停止请求，用于核对失败时报告的内容及位置。
type report struct {
	testing.TB
	helper   int
	fatal    any
	messages []string
}

// Helper 记录测试框架应跳过的辅助调用。
func (r *report) Helper() { r.helper++ }

// Fatal 记录传给测试框架的原始错误。
func (r *report) Fatal(v ...any) { r.fatal = v[0] }

// Errorf 记录格式化后的失败信息。
func (r *report) Errorf(f string, v ...any) { r.messages = append(r.messages, fmt.Sprintf(f, v...)) }

// Test断言失败 核对相同值直接通过，比较失败能继续检查，操作错误保留原错误并停止。
func Test断言失败(t *testing.T) {
	r := new(report)
	testcheck.NoError(r, nil)
	testcheck.Equal(r, 1, 1)
	testcheck.DeepEqual(r, []string{}, []string{})
	if r.fatal != nil || len(r.messages) > 0 {
		t.Fatalf("相同值误报 %v %v", r.fatal, r.messages)
	}
	testcheck.Equal(r, "甲", "乙")
	testcheck.DeepEqual(r, []int(nil), []int{})
	if r.fatal != nil || len(r.messages) != 2 || r.messages[0] != `得到 "甲"，期望 "乙"` || r.messages[1] != "得到 []int(nil)，期望 []int{}" {
		t.Fatalf("比较报告 %v %v", r.fatal, r.messages)
	}
	testcheck.NoError(r, io.ErrUnexpectedEOF)
	if r.fatal != io.ErrUnexpectedEOF || r.helper != 3 {
		t.Fatalf("停止信号 %v，辅助调用 %d 次", r.fatal, r.helper)
	}
}
