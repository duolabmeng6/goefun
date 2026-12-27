// Package utf8scan 提供 UTF-8 码点计数、编码校验和字节查找。
package utf8scan

import (
	"encoding/binary"
	"math/bits"
	"strings"
	"unicode/utf8"
)

// 三字扫描 仅在 Linux amd64 确认系统和处理器都支持 AVX2 后设置。
var 三字扫描 func(string) int

// 前段计数 先核实重复段，再检查连续三字节码点。输入至少 8 KiB。
// 返回已确认前缀的码点数、损坏字节数和总字节数。
func 前段计数(s string, 窗口 int) (int, int, int) {
	if p, end := 重复前缀(s, 窗口, 续字节数 != nil); p != 0 {
		count, bad := 截取计数(s[:p], 起点及续字节数)
		times := end / p
		return times * count, times * bad, end
	}
	if 三字扫描 == nil || s[0]&0xf0 != 0xe0 || s[3]&0xf0 != 0xe0 {
		return 0, 0, 0
	}
	// 每次至多检查 8,192 个完整的 96 字节组，限制一次汇编调用的执行时间。
	const limit = 8192 * 96
	pos := 0
	for {
		n := min(len(s)-pos, limit)
		scanned := 三字扫描(s[pos : pos+n])
		pos += scanned
		if scanned < limit || pos == len(s) {
			return pos / 3, 0, pos
		}
	}
}

// RepeatPrefix 在长文本中查找可独立解码的连续重复前缀。返回每段的字节数和整个前缀的字节数。
// 未确认时均为零。探测范围有限，跳过的输入应继续按常规路径解码。
func RepeatPrefix(s string) (int, int) {
	if len(s) < 8192 {
		return 0, 0
	}
	return 重复前缀(s, 2048, false)
}

// 重复前缀 只接受已逐字节核实的前缀。调用处已检查长度至少为 8 KiB。
func 重复前缀(s string, 窗口 int, 跳过ASCII bool) (int, int) {
	// 首 32 字节只用于猜测周期。每段都以非续字节开头，各段不会拼成新的合法码点。
	p := strings.Index(s[1:窗口], s[:32]) + 1
	if p == 0 || !utf8.RuneStart(s[0]) {
		return 0, 0
	}
	// 有向量计数时，整段 ASCII 可以直接成批计数，比逐块核对相同字节快。
	if 跳过ASCII && utf8.RuneCountInString(s[:p]) == p && utf8.ValidString(s[:p]) {
		return 0, 0
	}
	end := len(s) / p * p
	pos := p
	block := 8192 / p * p
	for pos < end {
		next := end
		if next-pos > block {
			next = pos + block
		}
		if s[pos:next] != s[pos-p:next-p] {
			break
		}
		pos = next
	}
	// 未核实的尾部若以续字节开头，保留最后一整段与尾部一起处理。
	if pos < len(s) && !utf8.RuneStart(s[pos]) {
		pos -= p
	}
	if pos <= p {
		return 0, 0
	}
	return p, pos
}

// 无向量实现或 CPU 不支持时保留 nil。只在包初始化阶段选择实现。
var 续字节数, 起点及续字节数 func(s string, n int) uint64
var 跳过整块 func(s string, mark byte) int

// 整块长度 对至少 67 字节的输入预留三个后继字节，每批至多 1 MiB，限制单次汇编调用时间。
func 整块长度(length int) int {
	n := (length - 3) &^ 63
	if n > 1<<20 {
		return 1 << 20
	}
	return n
}

// 整块计数 返回整块字节数减去续字节数的差、可选的合法起点数和未处理的尾部。
// 将第一项与尾部单独解码的码点数相加，得到全文码点数。
// 每批结果的低 32 位为续字节数，高 32 位为合法起点数或零。
func 整块计数(s string, bulk func(string, int) uint64) (int, int, string) {
	count, valid := 0, 0
	for len(s) >= 67 {
		n := 整块长度(len(s))
		pair := bulk(s, n)
		// 跨界的续字节在首字节所在批次扣除，下一批或尾部会补回多扣的数量。
		count += n - int(uint32(pair))
		valid += int(pair >> 32)
		s = s[n:]
	}
	return count, valid, s
}

