package text

import (
	"encoding/binary"
	"math/bits"
	"strings"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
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
func 逆序整块[T string | []byte](out *strings.Builder, s T) int {
	const high = 0x8080808080808080
	var buf [512]byte
	pos, end := 0, len(s)
	for end >= 8 {
		if pos > len(buf)-32 {
			out.Write(buf[:pos])
			pos = 0
		}
		dst := buf[pos : pos+32]
		w := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
		if w&high == 0 {
			binary.BigEndian.PutUint64(dst, w)
			pos += 8
			end -= 8
			// 再确认第二组的八字节，连续的两组都为 ASCII 时才尝试追加十六字节。
			if end < 8 {
				continue
			}
			prev := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
			if prev&high != 0 {
				continue
			}
			binary.BigEndian.PutUint64(dst[8:], prev)
			pos += 8
			end -= 8
			if end >= 16 {
				w1 := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
				w2 := binary.LittleEndian.Uint64([]byte(s[end-16 : end-8]))
				if (w1|w2)&high == 0 {
					binary.BigEndian.PutUint64(dst[16:], w1)
					binary.BigEndian.PutUint64(dst[24:], w2)
					pos += 16
					end -= 16
				}
			}
			continue
		}
		// 每个小端字中偏移 2 与 5 的字节都以 1110 开头，末尾就是两个完整的三字节码点。见 P144。
		const heads = 0x0000f00000f00000
		const triple = 0x0000e00000e00000
		if w&heads == triple {
			binary.LittleEndian.PutUint64(dst, w>>40|(w&0xffffff0000)<<8)
			pos += 6
			end -= 6
			if end >= 8 {
				prev := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
				if prev&heads == triple {
					// 第二次写入覆盖第一次末尾的两个填充字节，实际各推进六字节。
					binary.LittleEndian.PutUint64(dst[6:], prev>>40|(prev&0xffffff0000)<<8)
					pos += 6
					end -= 6
				}
			}
			continue
		}
		// 每个 10xxxxxx 留下一个高位，再把八个高位压到同一字节。参见性质 P106。
		mask := ((w &^ (w << 1)) & high) * 0x0002040810204081 >> 56
		rule := &逆序表[mask]
		v := bits.ReverseBytes64(w)
		// 三组字节对互不重叠。用同一差值异或两端即可交换对应字节。
		d1 := (v ^ (v >> 8)) & rule.swap[0]
		d2 := (v ^ (v >> 16)) & rule.swap[1]
		d3 := (v ^ (v >> 24)) & rule.swap[2]
		v ^= (d1 | d1<<8) | (d2 | d2<<16) | (d3 | d3<<24)
		binary.LittleEndian.PutUint64(dst, v)
		pos += rule.n
		end -= rule.n
	}
	out.Write(buf[:pos])
	return end
}

// 逆序有效 以码点为单位颠倒已经确认合法的 UTF-8 文本。
func 逆序有效[T string | []byte](out *strings.Builder, s T) {
	end := len(s)
	if end >= 8 {
		end = 逆序整块(out, s)
	}
	for end > 0 {
		start := end - 1
		if b := s[start]; b < utf8.RuneSelf {
			out.WriteByte(b)
		} else {
			for !utf8.RuneStart(s[start]) {
				start--
			}
			out.WriteString(string(s[start:end]))
		}
		end = start
	}
}

// 颠倒损坏文本 从末尾按码点边界分块。先正向修复一块，再使用合法文本的逆序规则。
func 颠倒损坏文本(out *strings.Builder, s string) {
	const block = 2048

	var buf [block * 3]byte
	for end := len(s); end > 0; {
		start := 0
		if end > block {
			start = 后移切口(s[:end], end-block)
		}
		if utf8scan.ValidString(s[start:end]) {
			逆序有效(out, s[start:end])
			end = start
			continue
		}
		chunk := s[start:end]
		pos := 0
		for len(chunk) >= 67 {
			n, mask := utf8scan.InvalidPrefix(chunk)
			if n == 0 {
				break
			}
			if mask == 0 {
				pos += copy(buf[pos:], chunk[:n])
			} else {
				// 尚有至少 67 个字节，预留的 201 字节足够容纳 196 字节的临时写入。
				填充修复块(buf[pos:pos+修复块空间], chunk[:64], mask)
				pos += n + 2*bits.OnesCount64(mask)
			}
			chunk = chunk[n:]
		}
		// 尾部按 Go 的逐码点解码规则处理，避免把已经编码的 U+FFFD 误当成坏字节。
		for _, r := range chunk {
			pos += utf8.EncodeRune(buf[pos:], r)
		}
		逆序有效(out, buf[:pos])
		end = start
	}
}

// 少量损坏逆序 将每个码点依次放入缓冲区前端，坏字节各写一个替代字符。
func 少量损坏逆序(out *strings.Builder, s string) {
	const block = 256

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

}
