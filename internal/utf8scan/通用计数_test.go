package utf8scan

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// 核对通用计数 每次只解码一个码点，区分合法编码的替代字符和单个损坏字节。
func 核对通用计数(t *testing.T, s string) {
	t.Helper()
	count, bad := 0, 0
	for rest := s; rest != ""; {
		r, n := utf8.DecodeRuneInString(rest)
		if r == utf8.RuneError && n == 1 {
			bad++
		}
		count++
		rest = rest[n:]
	}
	if got := Count(s); got != count {
		t.Fatalf("输入 %d 字节，单独计数得到 %d，期望 %d", len(s), got, count)
	}
	if n, e := 截取计数(s, nil); n != count || e != bad {
		t.Fatalf("通用路径 %d 字节，码点和损坏 %d、%d，期望 %d、%d", len(s), n, e, count, bad)
	}
	if n, e := CountAndErrors(s); n != count || e != bad {
		t.Fatalf("当前平台 %d 字节，码点和损坏 %d、%d，期望 %d、%d", len(s), n, e, count, bad)
	}
	if n := 大段计数(s); n != count || InvalidBytes(s) != bad {
		t.Fatalf("长度或损坏统计不符，%d 字节", len(s))
	}
}

// Test通用双计数属性 在每种对齐和分块边界替换单个字节，覆盖跨块码点、合法替代字符和不合法前缀。
func Test通用双计数属性(t *testing.T) {
	for _, unit := range []string{"人", "b文🌈é🚀汉字", "\xff\xc0\x80�\x80\xf4\x90\x80\x80"} {
		prefix := strings.Repeat("a", 64) + strings.Repeat("中", 8)
		data := []byte(prefix + strings.Repeat(unit, 49))
		for _, base := range []int{62, 85, 96, len(data) - 14} {
			for i := base; i < base+11; i++ {
				orig := data[i]
				for x := 0; x <= 255; x++ {
					data[i] = byte(x)
					核对通用计数(t, string(data))
				}
				data[i] = orig
			}
		}
	}
	for _, unit := range []string{"xyz", "🌈汉�", "\x80\xc2", "\xf0\x9f\xff", strings.Repeat("人", 672)} {
		s := strings.Repeat(unit, 1+33000/len(unit))
		for _, n := range []int{8191, 8192, 8193, 16384, 32768} {
			核对通用计数(t, s[:n]+"😃\x80\xe2\x82")
		}
	}
}

// Fuzz通用双计数 将任意字节串与逐码点解码比较，在有向量加速的平台也执行通用路径。
func Fuzz通用双计数(f *testing.F) {
	for _, seed := range []string{"", "一a�", strings.Repeat("abc中😀", 11), strings.Repeat("A", 67) + "\xc0\x80\xed\xa0\x80\xf4\x90\x80\x80"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) { 核对通用计数(t, s) })
}
