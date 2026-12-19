//go:build linux && amd64 && !purego && !asan && !msan

package text

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

// Test向量查表属性 即使本机没有相应指令，也核对表项和标准库定义。逐个首字节检查完整的次字节范围。
func Test向量查表属性(t *testing.T) {
	if simdOK() != (续字节数 != nil) {
		t.Fatal("计数实现与 CPU 能力不一致")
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
	if 跳过整块 == nil {
		if simdOK() {
			t.Fatal("处理器支持查找指令但未启用")
		}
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