// 截取计数 返回 s 的码点数和损坏字节数。bulk 为 nil 时使用通用路径，否则须同时统计续字节和合法起点。
func 截取计数(s string, bulk func(string, int) uint64) (int, int) {
	count, valid := 0, 0
	if bulk != nil {
		count, valid, s = 整块计数(s, bulk)
		if 短块掩码 != nil && len(s) >= 16 && len(s) <= 64 {
			starts, bad := 短块掩码(s)
			return count + bits.OnesCount64(starts), count - valid + bits.OnesCount64(bad)
		}
	}
	if bulk == nil && len(s) >= 64 {
		ascii := 连续单字节(s)
		s = s[ascii:]
		han := 汉字段(s)
		s = s[han*3:]
		var bad int
		n := 混排码点数(s, &bad)
		return ascii + han + n, bad
	}
	tail, bad := 尾段损坏(s)
	return count + tail, count - valid + bad
}

// 尾段损坏 逐码点核对剩余部分。
func 尾段损坏(s string) (int, int) {
	count, valid := 0, 0
	for i, r := range s {
		count++
		if r != utf8.RuneError || strings.HasPrefix(s[i:], "\ufffd") {
			valid++
		}
	}
	return count, count - valid
}

// Available 报告当前平台是否启用了向量计数。
func Available() bool {
	return 起点及续字节数 != nil
}

// CountAndErrors 返回 s 的码点数和损坏字节数。每个损坏字节计作一个码点。
func CountAndErrors(s string) (int, int) {
	if len(s) >= 8192 {
		// 校验经常针对短于原文的片段，只在前 128 字节探测，限制未命中开销。
		if n, prefixBad, i := 前段计数(s, 128); n > 0 {
			tail, bad := 截取计数(s[i:], 起点及续字节数)
			return n + tail, prefixBad + bad
		}
	}
	return 截取计数(s, 起点及续字节数)
}

// InvalidBytes 返回 s 中无法解码的字节数，合法编码的 U+FFFD 不计入。
func InvalidBytes(s string) int {
	if len(s) >= 256 {
		_, bad := CountAndErrors(s)
		return bad
	}
	if utf8.ValidString(s) {
		return 0
	}
	_, bad := 截取计数(s, nil)
	return bad
}

// Count 返回 s 的码点数，每个损坏字节计作一个码点。
// 对长文本先验证周期或连续三字节前缀，再按剩余长度分块处理。
func Count(s string) int {
	n := 0
	if len(s) >= 8192 {
		prefix, _, i := 前段计数(s, 2048)
		n, s = prefix, s[i:]
	}
	if 续字节数 != nil && len(s) >= 128 {
		// 已扣除跨界续字节，尾段单独计数再加到整块结果上。
		count, _, tail := 整块计数(s, 续字节数)
		n, s = n+count, tail
	} else if len(s) >= 64 {
		i := 连续单字节(s)
		n, s = n+i, s[i:]
		if len(s) >= 128 {
			return n + 大段计数(s)
		}
	}
	if 短块掩码 != nil && len(s) >= 16 && len(s) <= 64 {
		starts, _ := 短块掩码(s)
		return n + bits.OnesCount64(starts)
	}
	if len(s) >= 8 && s[0] >= 0xe0 {
		return n + 连续码点数(s)
	}
	return n + utf8.RuneCountInString(s)
}

