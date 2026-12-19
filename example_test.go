package goefun_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/etext"
)

// 截取混合中文和英文字母的路线名称。
func Example() {
	路线 := "杭州东 → G1234 → 上海虹桥"
	位置 := etext.E寻找文本(路线, "G", 1, false)
	if 位置 != -1 {
		fmt.Println(etext.E取文本中间(路线, int64(位置-1), 5))
	}
	// Output: G1234
}
