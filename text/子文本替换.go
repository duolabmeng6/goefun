package text

import (
	"encoding/binary"
	"math/bits"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// 正则折叠替换 处理长变宽模式，维持原有的编译限制和字面量替换规则。
func 正则折叠替换(s, old, next string, start, n int) string {
	part := s[start:]
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(old))
	if err != nil {
		return s
	}
	matches := re.FindAllStringIndex(part, n)
	if len(matches) == 0 {
		return s
	}
	var result strings.Builder
	result.WriteString(s[:start])
	last := 0
	for _, m := range matches {
		result.WriteString(part[last:m[0]])
		result.WriteString(next)
		last = m[1]
	}
	result.WriteString(part[last:])
	return result.String()
}

// 折叠替换 从字节偏移 start 开始按码点数匹配，old 须为非空的有效 UTF-8 字符串。
func 折叠替换(s, old, next string, start, n int) string {
	first, size := utf8.DecodeRuneInString(old)
	// 变宽查找串带固定前缀时，正则引擎可用该前缀跳过长段不匹配的内容。
	if len(s)-start > 512 && first != utf8.RuneError && unicode.SimpleFold(first) == first {
		return 正则折叠替换(s, old, next, start, n)
	}
	width := 1 + utf8.RuneCountInString(old[size:])
	var result strings.Builder
	at, last, count := start, 0, 0
	for end := start; end < len(s); {
		r, size := utf8.DecodeRuneInString(s[end:])
		end += size
		count++
		if count < width {
			continue
		}
		var matched bool
		switch {
		case len(old) == 1:
			// 单字节进入变宽路径的只有 K 和 S。它们各自的小写形式的下一个等价码点是 K 和 ſ。
			lower := first | 32
			matched = r|32 == lower || (r >= utf8.RuneSelf && r == unicode.SimpleFold(lower))
		case width == 1 && first == utf8.RuneError:
			matched = r == first
		default:
			matched = strings.EqualFold(s[at:end], old)
		}
		if !matched {
			if width == 1 {
				at = end
			} else {
				_, step := utf8.DecodeRuneInString(s[at:])
				at += step
			}
			count--
			continue
		}
		if last == 0 && n == 1 {
			return s[:at] + next + s[end:]
		}
		if last == 0 && len(next) >= end-at {
			result.Grow(len(s))
		}
		result.WriteString(s[last:at])
		result.WriteString(next)
		last, at, count = end, end, 0
		if n > 0 {
			n--
			if n == 0 {
				break
			}
		}
	}
	if last == 0 {
		return s
	}
	result.WriteString(s[last:])
	return result.String()
}

// 折叠宽度 判断是否需要比较大小写，以及所有候选是否能按相同字节宽度查找。
// U+FFFD 可匹配任何损坏字节。ASCII 字母中 K 和 S 还分别可以匹配 K 和 ſ。
func 折叠宽度(part, old string) (fold, fixed bool) {
	var kelvin, longS bool
	for _, r := range old {
		if r >= utf8.RuneSelf {
			if r == utf8.RuneError || unicode.SimpleFold(r) != r {
				return true, false
			}
			continue
		}
		if c := r | 32; c >= 'a' && c <= 'z' {
			fold = true
			kelvin = kelvin || c == 'k'
			longS = longS || c == 's'
		}
	}
	// 短文本遇到可能变宽的字母时直接按码点比较，避免额外扫描原文。
	if (kelvin || longS) && len(part) <= 64 && len(old) <= 32 {
		return true, false
	}
	return fold, !(kelvin && strings.Contains(part, "K") || longS && strings.Contains(part, "ſ"))
}

// 字母掩码 只允许 ASCII 字母忽略大小写位，标点、数字和非 ASCII 字节必须逐字节相等。
func 字母掩码(b byte) byte {
	if v := b | 32; v >= 'a' && v <= 'z' {
		return 32
	}
	return 0
}

// 定位末字节 返回第一个相符的字节位置。分块查找两种大小写，避免一种大小写缺失时反复扫描整个后缀。
func 定位末字节(s string, ch, mask byte) int {
	if mask == 0 {
		return strings.IndexByte(s, ch)
	}
	// 近处每次检查八个字节。ch 是小写 ASCII 字母，按位或 32 后相等的只有它和它的大写。
	// 减法可能因借位多标记高位字节，但首个标记一定是目标。见 P133。
	const ones = 0x0101010101010101
	const high = ones << 7
	pattern := uint64(ch) * ones
	pos := 0
	for ; pos+8 <= min(len(s), 64); pos += 8 {
		x := (binary.LittleEndian.Uint64([]byte(s[pos:pos+8])) | ones<<5) ^ pattern
		hits := (x - ones) &^ x & high
		if hits != 0 {
			return pos + bits.TrailingZeros64(hits)/8
		}
	}
	// 较远处逐步增大范围。每轮先找到的大写位置也限制了小写查找的长度。
	span := 512
	for pos < len(s) {
		end := pos + min(span, len(s)-pos)
		part := s[pos:end]
		upper := utf8scan.IndexByte(part, ch^32)
		if upper >= 0 {
			part = part[:upper]
		}
		if lower := utf8scan.IndexByte(part, ch); lower >= 0 {
			return pos + lower
		}
		if upper >= 0 {
			return pos + upper
		}
		pos = end
		span = min(span*4, 8192)
	}
	return -1
}

