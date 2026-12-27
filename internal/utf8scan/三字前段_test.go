package utf8scan

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// Test三字节扫描属性 穷举各字节的位置及取值，确认只有独立的三字节码点能被跳过。
func Test三字节扫描属性(t *testing.T) {
	if (三字扫描 != nil) != Available() {
		t.Fatal("连续三字节扫描应与向量计数使用相同的系统和 CPU 检查")
	}
	if 三字扫描 == nil {
		return
	}
	const group = 96
	raw := []byte(strings.Repeat("余", 2*group/3))
	for i, old := range raw {
		for v := 0; v < 256; v++ {
			raw[i] = byte(v)
			want := len(raw)
			first := i / 3 * 3
			// E0 及 ED 需要单独约束第二字节，留给通用计数。
			if _, n := utf8.DecodeRune(raw[first:]); n != 3 || raw[first] == 0xe0 || raw[first] == 0xed {
				want = i / group * group
			}
			if got := 三字扫描(string(raw)); got != want {
				t.Fatalf("第 %d 字节为 %02x，跳过 %d 字节，期望 %d", i, v, got, want)
			}
		}
		raw[i] = old
	}
	s := strings.Repeat("林，雨。", 80)
	for offset := 0; offset < 64; offset++ {
		data := strings.Repeat("a", offset) + s
		for n := 0; n <= 3*group+1; n++ {
			if got := 三字扫描(data[offset : offset+n]); got != n/group*group {
				t.Fatalf("偏移 %d，长度 %d，跳过 %d，期望 %d", offset, n, got, n/group*group)
			}
		}
	}
}

// Test连续三字节前段 在整组和多批次边界处插入不同宽度和损坏的序列，独立核对总数和错误数。
func Test连续三字节前段(t *testing.T) {
	const limit = 8192 * 96
	// 开头与其余部分不同，保证周期探测不会跳过第一组。
	s := "起点" + strings.Repeat("甲，乙。", limit/6)
	for _, end := range []int{8190, 8193, limit - 3, limit, limit + 3, 2 * limit} {
		for _, tail := range []string{"", "文", "字节\x80", "a\xf0", "€\xff🌲", "\xe0\xa0\x80\xed\x9f\xbf", "\xe0\x9f\xbf\xed\xa0\x80"} {
			input := s[:end] + tail
			want := end/3 + utf8.RuneCountInString(tail)
			bad := 0
			for rest := tail; len(rest) > 0; {
				r, n := utf8.DecodeRuneInString(rest)
				if r == utf8.RuneError && n == 1 {
					bad++
				}
				rest = rest[n:]
			}
			if got := Count(input); got != want {
				t.Fatalf("前段 %d 末尾 %q，码点 %d，期望 %d", end, tail, got, want)
			}
			if n, b := CountAndErrors(input); n != want || b != bad {
				t.Fatalf("前段 %d 末尾 %q，得到 (%d, %d)，期望 (%d, %d)", end, tail, n, b, want, bad)
			}
		}
	}
}

// Benchmark三字节前段 对比连续汉字、含全角标点的句子和不同位置混入其他编码的计数与校验。
func Benchmark三字节前段(b *testing.B) {
	rng := rand.New(rand.NewSource(908))
	var han, paragraph, latin, log strings.Builder
	for i := 0; i < 98304; i++ {
		c := rune(0x4e00 + rng.Intn(20992))
		han.WriteRune(c)
		switch {
		case i%29 == 0:
			paragraph.WriteRune('。')
		case i%13 == 1:
			paragraph.WriteRune('，')
		default:
			paragraph.WriteRune(c)
		}
		latin.WriteByte('a' + byte(rng.Intn(26)))
		if i%20 == 0 {
			log.WriteString(" ID=4276\n")
		} else {
			log.WriteRune(c)
		}
	}
	h := han.String()
	for _, tc := range []struct{ name, s string }{
		{"汉字", h}, {"标点", paragraph.String()}, {"英文", latin.String()}, {"短句混排", log.String()},
		{"后半混排", h[:len(h)/2] + log.String()}, {"中段损坏", h[:len(h)/2] + "\xff" + h[len(h)/2:]},
	} {
		want, bad := utf8.RuneCountInString(tc.s), 0
		if !utf8.ValidString(tc.s) {
			bad = 1
		}
		b.Run(tc.name, func(b *testing.B) {
			b.SetBytes(int64(len(tc.s)))
			b.ReportAllocs()
			for b.Loop() {
				if n, k := CountAndErrors(tc.s); n != want || k != bad {
					b.Fatalf("得到 (%d, %d)，期望 (%d, %d)", n, k, want, bad)
				}
			}
		})
	}
}
