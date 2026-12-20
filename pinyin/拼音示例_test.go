package pinyin_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/pinyin"
)

// 查看“中”的两个带声调读音。
func ExampleE拼音处理类_E取所有发音() {
	处理器 := pinyin.E拼音处理类{}
	fmt.Println(处理器.E取所有发音("中", true))
	// Output:
	// [zhōng zhòng]
}

// 为每个汉字选择一个不带声调的读音。
func ExampleE取拼音() {
	fmt.Println(pinyin.E取拼音("中国", false, false))
	// Output:
	// [[zhong] [guo]]
}

// 取两个汉字的拼音首字母。
func ExampleE取首拼() {
	fmt.Println(pinyin.E取首拼("中国", false))
	// Output:
	// [[z] [g]]
}