// 定宽替换 从 start 起扫描非重叠候选，匹配长度始终为 len(old)，首次命中后再分配结果。
func 定宽替换(s, old, next string, start, n int, fold bool) string {
	if !fold && old == next {
		return s
	}
	// 批量增删字节时，标准库预先计数以便按输出大小分配内存。
	if !fold && n < 0 && len(next) != len(old) {
		return s[:start] + strings.ReplaceAll(s[start:], old, next)
	}
	width := len(old)
	firstMask, endMask := byte(0), byte(0)
	if fold {
		firstMask, endMask = 字母掩码(old[0]), 字母掩码(old[width-1])
	}
	first, end := old[0]|firstMask, old[width-1]|endMask
	// 如果首字节固定，先排除它之前的位置，避免对长段无关的文本查找两种大小写。
	if firstMask == 0 && endMask != 0 && len(s)-start >= 1024 {
		d := utf8scan.IndexByte(s[start:], first)
		if d < 0 {
			return s
		}
		start += d
	}
	var result strings.Builder
	limit := len(s) - width
	last, misses := 0, 0
	// 精确匹配先查末字节。遇到共同后缀时，向前换到本次不相同的字节。
	anchor := width - 1
	// 短查找串由连续覆盖处理。较长的等宽替换在命中后才检查重复片段。
	nextProbe := len(s)
	if width > 2 && width == len(next) && len(s)-start >= 1024 {
		nextProbe = start
	}
scan:
	for at := start; at <= limit; {
		switch {
		case fold:
			// 先排除末字节不同的候选，长共同前缀无需反复比较。
			if s[at+width-1]|endMask != end {
				at++
				if limit-at < 64 || s[at+width-1]|endMask == end {
					continue
				}
				d := 定位末字节(s[at+width-1:], end, endMask)
				if d < 0 {
					break scan
				}
				at += d
			}
			if s[at]|firstMask != first || (width > 2 && !strings.EqualFold(s[at:at+width], old)) {
				at++
				continue
			}
		case width > 64 || misses >= 4:
			// 多次遇到假命中或查找串很长时，交回标准库处理重复前缀。
			d := strings.Index(s[at:], old)
			if d < 0 {
				break scan
			}
			at += d
			misses = 0
		default:
			// 每个可能的起点恰好对应一个筛选字节，见 P131。
			d := strings.IndexByte(s[at+anchor:limit+anchor+1], old[anchor])
			if d < 0 {
				break scan
			}
			at += d
			if s[at:at+width] != old {
				misses++
				for anchor > 0 && s[at+anchor] == old[anchor] {
					anchor--
				}
				at++
				continue
			}
		}
		if last == 0 {
			if n == 1 {
				return s[:at] + next + s[at+width:]
			}
			if len(next) >= width {
				result.Grow(len(s))
			}
		}
		result.WriteString(s[last:at])
		// 命中位置靠近上次输出的末尾时，在栈上分组覆盖。孤立命中仍按原方式跳过长段。
		if width <= 2 && len(next) == width && last != 0 && n != 1 && at-last <= 8 {
			used, count := 连续覆盖(&result, s[at:], next, n, first, firstMask, end, endMask)
			at += used
			last = at
			if n > 0 {
				n -= count
				if n == 0 {
					break
				}
			}
			continue
		}
		result.WriteString(next)
		at += width
		if n > 0 {
			n--
		}
		if last != 0 && at > nextProbe && n != 0 {
			// 间隔至少 2 KiB 再试，避免对每个不同的记录都比较一次。
			at, n = 复用相同片段(&result, s, at, at-last, n)
			nextProbe = at + min(2048, len(s)-at)
		}
		last = at
		if n == 0 {
			break
		}
	}
	if last == 0 {
		return s
	}
	result.WriteString(s[last:])
	return result.String()
}

