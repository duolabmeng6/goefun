package jsonconv_test

import (
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v3/ginhelper/jsonconv"
)

// Test首字符属性 穷举所有 Unicode 标量，首字符宽度与映射后的宽度都不得影响剩余字节。
func Test首字符属性(t *testing.T) {
	const suffix = "A_中\x00😀"
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		s := string(r) + suffix
		if got := jsonconv.Ucfirst(s); got != string(unicode.ToUpper(r))+suffix {
			t.Fatalf("大写 %U 得到 %q", r, got)
		}
		if got := jsonconv.Lcfirst(s); got != string(unicode.ToLower(r))+suffix {
			t.Fatalf("小写 %U 得到 %q", r, got)
		}
	}
}
