//go:build linux && amd64 && !purego && !asan && !msan

package utf8scan

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

// Test向量查表属性 即使本机没有相应指令，也核对表项和标准库定义。逐个首字节检查完整的次字节范围。
func Test向量查表属性(t *testing.T) {
	width := vectorWidth()
	if width != 0 && width != 32 && width != 64 {
		t.Fatalf("向量宽度 %d，期望 0、32 或 64", width)
	}
	enabled := width != 0
	if enabled != (续字节数 != nil) || enabled != (起点及续字节数 != nil) {
		t.Fatalf("向量宽度 %d，续字节计数启用 %t，起点及续字节计数启用 %t", width, 续字节数 != nil, 起点及续字节数 != nil)
	}
	for i, min := range secondMin {
		span := secondSpan[i]
		for j := 0; j < 256; j++ {
			_, width := utf8.DecodeRune([]byte{byte(0xc0 + i), byte(j), 0x80, 0x80})
			n := 0
			if (byte(j)-min)&0xfc <= span {
				n = int(span & 3)
			}
			if n != width-1 {
				t.Fatalf("前两个字节 %02x %02x，扣除 %d，期望 %d", 0xc0+i, j, n, width-1)
			}
		}
	}
}

// Test标记位置属性 在每种对齐下，预筛选后的前缀均不能包含被查找的字节。
func Test标记位置属性(t *testing.T) {
	if width := vectorWidth(); (width == 32 || width == 64) != (跳过整块 != nil) {
		t.Fatalf("向量宽度 %d，整块查找启用 %t", width, 跳过整块 != nil)
	}
	if 跳过整块 == nil {
		return
	}
	for i := 0; i < 256; i++ {
		mark := byte(i)
		data := bytes.Repeat([]byte{mark ^ 1}, 64+1300)
		s := string(data)
		for off := 0; off < 64; off++ {
			v := s[off : off+1300]
			if got := 跳过整块(v, mark); got < 1045 || got > 1300 {
				t.Fatalf("没有命中，跳过 %d", got)
			}
		}
		for _, position := range []int{0, 1, 63, 64, 65, 254, 255, 256, 257, 318, 319, 320, 321, 511, 512, 513, 1023, 1024, 1299} {
			index := position + 63
			data[index] = mark
			s = string(data)
			data[index] = mark ^ 1
			for off := 0; off < 64; off++ {
				v := s[off : off+1300]
				got := 跳过整块(v, mark)
				if got < 0 || got > len(v) || strings.IndexByte(v[:got], mark) >= 0 {
					t.Fatalf("标记 %d 起点 %d，位置 %d 跳过 %d", mark, off, index-off, got)
				}
			}
		}
	}
}

// Test向量计数边界属性 将所有首字节与次字节组合放到块边界，在支持 AVX-512 的机器上也直接核对 AVX2。
func Test向量计数边界属性(t *testing.T) {
	width := vectorWidth()
	if width == 0 {
		return
	}
	check := func(s string, data []byte, n int) {
		var extra, valid uint64
		for i := 0; i < n; {
			r, w := utf8.DecodeRuneInString(s[i:])
			if r != utf8.RuneError || w > 1 {
				valid++
				extra += uint64(w - 1)
			}
			i += w
		}
		want := valid<<32 | extra
		if got := bulkCount256(s, n); got != extra {
			t.Fatalf("AVX2 续字节数为 %d，期望 %d，批长 %d，末尾 %x", got, extra, n, s[n-4:n+3])
		}
		if got := bulk256(s, n); got != want {
			t.Fatalf("AVX2 合并计数为 %x，期望 %x，批长 %d，末尾 %x", got, want, n, s[n-4:n+3])
		}
		if got := bulk256Bytes(data, n); got != want {
			t.Fatalf("AVX2 字节集合并计数为 %x，期望 %x，批长 %d，末尾 %x", got, want, n, s[n-4:n+3])
		}
		if width == 64 && (bulkCount(s, n) != extra || bulkPair(s, n) != want) {
			t.Fatalf("AVX-512 计数不符，批长 %d，末尾 %x", n, s[n-4:n+3])
		}
		if width == 64 && bulkPairBytes(data, n) != want {
			t.Fatalf("AVX-512 字节集合并计数不符，批长 %d，末尾 %x", n, s[n-4:n+3])
		}
	}
	for _, part := range []string{"A", "🌱", "中文123😀", "x\x80\xc2", "a\xff"} {
		s := strings.Repeat(part, (1<<20)/len(part)+5)
		data := []byte(s)
		for _, n := range []int{64, 128, 256, 2496, 2560, 2624, 4096, 5120, 1 << 20} {
			check(s, data, n)
		}
	}
	for spill := 1; spill <= 3; spill++ {
		v := bytes.Repeat([]byte("a"), 259)
		copy(v[252+spill:], "🌱")
		for bad := 0; bad <= spill; bad++ {
			if bad > 0 {
				v[bad-1] = 0xff
			}
			n, ok := 校验整块(v)
			if ok != (bad == 0) || ok && !utf8.Valid(v[:n]) {
				t.Fatalf("跨界 %d 字节，损坏 %d 字节，前缀 %d，校验 %t", spill, bad, n, ok)
			}
		}
	}
	data := bytes.Repeat([]byte("a"), 67)
	for first := 0; first < 256; first++ {
		for second := 0; second < 256; second++ {
			data[31], data[32] = byte(first), byte(second)
			data[63], data[64] = byte(first), byte(second)
			for _, last := range [][2]byte{{0x80, 0xbf}, {0xbf, 0x7f}, {0xc0, 0x80}, {0x7f, 0xc0}} {
				data[33], data[34] = last[0], last[1]
				data[65], data[66] = last[1], last[0]
				check(string(data), data, 64)
			}
		}
	}
}
