package datetime_test

import (
	"fmt"
	"time"

	"github.com/duolabmeng6/goefun/v2/datetime"
)

// 检查当前日期对象已初始化。
func ExampleNew日期时间型() {
	现在 := datetime.New日期时间型()
	fmt.Println(现在.Time != nil)
	// Output:
	// true
}

// 检查当前日期对象已初始化。
func ExampleE取现行时间() {
	现在 := datetime.E取现行时间()
	fmt.Println(现在.Time != nil)
	// Output:
	// true
}

// 比较秒级时间戳和当前系统时间。
func ExampleE取时间戳() {
	开始 := time.Now().Unix()
	秒 := datetime.E取时间戳()
	fmt.Println(开始 <= 秒 && 秒 <= time.Now().Unix())
	// Output:
	// true
}

// 解析日期前先准备输入，解析后检查 Time 字段。
func ExampleE到时间() {
	日期 := datetime.E到时间("2024-02-29 12:00:00")
	if 日期.Time == nil {
		panic("无法解析日期")
	}
	fmt.Println(日期.E时间到文本("Y-m-d"))
	// Output:
	// 2024-02-29
}

// 把毫秒时间戳转换为整秒。
func ExampleE到时间从时间戳() {
	fmt.Println(datetime.E到时间从时间戳(1700000000123).E取时间戳())
	// Output:
	// 1700000000
}

// 闰日是星期四。
func ExampleE日期时间型_E取星期几() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取星期几())
	// Output:
	// 4
}

// 查看闰年二月有几天。
func ExampleE日期时间型_E取月天数() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取月天数())
	// Output:
	// 29
}

// 从固定时刻读取年份。
func ExampleE日期时间型_E取年份() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取年份())
	// Output:
	// 2024
}

// 从固定时刻读取月份。
func ExampleE日期时间型_E取月份() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取月份())
	// Output:
	// 2
}

// 查看闰日的日期。
func ExampleE日期时间型_E取日() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取日())
	// Output:
	// 29
}

// 从固定时刻读取小时。
func ExampleE日期时间型_E取小时() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取小时())
	// Output:
	// 15
}

// 从固定时刻读取分钟。
func ExampleE日期时间型_E取分钟() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取分钟())
	// Output:
	// 4
}

// 从固定时刻读取秒。
func ExampleE日期时间型_E取秒() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E取秒())
	// Output:
	// 5
}

// 从固定时刻读取毫秒。
func ExampleE日期时间型_E取毫秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取毫秒())
	// Output:
	// 123
}

// 从固定时刻读取微秒。
func ExampleE日期时间型_E取微秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取微秒())
	// Output:
	// 123456
}

// 从固定时刻读取纳秒。
func ExampleE日期时间型_E取纳秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取纳秒())
	// Output:
	// 123456789
}

// 取整秒，舍弃秒内的小数部分。
func ExampleE日期时间型_E取时间戳() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取时间戳())
	// Output:
	// 1700000000
}

// 从固定时刻读取时间戳毫秒。
func ExampleE日期时间型_E取时间戳毫秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取时间戳毫秒())
	// Output:
	// 1700000000123
}

// 从固定时刻读取时间戳微秒。
func ExampleE日期时间型_E取时间戳微秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取时间戳微秒())
	// Output:
	// 1700000000123456
}

// 从固定时刻读取时间戳纳秒。
func ExampleE日期时间型_E取时间戳纳秒() {
	d := datetime.E到时间从时间戳(1700000000123456789)
	fmt.Println(d.E取时间戳纳秒())
	// Output:
	// 1700000000123456789
}

// 选择年、月和日作为输出字段。
func ExampleE日期时间型_E时间到文本() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E时间到文本("Y/m/d"))
	// Output:
	// 2024/02/29
}

// 从闰日向后推一天。
func ExampleE日期时间型_E增减日期() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	fmt.Println(d.E增减日期(0, 0, 1).E时间到文本("Y-m-d"))
	// Output:
	// 2024-03-01
}

// 把当前对象的时刻推后一小时。
func ExampleE日期时间型_E增减时间() {
	d := datetime.E到时间("2024-02-29 15:04:05")
	d.E增减时间(1, 0, 0)
	fmt.Println(d.E时间到文本("H:i:s"))
	// Output:
	// 16:04:05
}

// 判断第一个时刻是否晚于第二个时刻。
func ExampleE日期时间型_E大于() {
	较早 := datetime.E到时间("2024-02-29")
	较晚 := datetime.E到时间("2024-03-01")
	fmt.Println(较早.E大于(较晚))
	// Output:
	// false
}

// 判断第一个时刻是否早于第二个时刻。
func ExampleE日期时间型_E小于() {
	较早 := datetime.E到时间("2024-02-29")
	较晚 := datetime.E到时间("2024-03-01")
	fmt.Println(较早.E小于(较晚))
	// Output:
	// true
}

// 判断第一个时刻是否等于第二个时刻。
func ExampleE日期时间型_E等于() {
	较早 := datetime.E到时间("2024-02-29")
	较晚 := datetime.E到时间("2024-03-01")
	fmt.Println(较早.E等于(较晚))
	// Output:
	// false
}

// 将两年前的时间显示为相对描述。
func ExampleE日期时间型_E到友好时间() {
	d := datetime.E取现行时间().E增减日期(-2, 0, 0)
	fmt.Println(d.E到友好时间())
	// Output:
	// 很久以前
}
