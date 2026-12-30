// Package testcheck 合并仓内测试中重复的比较、条件和错误检查，失败位置指向用例的调用行。
package testcheck

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// NoError 在 err 非空时停止当前用例，保留原始错误。
func NoError(t testing.TB, err error) {
	if err != nil {
		t.Helper()
		t.Fatal(err)
	}
}

// Equal 按 Go 的相等规则检查两个可比较的值。失败后继续执行当前用例。
func Equal[T comparable](t testing.TB, got, want T) {
	if got != want {
		t.Helper()
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// DeepEqual 使用 [reflect.DeepEqual] 检查复合值，保留 nil 和非空引用的区别。
func DeepEqual(t testing.TB, got, want any) {
	if !reflect.DeepEqual(got, want) {
		t.Helper()
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// Checkf 在条件不满足时报告格式化信息，继续检查其他结果。
func Checkf(t testing.TB, ok bool, format string, args ...any) {
	if !ok {
		t.Helper()
		t.Errorf(format, args...)
	}
}

// Requiref 在条件不满足时报告格式化信息并停止当前测试。仅在测试协程中使用。
func Requiref(t testing.TB, ok bool, format string, args ...any) {
	if !ok {
		t.Helper()
		t.Fatalf(format, args...)
	}
}

// ErrOf 取出双返回值中的错误。只在测试无需核对另一个返回值时使用。
func ErrOf[T any](_ T, err error) error { return err }

// RequireErrorIs 用 [errors.Is] 核对错误。不匹配时报告原始错误并停止当前测试。
func RequireErrorIs(t testing.TB, err, want error) {
	if !errors.Is(err, want) {
		t.Helper()
		t.Fatal(err)
	}
}

// Equalf 比较两个值，失败时报告指定场景和实际差异，继续执行当前用例。
func Equalf[T comparable](t testing.TB, got, want T, format string, args ...any) {
	if got != want {
		t.Helper()
		t.Errorf("%s 得到 %#v，期望 %#v", fmt.Sprintf(format, args...), got, want)
	}
}

// RequireEqualf 比较两个值，失败时报告指定场景和实际差异，停止当前用例。仅在测试协程中使用。
func RequireEqualf[T comparable](t testing.TB, got, want T, format string, args ...any) {
	if got != want {
		t.Helper()
		t.Fatalf("%s 得到 %#v，期望 %#v", fmt.Sprintf(format, args...), got, want)
	}
}
