package text

import (
	"encoding/binary"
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
	// 近处先查短块。两种大小写都未出现时，再逐步增大范围。
	span := 512
	for pos := 0; pos < len(s); {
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
	var result strings.Builder
	limit := len(s) - width
	last, misses := 0, 0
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
			// 末字节经常相同或查找串很长时，交回标准库处理重复前缀。
			d := strings.Index(s[at:], old)
			if d < 0 {
				break scan
			}
			at += d
			misses = 0
		default:
			d := strings.IndexByte(s[at+width-1:], end)
			if d < 0 {
				break scan
			}
			at += d
			if s[at:at+width] != old {
				misses++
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
		last = at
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

// 连续覆盖 在同一块中等长替换一或两个字节，返回已消费的字节数与替换次数。
// 首个位置已确认匹配。最后不够两个字节时保留尾字节，让外层在原文上继续找跨块匹配。
func 连续覆盖(out *strings.Builder, s, next string, n int, first, firstMask, end, endMask byte) (used, count int) {
	var buf [256]byte
	size := copy(buf[:], s)
	if len(next) == 1 {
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
