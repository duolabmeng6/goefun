package regex_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/regex"
)

// 查找所有带编号的条目。
func ExampleNew正则表达式() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取匹配数量())
	// Output:
	// 2
}

// 在零值对象上创建一次搜索。
func ExampleE正则表达式_E创建() {
	var r regex.E正则表达式
	fmt.Println(r.E创建("[0-9]+", "编号12"))
	// Output:
	// true
}

// 统计条目总数。
func ExampleE正则表达式_E取匹配数量() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取匹配数量())
	// Output:
	// 2
}

// 查看第二条的完整文本。
func ExampleE正则表达式_E取匹配文本() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取匹配文本(1))
	// Output:
	// 编号34
}

// 只取首条记录中的数字。
func ExampleE正则表达式_E取子匹配文本() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取子匹配文本(0, 1))
	// Output:
	// 12
}

// 计算完整匹配和捕获组的总数。
func ExampleE正则表达式_E取子匹配数量() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取子匹配数量())
	// Output:
	// 2
}

// 按行显示完整匹配和捕获组。
func ExampleE正则表达式_GetResult() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.GetResult())
	// Output:
	// [[编号12 12] [编号34 34]]
}

// 保留捕获到的数字，修改编号格式。
func ExampleE正则表达式_E替换() {
	r, ok := regex.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E替换("ID-$1"))
	// Output:
	// ID-12 ID-34
}

// TestNew正则表达式 验证未命中时仍返回可用对象。
func TestNew正则表达式(t *testing.T) {
	r, ok := regex.New正则表达式("[0-9]+", "abc")
	testcheck.Requiref(t, !ok && r != nil && r.E取匹配数量() == 0, "匹配状态 %v，结果 %v", ok, r)
}

// TestE正则表达式_E创建 验证重复搜索会更新匹配结果。
func TestE正则表达式_E创建(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.Requiref(t, !r.E创建("[0-9]", "abc") && r.E取匹配数量() == 0, "再次搜索后仍有匹配")
}

// TestE正则表达式_E取匹配数量 使用两条记录和两个捕获组检查完整匹配数。
func TestE正则表达式_E取匹配数量(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.E取匹配数量(), 2)
}

// TestE正则表达式_E取匹配文本 使用两条记录和两个捕获组检查首个匹配。
func TestE正则表达式_E取匹配文本(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.E取匹配文本(0), "a1")
}

// TestE正则表达式_E取子匹配文本 使用两条记录和两个捕获组检查分组边界。
func TestE正则表达式_E取子匹配文本(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.E取子匹配文本(1, 2), "2")
	testcheck.Equal(t, r.E取子匹配文本(-1, 0), "")
	testcheck.Equal(t, r.E取子匹配文本(0, -1), "")
	testcheck.Equal(t, r.E取子匹配文本(2, 0), "")
	testcheck.Equal(t, r.E取子匹配文本(0, 3), "")
}

// TestE正则表达式_E取子匹配数量 使用两条记录和两个捕获组检查分组计数。
func TestE正则表达式_E取子匹配数量(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.E取子匹配数量(), 3)
}

// TestE正则表达式_GetResult 使用两条记录和两个捕获组检查二维结果。
func TestE正则表达式_GetResult(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.GetResult(), [][]string{{"a1", "a", "1"}, {"b2", "b", "2"}})
}

// TestE正则表达式_E替换 使用两条记录和两个捕获组检查捕获组替换和原数据。
func TestE正则表达式_E替换(t *testing.T) {
	r, ok := regex.New正则表达式("([a-z])([0-9])", "a1 b2")
	testcheck.Requiref(t, ok, "应匹配到两组")
	testcheck.DeepEqual(t, r.E替换("$2$1"), "1a 2b")
	testcheck.Equal(t, r.E取匹配文本(0), "a1")
}
