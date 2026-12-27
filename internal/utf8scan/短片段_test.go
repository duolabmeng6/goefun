package utf8scan

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

// Test短片段属性 逐码点生成字节位置和损坏计数的前缀表，核对不同切口及两侧不完整的码点。
func Test短片段属性(t *testing.T) {
	for _, unit := range []string{"a", "西湖", "🌱", "Go\xff\xe1\x80X", "�\x80\xed\xa0\x80", "\xf4\x8f\xbf\xbf中🌱éa", "\xff", "é👨‍👩‍👧"} {
		raw := strings.Repeat(unit, 1+148/len(unit))
		for length := 0; length <= 132; length++ {
			off := length % min(len(unit), 12)
			s := raw[off : off+length]
			pos, broken := []int{0}, []int{0}
			for i, bad := 0, 0; i < length; {
				r, n := utf8.DecodeRuneInString(s[i:])
				if r == utf8.RuneError && n == 1 {
					bad++
				}
				i += n
				pos, broken = append(pos, i), append(broken, bad)
			}
			size := len(pos) - 1
			for n := 1; n <= 15; n++ {
				i, bad, ok := SuffixBounds(s, int64(n))
				first := max(0, size-n)
				if ok && (i != pos[first] || bad != broken[size]-broken[first]) || !ok && 短块掩码 != nil && length >= 16 {
					t.Fatalf("尾部 %d，输入 %x，得到 (%d,%d,%v)，期望 (%d,%d)", n, s, i, bad, ok, pos[first], broken[size]-broken[first])
				}
			}
			for first := 0; first < 63; first++ {
				for last := first + 1; last <= 63; last++ {
					i, j, bad, ok := PrefixBounds(s, int64(first), int64(last-first))
					a, b := min(first, size), min(last, size)
					if ok && (i != pos[a] || j != pos[b] || bad != broken[b]-broken[a]) || !ok && 短块掩码 != nil && length >= 16 && (length <= 64 || pos[b] <= 61) {
						t.Fatalf("范围 [%d,%d)，输入 %x，得到 (%d,%d,%d,%v)，期望 (%d,%d,%d)", first, last, s, i, j, bad, ok, pos[a], pos[b], broken[b]-broken[a])
					}
				}
			}
		}
	}
	s := strings.Repeat("0", 80)
	for _, v := range [][2]int64{{-1, 2}, {0, 0}, {61, 3}, {math.MaxInt64, 1}, {0, math.MaxInt64}, {math.MaxInt64, math.MaxInt64}} {
		if _, _, _, ok := PrefixBounds(s, v[0], v[1]); ok {
			t.Fatalf("不应接受起点及数目 %v", v)
		}
	}
	for _, n := range []int64{-1, 0, 16, math.MaxInt64} {
		if _, _, ok := SuffixBounds(s, n); ok {
			t.Fatalf("不应接受长度 %d", n)
		}
	}
}

// Test常用三字节对 改写低六字节中任意连续两个字节。高两字节不影响结论。
func Test常用三字节对(t *testing.T) {
	for i := 0; i < 7; i++ {
		data := []byte("西湖12")
		for pair := 0; pair < 1<<16; pair++ {
			binary.LittleEndian.PutUint16(data[i:], uint16(pair))
			want := true
			for _, off := range []int{0, 3} {
				_, n := utf8.DecodeRune(data[off : off+3])
				want = want && n == 3 && data[off] >= 0xe4 && data[off] <= 0xeb
			}
			if got := CommonPair(binary.LittleEndian.Uint64(data)); got != want {
				t.Fatalf("低六字节 %x，得到 %t，期望 %t", data, got, want)
			}
		}
	}
}

// Test大段通用计数属性 在有向量指令的机器上也直接验证通用实现，覆盖整组汉字、非对齐混排和截断尾部。
func Test大段通用计数属性(t *testing.T) {
	for _, unit := range []string{"山河湖海天地玄黄", "中文\xc0\x80🌿\xffGo", "aé\xf4\x90\x80\x80中\x80\xed\xa0\x80\xc2"} {
		s := strings.Repeat(unit, 40)
		for i := 0; i < 32; i++ {
			for n := 128; n <= 270; n++ {
				part := s[i : i+n]
				if got, want := 大段计数(part), utf8.RuneCountInString(part); got != want {
					t.Fatalf("偏移 %d 长度 %d，通用计数 %d，期望 %d", i, n, got, want)
				}
			}
		}
	}
}
