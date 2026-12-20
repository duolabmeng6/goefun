package core_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// TestNewStrArray 检查新数组没有元素。
func TestNewStrArray(t *testing.T) {
	if got := core.NewStrArray(true).Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestNewStrArraySize 核对初始长度、容量和零值。
func TestNewStrArraySize(t *testing.T) {
	a := core.NewStrArraySize(2, 5)
	if a.Len() != 2 || cap(a.Array) != 5 || a.Get(0) != "" {
		t.Fatalf("初始值 %#v，容量 %d", a.Array, cap(a.Array))
	}
}

// TestNewStrArrayFrom 核对数组与输入切片的存储关系。
func TestNewStrArrayFrom(t *testing.T) {
	原始 := []string{"旧"}
	a := core.NewStrArrayFrom(原始)
	原始[0] = "新"
	if got := a.Get(0); got != "新" {
		t.Errorf("得到 %v，期望 %v", got, "新")
	}
}

// TestNewStrArrayFromCopy 核对数组与输入切片的存储关系。
func TestNewStrArrayFromCopy(t *testing.T) {
	原始 := []string{"旧"}
	a := core.NewStrArrayFromCopy(原始)
	原始[0] = "新"
	if got := a.Get(0); got != "旧" {
		t.Errorf("得到 %v，期望 %v", got, "旧")
	}
}

// TestNew文本型数组 检查默认启用锁时切片副本不会改写原数组。
func TestNew文本型数组(t *testing.T) {
	a := core.New文本型数组().Append("甲")
	s := a.Slice()
	s[0] = "乙"
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}
