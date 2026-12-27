package utf8scan_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// ExampleRepeatPrefix 展示每段字节数与整个重复前缀的长度。
func ExampleRepeatPrefix() {
	period, end := utf8scan.RepeatPrefix(strings.Repeat("京", 3000))
	fmt.Println(period, end)
	// Output: 3 9000
}

// TestRepeatPrefix 验证可独立解码的重复前缀及检测下限，末尾的续字节若能补齐残缺编码，必须一并留给后续解码。
func TestRepeatPrefix(t *testing.T) {
	const incomplete = "x\xe2\x82"
	longest := "首" + strings.Repeat("a", 2013)
	for _, tc := range []struct {
		name, s     string
		period, end int
	}{
		{"空串", "", 0, 0},
		{"短串", strings.Repeat("A", 8191), 0, 0},
		{"下限", strings.Repeat("A", 8192), 1, 8192},
		{"编码完整", strings.Repeat("京", 3000), 3, 9000},
		{"编码残缺", strings.Repeat(incomplete, 4000), 3, 12000},
		{"尾部补齐", strings.Repeat(incomplete, 4000) + "\xac", 3, 11997},
		{"跨段拼合", strings.Repeat("\x80\xc2", 5000), 0, 0},
		{"只有开头相同", strings.Repeat("A", 60) + strings.Repeat("B", 9000), 0, 0},
		{"最长候选", strings.Repeat(longest, 5), 2016, 10080},
		{"超出窗口", strings.Repeat(longest+"!", 5), 0, 0},
	} {
		if p, end := utf8scan.RepeatPrefix(tc.s); p != tc.period || end != tc.end {
			t.Fatalf("%s 得到 %d/%d，期望 %d/%d", tc.name, p, end, tc.period, tc.end)
		}
	}
}
