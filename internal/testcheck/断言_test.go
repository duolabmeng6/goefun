package testcheck_test

import (
	"fmt"
	"io"
	"strconv"
	"strings"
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

// 对照订单数量。
func ExampleCheckf() {
	var t testing.T
	n := 2
	testcheck.Checkf(&t, n == 2, "得到 %d 笔订单", n)
	fmt.Println(t.Failed())
	// Output:
	// false
}

// 使用第一项之前先检查是否有订单。
func ExampleRequiref() {
	var t testing.T
	orders := []string{"0386"}
	testcheck.Requiref(&t, len(orders) > 0, "订单为空")
	fmt.Println(orders[0])
	// Output:
	// 0386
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

// Fatalf 记录需停止时的格式化信息。
func (r *report) Fatalf(f string, v ...any) { r.fatal = fmt.Sprintf(f, v...) }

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

// Test条件失败 核对两个条件函数报告的信息、辅助调用次数和停止行为。
func Test条件失败(t *testing.T) {
	r := new(report)
	testcheck.Requiref(r, true, "不应停止")
	testcheck.Checkf(r, true, "不应报告")
	if r.helper != 0 || r.fatal != nil || len(r.messages) > 0 {
		t.Fatal("满足条件时误报")
	}
	testcheck.Checkf(r, false, "得到 %d 项", 2)
	if r.helper != 1 || r.fatal != nil || len(r.messages) != 1 || r.messages[0] != "得到 2 项" {
		t.Fatal("报告方式不符")
	}
	testcheck.Requiref(r, false, "订单 %s 缺失", "0386")
	if r.helper != 2 || r.fatal != "订单 0386 缺失" || len(r.messages) != 1 {
		t.Fatal("停止方式不符")
	}
}

// 忽略已知的写入长度，核对错误。
func ExampleErrOf() {
	var out strings.Builder
	fmt.Println(testcheck.ErrOf(out.WriteString("订单")))
	// Output:
	// <nil>
}

// 核对读取空文件时的结束标记。
func ExampleRequireErrorIs() {
	var t testing.T
	_, err := strings.NewReader("").Read(make([]byte, 1))
	testcheck.RequireErrorIs(&t, err, io.EOF)
	fmt.Println(t.Failed())
	// Output:
	// false
}

// Test保留错误 检查包装错误、空值以及失败时的调用位置。
func Test保留错误(t *testing.T) {
	r := new(report)
	wrapped := fmt.Errorf("读取记录 %w", io.ErrUnexpectedEOF)
	err := testcheck.ErrOf([]byte("部分"), wrapped)
	testcheck.RequireErrorIs(r, err, io.ErrUnexpectedEOF)
	if err != wrapped || r.helper != 0 || r.fatal != nil || testcheck.ErrOf(1, nil) != nil {
		t.Fatal("错误未原样保留")
	}
	testcheck.RequireErrorIs(r, err, io.EOF)
	if r.helper != 1 || r.fatal != wrapped {
		t.Fatal("忽略了不匹配的错误")
	}
}

// 核对每单的件数，出错时显示单号。
func ExampleEqualf() {
	var t testing.T
	testcheck.Equalf(&t, 2, 2, "订单 %04d", 386)
	fmt.Println(t.Failed())
	// Output:
	// false
}

// 检查第一项之前先确认批次数量。
func ExampleRequireEqualf() {
	var t testing.T
	orders := []string{"0386", "0387"}
	testcheck.RequireEqualf(&t, len(orders), 2, "第 %d 批", 1)
	fmt.Println(orders[0])
	// Output:
	// 0386
}

// Test场景比较 核对无差异时不报告，失败时保留输入、具体值和期望，并区分停止或继续。
func Test场景比较(t *testing.T) {
	r := new(report)
	testcheck.Equalf(r, 3, 3, "件数")
	testcheck.RequireEqualf(r, "甲", "甲", "名称")
	if r.helper != 0 || r.fatal != nil || len(r.messages) != 0 {
		t.Fatal("满足条件时误报")
	}
	testcheck.Equalf(r, 0, 2, "订单 %04d", 386)
	if r.helper != 1 || r.fatal != nil || len(r.messages) != 1 || r.messages[0] != "订单 0386 得到 0，期望 2" {
		t.Fatal("件数报告错误", r.messages)
	}
	testcheck.RequireEqualf(r, "甲", "乙", "第 %d 行", 7)
	if r.helper != 2 || r.fatal != `第 7 行 得到 "甲"，期望 "乙"` || len(r.messages) != 1 {
		t.Fatal("停止方式错误", r.fatal)
	}
}

// 将调用结果交给测试断言，关心的值和错误都来自同一次调用。
func ExampleResult() {
	var t testing.T
	result := testcheck.Result(strconv.Atoi("0386"))
	result.Require(&t, 386, "单号")
	fmt.Println(t.Failed())
	// Output: false
}

// 取出单价和数量再计算总价。
func ExamplePair_Must() {
	var t testing.T
	price := testcheck.Result(strconv.Atoi("1290")).Must(&t)
	count := testcheck.Result(strconv.Atoi("2")).Must(&t)
	fmt.Println(price * count)
	// Output: 2580
}

// 验证清单长度和解析错误。
func ExamplePair_Require() {
	var t testing.T
	testcheck.Result(strconv.Atoi("004")).Require(&t, 4, "清单长度")
	fmt.Println(t.Failed())
	// Output: false
}

// Test读取结果 检查调用成功、返回错误、值不匹配和空切片，保留原始错误和失败场景。
func Test读取结果(t *testing.T) {
	r := new(report)
	got := testcheck.Result(strconv.Atoi("0386"))
	got.Require(r, 386, "单号")
	if got.Must(r) != 386 || r.helper != 0 || r.fatal != nil {
		t.Fatal("正常取值未通过")
	}
	err := fmt.Errorf("读取失败")
	bad := testcheck.Result(386, err)
	bad.Must(r)
	if r.helper != 1 || r.fatal != err {
		t.Fatal("丢失原始错误或报告位置")
	}
	bad.Require(r, 386, "单号")
	if r.helper != 2 || r.fatal != "单号 得到 386，期望 386，错误 读取失败" {
		t.Fatal(r.fatal)
	}
	testcheck.Result([]string{}, nil).Require(r, nil, "空列表")
	if r.helper != 3 || r.fatal != "空列表 得到 []string{}，期望 []string(nil)，错误 <nil>" {
		t.Fatal(r.fatal)
	}
}