// 连续单字节 跳过连续的完整 64 字节 ASCII 块。
func 连续单字节(s string) int {
	i := 0
	for len(s)-i >= 64 {
		b := []byte(s[i : i+64])
		a := binary.LittleEndian.Uint64(b) | binary.LittleEndian.Uint64(b[8:]) |
			binary.LittleEndian.Uint64(b[16:]) | binary.LittleEndian.Uint64(b[24:])
		d := binary.LittleEndian.Uint64(b[32:]) | binary.LittleEndian.Uint64(b[40:]) |
			binary.LittleEndian.Uint64(b[48:]) | binary.LittleEndian.Uint64(b[56:])
		if (a|d)&0x8080808080808080 != 0 {
			break
		}
		i += 64
	}
	return i
}

// 汉字对 每个小端字只检查低六字节。两个首字节 E4..EB 分别减四后都应落在 E0..E7。
func 汉字对(w uint64) uint64 {
	return ((w - 0x04000004) & 0xc0c0f8c0c0f8) ^ 0x8080e08080e0
}

// 连续码点数 在码点边界按小端字读取。每轮只跳过已验证的完整序列。
// 非法、过短或需要额外范围检查的序列交给标准库，保留逐字节替换语义。
func 连续码点数(s string) int {
	n := 0
	for len(s) >= 8 {
		w := binary.LittleEndian.Uint64([]byte(s[:8]))
		switch {
		// 两个连续的三字节码点。排除可能过长的 E0 和可能编码代理项的 ED。
		case w&0xc0c0f0c0c0f0 == 0x8080e08080e0 &&
			byte(w) != 0xe0 && byte(w) != 0xed && byte(w>>24) != 0xe0 && byte(w>>24) != 0xed:
			n += 2
			s = s[6:]
		case byte(w) < utf8.RuneSelf:
			length := bits.TrailingZeros64(w&0x8080808080808080) / 8
			n += length
			s = s[length:]
		// F0 的第一个续字节必须在 90 到 BF 之间，不能是 80 到 8F。
		case w&0xc0c0c0ff == 0x808080f0 && w&0x3000 != 0:
			n++
			s = s[4:]
		default:
			return n + utf8.RuneCountInString(s)
		}
	}
	return n + utf8.RuneCountInString(s)
}

// 大段计数 连续的常见汉字每次取八个，按字并行核对。四次读取重叠的字节不参与比较。
func 大段计数(s string) int {
	n := 汉字段(s)
	return n + 混排码点数(s[3*n:], 只计数{})
}

// 汉字段 统计开头的完整八字组。
func 汉字段(s string) int {
	n := 0
	for len(s) >= 26 {
		b := []byte(s[:26])
		if 汉字对(binary.LittleEndian.Uint64(b))|汉字对(binary.LittleEndian.Uint64(b[6:]))|
			汉字对(binary.LittleEndian.Uint64(b[12:]))|汉字对(binary.LittleEndian.Uint64(b[18:])) != 0 {
			break
		}
		n += 8
		s = s[24:]
	}
	return n
}

// 达到 在每个字节的低七位加上偏置。最高位为一表示低七位不小于阈值的低七位。
// 仅在首位为一的字节上使用，阈值不低于 0x80，字节间不会进位。
func 达到(x uint64, target byte) uint64 {
	return (x & 0x7f7f7f7f7f7f7f7f) + uint64(256-int(target))*0x0101010101010101
}

// 只计数 让编译器在仅求长度时省去合法起点统计。
type 只计数 struct{}

