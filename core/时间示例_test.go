package core_test

import (
	"fmt"
	"time"

	"github.com/duolabmeng6/goefun/v2/core"
)

// 检查当前日期对象已初始化。
func ExampleNew日期时间型() {
	现在 := core.New日期时间型()
	fmt.Println(现在.Time != nil)
	// Output:
	// true
}

// 检查当前日期对象已初始化。
func ExampleE取现行时间() {
	现在 := core.E取现行时间()
	fmt.Println(现在.Time != nil)
	// Output:
	// true
}

// 比较秒级时间戳和当前系统时间。
func ExampleE取时间戳() {
	开始 := time.Now().Unix()
	秒 := core.E取时间戳()
	fmt.Println(开始 <= 秒 && 秒 <= time.Now().Unix())
	// Output:
	// true
}

// 解析日期前先准备输入，解析后检查 Time 字段。
func ExampleE到时间() {
	日期 := core.E到时间("2024-02-29 12:00:00")
	if 日期.Time == nil {
		panic("无法解析日期")
	}
	fmt.Println(日期.E时间到文本("Y-m-d"))
	// Output:
	// 2024-02-29
}

// 把毫秒时间戳转换为整秒。
func ExampleE到时间从时间戳() {
	fmt.Println(core.E到时间从时间戳(1700000000123).E取时间戳())
	// Output:
	// 1700000000
}
