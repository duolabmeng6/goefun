//go:build linux && amd64 && !purego && !asan && !msan

package utf8scan

import (
	"encoding/binary"
	"testing"
	"unicode/utf8"
)

// Test短块掩码属性 枚举前两个字节，交替改变第三、四字节的合法性及序列距窗口边缘的距离。
func Test短块掩码属性(t *testing.T) {
	enabled := vectorWidth() == 64 && shortCPU()
	if (短块掩码 != nil) != enabled || (选取起点 != nil) != enabled {
		t.Fatal("短片段指令分派不符")
	}
	if !enabled {
		return
	}
	var data [64]byte
	for i := range data {
		data[i] = byte(i * 29)
	}
	check := func(s string) {
		var starts, bad uint64
		for i := 0; i < len(s); {
			r, n := utf8.DecodeRuneInString(s[i:])
			starts |= 1 << i
			if n == 1 && r == utf8.RuneError {
				bad |= 1 << i
			}
			i += n
		}
		if a, b := shortMasks(s); a != starts || b != bad {
			t.Fatalf("输入 %x，得到 %064b/%064b，期望 %064b/%064b", s, a, b, starts, bad)
		}
	}
	for n := 0; n <= len(data); n++ {
		check(string(data[:n]))
	}
	for pair := 0; pair < 1<<16; pair++ {
		i := pair % 61
		binary.BigEndian.PutUint16(data[i:], uint16(pair))
		for _, tail := range []uint16{0x7f80, 0x8080, 0xbfbf, 0xbfc0} {
			binary.BigEndian.PutUint16(data[i+2:], tail)
			check(string(data[:i+4]))
		}
		check(string(data[:i+1]))
		check(string(data[:i+2]))
		check(string(data[:i+3]))
	}
}
