package utf8scan

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test编码校验属性 逐个解码，核对跨段的码点数、损坏字节数和 UTF-8 合法性。
func Test编码校验属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		want := utf8.RuneCountInString(s)
		bad := (len(string([]rune(s))) - len(s)) / 2
		核对整块计数(t, s, bad)
		testcheck.RequireEqualf(t, InvalidBytes(s), bad, "长度 %d 的损坏字节数", len(s))
		if n, wrong := CountAndErrors(s); n != want || wrong != bad {
			t.Fatalf("%d 字节，码点 %d，损坏 %d，期望 %d、%d", len(s), n, wrong, want, bad)
		}
		testcheck.RequireEqualf(t, Count(s), want, "长度 %d 的码点数", len(s))
		data := []byte(s)
		if valid := utf8.ValidString(s); ValidString(s) != valid || Valid(data) != valid || string(data) != s {
			t.Fatalf("%d 字节，期望合法性 %t 且输入不变", len(s), valid)
		}
	}
	testcheck.Requiref(t, Valid(nil), "空字节切片应为合法 UTF-8")
	for _, n := range []int{255, 256, 257} {
		check(strings.Repeat("a", n))
		check(strings.Repeat("a", n-1) + "\xff")
	}
	for _, v := range []string{"", "\xc2", "\xc0\x80", "\xc1\xbf", "\xff\xfe", "\x80\x80\x80", "U+FFFD�", "🌱", "\xed\xa0\x80", "\xf4\x90\x80\x80"} {
		check(v)
		for _, n := range []int{256, 320, 4032, 4096, 4099, 5120, 8192} {
			for i := -4; i <= 4; i++ {
				check("\xff" + strings.Repeat("A", n+i-1) + v + "🍀�\x80")
			}
		}
	}
	for _, n := range []int{63, 64, 65, 126, 128, 160} {
		check(strings.Repeat("🌱", n*16) + "END")
	}
	check(strings.Repeat("中文", 2))
	check(strings.Repeat("中文", 22) + "🌱")
	check(strings.Repeat("A", 66))
	check(strings.Repeat("A", 67))
	check(strings.Repeat("A", 256) + "END")
	check(strings.Repeat("A", 256) + "🌱" + strings.Repeat("B", 63))
	check(strings.Repeat("A", 63) + "🌱")
	check(strings.Repeat("A", 318) + "\U0010ffff")
	check(strings.Repeat("A", 319) + "\U0010ffff")
	check(strings.Repeat("A", (1<<20)-1) + "🌱\xff" + strings.Repeat("B", 59) + "�\x80")
	for _, s := range []string{strings.Repeat("\xff", 8192), strings.Repeat("甲", 3400) + "\x80\xff", "\xff" + strings.Repeat("a", 254) + "🌱", strings.Repeat("A", (1<<20)-1) + "🌱\x80"} {
		check(s)
	}
}

// TestValid 核对跨界续字节不会掩盖前面的损坏字节，且输入可原样复用。
func TestValid(t *testing.T) {
	const second = 256
	const third = second + 4096
	const fourth = third + 65536
	for _, tc := range []struct{ start, n, tail int }{
		{0, 256, 3},
		{0, 1 << 20, 256 + 3},
		{0, 256, 256 + 3},
		{second, third, 3},
		{third, fourth, 3},
		{fourth, fourth + 1<<20, 256 + 3},
	} {
		for spill := 0; spill <= 3; spill++ {
			data := []byte(strings.Repeat("a", tc.n+tc.tail))
			copy(data[tc.n-4+spill:], "🌱")
			for bad := 0; bad <= 4; bad++ {
				if bad > 0 {
					data[tc.start+bad-1] = 0xff
				}
				before := string(data)
				if got := ValidString(before); got != (bad == 0) {
					t.Fatalf("边界 %d，跨界 %d，前置损坏 %d，字符串合法性 %t，期望 %t", tc.n, spill, bad, got, bad == 0)
				}
				if got := Valid(data); got != (bad == 0) || string(data) != before {
					t.Fatalf("边界 %d，跨界 %d，前置损坏 %d，合法性 %t，期望 %t 且输入不变", tc.n, spill, bad, got, bad == 0)
				}
			}
		}
	}
}

// 核对整块计数 用标准库按首字节归属分别统计续字节和合法起点，在所有平台核对跨批计数。
func 核对整块计数(t *testing.T, s string, wantBad int) {
	t.Helper()
	offset := 0
	count, bad := 截取计数(s, func(part string, n int) uint64 {
		if n <= 0 || n%64 != 0 || n > 1<<20 || n+3 > len(part) || part != s[offset:] {
			t.Fatalf("%d 字节，偏移 %d，余下 %d 字节，批长 %d 不合法", len(s), offset, len(part), n)
		}
		offset += n
		var extra, valid uint64
		for i := 0; i < n; {
			r, width := utf8.DecodeRuneInString(part[i:])
			extra += uint64(width - 1)
			if r != utf8.RuneError || width != 1 {
				valid++
			}
			i += width
		}
		pair := valid<<32 | extra
		if 续字节数 != nil {
			if got := 续字节数(part, n); got != extra {
				t.Fatalf("%d 字节，续字节 %d，期望 %d", n, got, extra)
			}
			if got := 起点及续字节数(part, n); got != pair {
				t.Fatalf("%d 字节，续字节 %d，合法起点 %d，期望 %d、%d", n, uint32(got), got>>32, extra, valid)
			}
		}
		return pair
	})
	if len(s)-offset >= 67 {
		t.Fatalf("%d 字节，已处理 %d 字节，仍有整块未处理", len(s), offset)
	}
	if want := utf8.RuneCountInString(s); count != want || bad != wantBad {
		t.Fatalf("%d 字节，码点 %d，损坏 %d，期望 %d、%d", len(s), count, bad, want, wantBad)
	}
}

// TestIndexByte 核对短串、空串、分块边界和预筛范围外的首个匹配。
func TestIndexByte(t *testing.T) {
	for _, n := range []int{0, 1, 63, 64, 255, 256, 1023, 1024, 1<<20 - 1, 1 << 20, 1<<20 + 7} {
		prefix := strings.Repeat("a", n)
		for _, s := range []string{prefix, prefix + "xx", "x" + prefix} {
			if got, want := IndexByte(s, 'x'), strings.IndexByte(s, 'x'); got != want {
				t.Fatalf("前缀 %d 字节，首次命中 %d，期望 %d", n, got, want)
			}
		}
	}
}

// TestAvailable 核对当前构建中向量计数和查找的启用状态。
func TestAvailable(t *testing.T) {
	if ok := Available(); ok != (续字节数 != nil) || ok != (起点及续字节数 != nil) || ok != (跳过整块 != nil) {
		t.Fatalf("向量计数可用性 %t 与所选实现不符", ok)
	}
}
