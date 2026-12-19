package text_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v3/text"
)

// Test字符宽度边界 核对 ASCII 可见范围、空格和 U+FF00 的转换，确认假名和其他符号保持原样。
func Test字符宽度边界(t *testing.T) {
	const unchanged = "ｱアﾡㄱ¢￠甲😀"
	const narrow = "\x1f !A0~\x7f" + unchanged
	const wide = "\x1f　！Ａ０～\x7f" + unchanged
	if got, want := text.E到全角(narrow+"\uff00"), wide+"\uff00"; got != want {
		t.Errorf("全角得到 %q，期望 %q", got, want)
	}
	if got, want := text.E到半角(wide+"\uff00"), narrow+" "; got != want {
		t.Errorf("半角得到 %q，期望 %q", got, want)
	}
}

// Test字符宽度无效UTF8 检查两种转换均逐字节替换无效编码，并照常转换相邻字符。
func Test字符宽度无效UTF8(t *testing.T) {
	const input = "\xffAＡ\xe2\x82"
	if got, want := text.E到全角(input), "\ufffdＡＡ\ufffd\ufffd"; got != want {
		t.Errorf("全角得到 %q，期望 %q", got, want)
	}
	if got, want := text.E到半角(input), "\ufffdAA\ufffd\ufffd"; got != want {
		t.Errorf("半角得到 %q，期望 %q", got, want)
	}
}
