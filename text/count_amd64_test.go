//go:build linux && amd64 && !purego && !asan && !msan

package text

import (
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