// 连续覆盖 在同一块中等长替换一或两个字节，返回已消费的字节数与替换次数。
// 首个位置已确认匹配。最后不够两个字节时保留尾字节，让外层在原文上继续找跨块匹配。
func 连续覆盖(out *strings.Builder, s, next string, n int, first, firstMask, end, endMask byte) (used, count int) {
	var buf [256]byte
	size := copy(buf[:], s)
	const ones = 0x0101010101010101

	if len(next) == 1 {
		// 一组最多替换八次。次数可能在组内用完时，余下字节仍逐个判断。
		if size >= 32 {
			target, mask, value := uint64(first)*ones, uint64(firstMask)*ones, uint64(next[0])
			for used+8 <= size && (n < 0 || count+8 <= n) {
				word := buf[used : used+8]
				x := binary.LittleEndian.Uint64([]byte(s[used : used+8]))
				diff := (x | mask) ^ target
				marks := 零字节标记(diff)
				binary.LittleEndian.PutUint64(word, x&^(marks*0xff)|marks*value)
				used += 8
				count += bits.OnesCount64(marks)
			}
		}
		for used < size && count != n {
			if buf[used]|firstMask == first {
				buf[used] = next[0]
				count++
			}
			used++
		}
	} else {
		// 首末各自使用字母掩码，标点和非 ASCII 字节不能忽略大小写位。
		mask := uint16(firstMask) | uint16(endMask)<<8
		target := uint16(first) | uint16(end)<<8
		value := uint16(next[0]) | uint16(next[1])<<8

		if size >= 32 {
			// 从当前位置连续命中四个完整的两字节串才一起写入，重复字母也保持从左到右的顺序。
			const pairs = 0x0001000100010001
			pattern, foldMask, fill := uint64(target)*pairs, uint64(mask)*pairs, uint64(value)*pairs
			for used+8 <= size && (n < 0 || count+4 <= n) {
				word := buf[used : used+8]
				if binary.LittleEndian.Uint64(word)|foldMask != pattern {
					break
				}
				binary.LittleEndian.PutUint64(word, fill)
				used += 8
				count += 4
			}
		}
		if size-used >= 32 && first != end {
			// 首末不同才不会有重叠命中。用原文中错开一位的两个八字节块比较八个起点，
			// 留出第九个字节。每组至多命中四次，末位命中时由下一组补写第二个字节。
			left, right := uint64(first)*ones, uint64(end)*ones
			ma, mb := uint64(firstMask)*ones, uint64(endMask)*ones
			var carry uint64
			for used+8 < size && (n < 0 || count+4 <= n) {
				word := buf[used : used+8]
				x := binary.LittleEndian.Uint64([]byte(s[used : used+8]))
				y := binary.LittleEndian.Uint64([]byte(s[used+1 : used+9]))
				marks := 零字节标记(((x | ma) ^ left) | ((y | mb) ^ right))
				// 标记乘以 0xffff 选中两个字节，乘以 value 仅在这些位置放入替换值。见 P135。
				clearMask := marks*0xffff | carry*0xff
				write := marks*uint64(value) | carry*uint64(next[1])
				binary.LittleEndian.PutUint64(word, x&^clearMask|write)
				carry = marks >> 56
				used += 8
				count += bits.OnesCount64(marks)
			}
			if carry != 0 {
				buf[used] = next[1]
				used++
			}
		}
		for used+1 < size && count != n {
			if binary.LittleEndian.Uint16(buf[used:])|mask != target {
				used++
				continue
			}
			binary.LittleEndian.PutUint16(buf[used:], value)
			count++
			used += 2
		}
	}
	out.Write(buf[:used])
	return used, count
}

// 零字节标记 返回每个值为零的字节的最低位。先去掉最高位再加 127，避免跨字节进位。见 P134。
func 零字节标记(x uint64) uint64 {
	const low = 0x7f7f7f7f7f7f7f7f
	const high = 0x8080808080808080
	return (^(((x & low) + low) | x) & high) >> 7
}

// 复用相同片段 检查连续两次完整命中之间的字节是否重复。每个单元只包含最末一次非重叠命中。
// 已写入 at 字节，最后 span 字节对应首个单元。原文相同时，后续单元有相同的替换结果。
// 从一份开始，每次至多复制已有的份数，次数用尽或遇到不同字节时交回外层查找。见 P132。
func 复用相同片段(out *strings.Builder, s string, at, span, n int) (int, int) {
	limit := (len(s) - at) / span
	if n > 0 {
		limit = min(limit, n)
	}
	count := 0
	for count < limit {
		step := min(count+1, limit-count)
		width := span * step
		if s[at:at+width] != s[at-width:at] {
			break
		}
		out.WriteString(out.String()[out.Len()-width:])
		at += width
		count += step
	}
	if n > 0 {
		n -= count
	}
	return at, n
}
