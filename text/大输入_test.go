//go:build goefun_large

package text_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Test相似比例大输入属性 在两个长度之和跨过 32 位有符号整数上限时核对自相似性。需约 1 GiB 内存。
func Test相似比例大输入属性(t *testing.T) {
	const boundary = 1 << 30
	input := strings.Repeat("x", boundary+2)
	for n := boundary - 2; n <= len(input); n++ {
		p := -1.0
		if got := text.E文本相似文本(input[:n], input[:n], &p); got != n || p != 100 {
			t.Errorf("相同的 %d 字节输入得到 %d 字节、%v%%，期望 %d 字节、100%%", n, got, p, n)
		}
	}
}