// 混排码点数 每次评估八个起点，再看三个字节判定末尾的非 ASCII 序列是否完整。
// 传入非空整数指针时，同时写入损坏字节数。传入损坏输出时，s 必须恰好为 67 字节，
// 只输出前 64 个位置的损坏掩码，返回零。三种调用共用同一套合法性检查。
func 混排码点数[T 只计数 | *int | 损坏输出](s string, mode T) int {
	out, check := any(mode).(*int)
	mask, mark := any(mode).(损坏输出)
	var good uint64
	const high = uint64(0x8080808080808080)
	n, valid := len(s), 0
	for len(s) >= 11 {
		b := []byte(s[:11])
		x := binary.LittleEndian.Uint64(b)
		if mark {
			// 标出本组 ASCII，前面各组已标记的合法续字节继续保留。
			good |= 取高位(^x) << (67 - len(s))
		}
		// lead、t 和 f 分别标记前缀 11、111 和 1111。续字节与 ASCII 都不会开始多字节序列。
		lead := x & (x << 1) & high
		if lead == 0 {
			if check {
				valid += 8 - bits.OnesCount64(x&high)
			}
			s = s[8:]
			continue
		}
		a := binary.LittleEndian.Uint64(b[1:])
		c := binary.LittleEndian.Uint64(b[2:])
		c1, c2 := a&^(a<<1), c&^(c<<1)
		// 所有首字节都在 E1..EC 内时，检查两个续字节就足够。
		var total uint64
		if lead&^(达到(x, 0xe1)^达到(x, 0xed)) == 0 {
			total = (lead & c1 & c2) >> 6
		} else {
			d := binary.LittleEndian.Uint64(b[3:])
			c3 := d &^ (d << 1)
			t := lead & (x << 2)
			f := t & (x << 3)
			// 排除过长编码、代理项和 Unicode 上界之外的序列。
			two := lead &^ t & c1 & 达到(x, 0xc2)
			three := t &^ f & c1 & c2 & (达到(x, 0xe1) | (a << 2))
			three &^= (达到(x, 0xed) &^ 达到(x, 0xee)) & (a << 2)
			large := a<<2 | a<<3
			four := f & c1 & c2 & c3 & (达到(x, 0xf1) | large) &^ 达到(x, 0xf5)
			four &^= 达到(x, 0xf4) & large
			// 续字节数 1、2、3 的低位来自双字节和四字节起点，高位来自三字节和四字节起点。
			total = ((two | four) >> 7) | ((three | four) >> 6)
		}
		if mark {
			// 续字节数的低位和高位分别压成八位。多字节码点至少占两个位置，
			// 高位代表至少三个位置，两位兼有则占四个位置。见 P136。
			lo, hi := 取高位(total<<7), 取高位(total<<6)
			all := lo | hi
			good |= (all | all<<1 | hi<<2 | (lo&hi)<<3) << (67 - len(s))
			s = s[8:]
			continue
		}

		if check {
			// ASCII 和带续字节的合法起点各计一次，孤立续字节不计。见 P114。
			starts := ^x&high | (total<<7|total<<6)&high
			valid += bits.OnesCount64(starts)
		}
		// 各列扣掉 0 到 3 个续字节，合计不超过 24。跨块续字节不能再成为起点。见 P25、P26。
		n -= int((total * 0x0101010101010101) >> 56)
		s = s[8:]
	}

	if mark {
		*mask.bits = ^good
		return 0
	}
	if !check {
		return n - len(s) + utf8.RuneCountInString(s)
	}
	// 整块末尾伸入尾段的续字节已被扣过，必须合并两部分后才得到实际损坏数。
	count, bad := 尾段损坏(s)
	n = n - len(s) + count
	*out = n - valid - (count - bad)
	return n
}

// IndexByte 返回 mark 在 s 中首次出现的字节偏移，从 0 开始，未找到返回 -1。
func IndexByte(s string, mark byte) int {
	if 跳过整块 == nil || len(s) < 1024 {
		return strings.IndexByte(s, mark)
	}
	// 附近的命中用标准库直接处理。远端只预筛前 1 MiB，然后精确查找剩余范围。
	if i := strings.IndexByte(s[:64], mark); i >= 0 {
		return i
	}
	limit := len(s)
	if limit > 1<<20 {
		limit = 1 << 20
	}
	offset := 跳过整块(s[:limit], mark)
	if i := strings.IndexByte(s[offset:], mark); i >= 0 {
		return offset + i
	}
	return -1
}
