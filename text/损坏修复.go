package text

import (
	"math/bits"
	"strings"
)

// 修复布局 记录四个输入字节中要保留的原值和替代字符的输出位置。
type 修复布局 struct {
	body   [16]byte
	slot   [4]uint8
	length uint8
}

// 四个字节的损坏位置共有 16 种组合。每组结果至多 12 字节。
// 坏字节原值写入偏移 12，始终在有效输出之外，下一组会覆盖该位置。
var 修复表 = func() (t [16]修复布局) {
	for mask := range t {
		row := &t[mask]
		for j := range 4 {
			if mask>>j&1 != 0 {
				row.slot[j] = 12
				copy(row.body[row.length:], "\ufffd")
				row.length += 3
			} else {
				row.slot[j] = byte(row.length)
				row.length++
			}
		}
	}
	return
}()

// 修复块空间 每组固定写 16 字节，只前进 4 至 12 字节。末组预留 4 字节余量。
const 修复块空间 = 64*3 + 4

// 转写损坏块 按 mask 修复 64 字节中的前 n 个字节，返回损坏字节数。mask 在第 n 位及以后必须为零。
func 转写损坏块(out *strings.Builder, s string, n int, mask uint64) int {
	var buf [修复块空间]byte
	broken := bits.OnesCount64(mask)
	填充修复块(buf[:], s, mask)
	out.Write(buf[:n+2*broken])
	return broken
}

// 填充修复块 按掩码修复 64 个字节。调用方提供至少 196 字节的缓冲区，
// 只取切口长度加两倍损坏数的输出，切口之后的未标记字节留给下一轮。
func 填充修复块(buf []byte, s string, mask uint64) {
	pos := 0
	for j := 0; j < 64; j += 4 {
		row := &修复表[mask&15]
		dst := buf[pos : pos+16]
		copy(dst, row.body[:])
		part := s[j : j+4]
		dst[row.slot[0]&15] = part[0]
		dst[row.slot[1]&15] = part[1]
		dst[row.slot[2]&15] = part[2]
		dst[row.slot[3]&15] = part[3]
		pos += int(row.length)
		mask >>= 4
	}
}
