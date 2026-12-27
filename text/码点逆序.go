package text

import (
	"encoding/binary"
	"math/bits"
	"strings"
	"unicode/utf8"
)

// 逆序规则 记录八字节末尾完整码点的总宽度，以及反转字节后需要互换的字节对。
// swap[d-1] 标记距离为 d 的各对中偏移较小的字节。UTF-8 最长四字节，距离最多为三。
type 逆序规则 struct {
	swap [3]uint64
	n    int
}

// 逆序表 的索引为续字节掩码，低位对应原文中靠前的字节。块首不完整的码点留给下一轮。
var 逆序表 = func() (table [256]逆序规则) {
	for mask := range table {
		end := 8
		for start := 7; start >= 0; start-- {
			if mask&(1<<start) != 0 {
				continue
			}
			if end-start > utf8.UTFMax {
				break
			} // 合法文本不会出现此掩码。
			// 原来的 [start,end) 现位于 [8-end,8-start)，把每个码点的内部顺序恢复。
			for i, j := 8-end, 7-start; i < j; i, j = i+1, j-1 {
				table[mask].swap[j-i-1] |= 0xff << (8 * i)
			}
			end = start
		}
		table[mask].n = 8 - end
	}
	return
}()

// 逆序整块 从有效 UTF-8 的末尾取完整码点，返回留给调用方逐个处理的前缀字节数。
func 逆序整块(out *strings.Builder, s string) int {
	const high = 0x8080808080808080
	var buf [256]byte
	pos, end := 0, len(s)
	for end >= 8 {
		if pos > len(buf)-16 {
			out.Write(buf[:pos])
			pos = 0
		}
		dst := buf[pos : pos+16]
		w := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
		if w&high == 0 {
			binary.BigEndian.PutUint64(dst, w)
			pos += 8
			end -= 8
			if end >= 8 {
				prev := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
				if prev&high == 0 {
					binary.BigEndian.PutUint64(dst[8:], prev)
					pos += 8
					end -= 8
				}
			}
			continue
		}
		// 第 2 和第 5 个零基字节均以 1110 开头，末尾就是两个连续的三字节码点。
		if w&0x0000f00000f00000 == 0x0000e00000e00000 {
			binary.LittleEndian.PutUint64(dst, w>>40|(w&0xffffff0000)<<8)
			pos += 6
			end -= 6
			continue
		}
		// 每个 10xxxxxx 留下一个高位，再把八个高位压到同一字节。参见性质 P106。
		mask := ((w &^ (w << 1)) & high) * 0x0002040810204081 >> 56
		rule := &逆序表[mask]
		v := bits.ReverseBytes64(w)
		// 三组字节对互不重叠。用同一差值异或两端即可交换对应字节。
		d := (v ^ (v >> 8)) & rule.swap[0]
		v ^= d | d<<8
		d = (v ^ (v >> 16)) & rule.swap[1]
		v ^= d | d<<16
		d = (v ^ (v >> 24)) & rule.swap[2]
		v ^= d | d<<24
		binary.LittleEndian.PutUint64(dst, v)
		pos += rule.n
		end -= rule.n
	}
	out.Write(buf[:pos])
	return end
}

// 颠倒损坏文本 分块正向解码、反向填入缓冲区。每个坏字节独立替换，最多扩展到三个字节。
func 颠倒损坏文本(s string, bad int) string {
	const block = 1024
	var out strings.Builder
	out.Grow(len(s) + 2*bad)
	var buf [block * 3]byte
	for end := len(s); end > 0; {
		start := 0
		if end > block {
			start = 后移切口(s[:end], end-block)
		}
		pos := len(buf)
		for i := start; i < end; {
			if s[i] < utf8.RuneSelf {
				pos--
				buf[pos] = s[i]
				i++
				continue
			}
			_, width := utf8.DecodeRuneInString(s[i:end])
			if width == 1 {
				pos -= 3
				copy(buf[pos:], "\ufffd")
			} else {
				pos -= width
				copy(buf[pos:], s[i:i+width])
			}
			i += width
		}
		out.Write(buf[pos:])
		end = start
	}
	return out.String()
}
