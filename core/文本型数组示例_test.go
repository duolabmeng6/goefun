package core_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/core"
)

// 新建数组并连续追加元素。
func ExampleNewStrArray() {
	a := core.NewStrArray()
	fmt.Println(a.Append("春", "夏").Slice())
	// Output:
	// [春 夏]
}

// 先预留空间，再填入第一个元素。
func ExampleNewStrArraySize() {
	a := core.NewStrArraySize(1, 4)
	a.Set(0, "首项")
	fmt.Println(a.Slice())
	// Output:
	// [首项]
}

// 修改源切片，观察数组是否随之改变。
func ExampleNewStrArrayFrom() {
	原始 := []string{"旧"}
	a := core.NewStrArrayFrom(原始)
	原始[0] = "新"
	fmt.Println(a.Get(0))
	// Output:
	// 新
}

// 修改源切片，观察数组是否随之改变。
func ExampleNewStrArrayFromCopy() {
	原始 := []string{"旧"}
	a := core.NewStrArrayFromCopy(原始)
	原始[0] = "新"
	fmt.Println(a.Get(0))
	// Output:
	// 旧
}

// 新建文本数组并加入首项。
func ExampleNew文本型数组() {
	a := core.New文本型数组()
	a.E加入成员("明信片")
	fmt.Println(a.E取值(0))
	// Output:
	// 明信片
}
