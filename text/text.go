// Package text 提供按 Unicode 码点计数的易语言风格文本操作。
// 正向查找返回从 1 开始的位置，倒找和截取使用从 0 开始的偏移。
package text

import (
	"encoding/binary"
	"math"
	"math/bits"
	"strings"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// E取文本长度 返回文本的 Unicode 码点数。一个组合字符可能包含多个码点。
func E取文本长度(文本 string) int64 {
	return int64(utf8scan.Count(文本))
}

// E取文本左边 从左侧取指定数目的码点。数目非正时返回空串，超过文本长度时返回全文。
func E取文本左边(文本 string, 数目 int64) string {
	return E取文本中间(文本, 0, 数目)
}

// E取文本右边 从右侧取指定数目的码点。数目非正时返回空串，超过文本长度时返回全文。
func E取文本右边(文本 string, 数目 int64) string {
	if 数目 <= 0 {
		return ""
	}
	if start, bad, ok := utf8scan.SuffixBounds(文本, 数目); ok {
		return 截取片段(文本[start:], len(文本), bad)
	}
	start, bad := 尾部偏移(文本, 数目, true)
	return 截取片段(文本[start:], len(文本), bad)
}

// E取文本中间 从指定的码点偏移开始截取文本，首个码点的偏移为 0。
//
// 负起点按 0 处理。数目非正或起点超出文本时返回空串，长度超过剩余文本时截到末尾。
func E取文本中间(文本 string, 起始位置, 数目 int64) string {
	if 数目 <= 0 {
		return ""
	}
	if first, end, bad, ok := utf8scan.PrefixBounds(文本, max(起始位置, 0), 数目); ok {
		return 截取片段(文本[first:end], len(文本), bad)
	}
	first, _ := 字节偏移(文本, 起始位置)
	end, _, bad := 前移(文本[first:], 数目, true)
	return 截取片段(文本[first:first+end], len(文本), bad)
}

// E寻找文本 返回首次匹配的码点位置，从 1 开始计数，未找到返回 -1。
//
// 起始位置小于 1 时从头查找。空子串可匹配到末尾后一位。忽略大小写时先将双方转为小写。将结果传给 [E取文本中间] 前，先判断是否命中，再减 1。
func E寻找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	if 起始搜寻位置 <= 1 {
		if 子文本 == "" {
			return 1
		}
		// 原始前缀相同且切口不在码点内部，两边逐码点转小写或修复损坏字节后仍相同。
		if 文本 != "" && 文本[0] == 子文本[0] && strings.HasPrefix(文本, 子文本) &&
			(len(文本) == len(子文本) || utf8.RuneStart(文本[len(子文本)])) {
			return 1
		}
		起始搜寻位置 = 1
	}
	s, sub := 搜索文本(文本, 子文本, 是否不区分大小写)
	if 起始搜寻位置 > 1 {
		start, ok := 字节偏移(s, int64(起始搜寻位置-1))
		if !ok {
			return -1
		}
		s = s[start:]
	}
	// 长文本遇到重复前缀时，先排除末字节一定不能匹配的起点。
	// 即使 skip 位于多字节字符内部，最终位置仍按完整前缀的码点数计算。
	skip := 0
	if last := len(sub) - 1; len(s) >= 24 && last > 0 && last < len(s) && s[last] != sub[last] {
		skip = utf8scan.IndexByte(s[last:], sub[last])
		if skip < 0 {
			return -1
		}
		// 标记命中的位置保证这个候选完整。失败后只移一字节，以免漏掉重叠匹配。
		if s[skip:skip+len(sub)] == sub {
			return 起始搜寻位置 + utf8scan.Count(s[:skip])
		}
		skip++
	}
	i := strings.Index(s[skip:], sub)
	if i < 0 {
		return -1
	}
	return 起始搜寻位置 + utf8scan.Count(s[:skip+i])
}

// E倒找文本 返回搜索范围内最后一次匹配的码点偏移，从 0 开始计数，未找到返回 -1。
//
// 起始搜寻位置指定从头起算的搜索长度，小于 1 或超过全文长度时搜索全文。空子串返回搜索长度。忽略大小写时先将双方转为小写。偏移可直接用于 [E取文本中间]。
func E倒找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	// 只要原始后缀从码点边界开始，逐码点转换就不改变它之前的码点数。
	if 起始搜寻位置 <= 0 && (子文本 == "" || utf8.RuneStart(子文本[0]) && strings.HasSuffix(文本, 子文本)) {
		return utf8scan.Count(文本[:len(文本)-len(子文本)])
	}
	s, sub := 搜索文本(文本, 子文本, 是否不区分大小写)
	if 起始搜寻位置 > 0 {
		end, _ := 字节偏移(s, int64(起始搜寻位置))
		s = s[:end]
	}
	i := strings.LastIndex(s, sub)
	if i < 0 {
		return -1
	}
	return utf8scan.Count(s[:i])
}

// 字节偏移 跳过至多 n 个码点。负数按零处理，到达末尾时区分恰好到达与越界。
func 字节偏移(s string, n int64) (int, bool) {
	if n <= 0 {
		return 0, true
	}
	if n > int64(len(s)) {
		return len(s), false
	}
	i, ok, _ := 前移(s, n, false)
	return i, ok
}

// 分块下限 达到这个码点数时，正反向定位均可用整块计数，保留部分同时记录损坏字节数。
const 分块下限 = 512

// 分块定位 从指定方向逐块跳过码点，返回待处理文本、剩余请求和保留部分的损坏字节数。
// 跳过全文且不保留时，正向只区分余量是否为零，反向忽略余量。
func 分块定位(s string, n int64, 反向, 保留 bool) (string, int64, int) {
	bad := 0
	for n >= 128 && len(s) > 0 {
		var part string
		if n >= int64(len(s)) {
			if !保留 && (反向 || n > int64(len(s))) {
				return "", n, 0
			}
			part, s = s, ""
		} else if 反向 {
			cut := 后移切口(s, len(s)-int(n))
			part, s = s[cut:], s[:cut]
		} else {
			// 若连续四个都是续字节，就没有合法码点横跨原切口。
			cut := int(n)
			for j := cut; j > cut-utf8.UTFMax; j-- {
				if utf8.RuneStart(s[j]) {
					cut = j
					break
				}
			}
			part, s = s[:cut], s[cut:]
		}
		if 保留 {
			count, b := utf8scan.CountAndErrors(part)
			n -= int64(count)
			bad += b
		} else {
			n -= int64(utf8scan.Count(part))
		}
	}
	return s, n, bad
}

// 后移切口 越过至多三个续字节，避免截断合法码点。从切口起须至少有三个字节。
func 后移切口(s string, cut int) int {
	limit := cut + utf8.UTFMax - 1
	for cut < limit && !utf8.RuneStart(s[cut]) {
		cut++
	}
	return cut
}

// 前移 跳过至多 n 个码点，返回字节偏移和是否达到指定数量。保留前缀时还返回其中的损坏字节数。
func 前移(s string, n int64, 保留前缀 bool) (int, bool, int) {
	i, bad := 0, 0
	if n >= 分块下限 {
		rest, left, b := 分块定位(s, n, false, 保留前缀)
		i, n, bad = len(s)-len(rest), left, b
	}
	for n > 0 && i < len(s) {
		if n >= 2 && len(s)-i >= 8 {
			w := binary.LittleEndian.Uint64([]byte(s[i : i+8]))
			if byte(w) < utf8.RuneSelf {
				ascii := bits.TrailingZeros64(w&0x8080808080808080) / 8
				if n <= int64(ascii) {
					return i + int(n), true, bad
				}
				i += ascii
				n -= int64(ascii)
				continue
			}
			if utf8scan.CommonPair(w) {
				i += 6
				n -= 2
				continue
			}
		}
		_, width := utf8.DecodeRuneInString(s[i:])
		if width == 1 && s[i] >= utf8.RuneSelf {
			bad++
		}
		i += width
		n--
	}
	return i, n == 0, bad
}

// 尾部偏移 从末尾跳过至多 n 个码点，返回字节偏移。保留尾部时还返回其中的损坏字节数。
func 尾部偏移(s string, n int64, 保留尾部 bool) (int, int) {
	bad := 0
	if n >= 分块下限 {
		s, n, bad = 分块定位(s, n, true, 保留尾部)
	}
	end := len(s)
	for n > 0 && end > 0 {
		if n >= 2 && end >= 8 {
			w := binary.LittleEndian.Uint64([]byte(s[end-8 : end]))
			if byte(w>>56) < utf8.RuneSelf {
				ascii := bits.LeadingZeros64(w&0x8080808080808080) / 8
				if n <= int64(ascii) {
					return end - int(n), bad
				}
				end -= ascii
				n -= int64(ascii)
				continue
			}
			if utf8scan.CommonPair(w >> 16) {
				end -= 6
				n -= 2
				continue
			}
		}
		_, width := utf8.DecodeLastRuneInString(s[:end])
		if width == 1 && s[end-1] >= utf8.RuneSelf {
			bad++
		}
		end -= width
		n--
	}
	return end, bad
}

// 码点片段 检查未经扫描的剩余部分并按码点规则返回结果。
func 码点片段(s string, total int) string {
	return 截取片段(s, total, utf8scan.InvalidBytes(s))
}

// 截取片段 每个损坏字节替换为一个替代字符，从较大文本取出小片段时独立复制。
func 截取片段(s string, total, bad int) string {
	if s == "" {
		return ""
	}
	if bad != 0 {
		return 修复码点(bad, s)
	}
	if total > 256 && len(s) < total/2 {
		return strings.Clone(s)
	}
	return s
}

// 每个损坏字节写出三个字节。常量覆盖一整块连续损坏的情况。
const 八个替代字符 = "\ufffd\ufffd\ufffd\ufffd\ufffd\ufffd\ufffd\ufffd"
const 连续替代字符 = 八个替代字符 + 八个替代字符 + 八个替代字符 + 八个替代字符 + 八个替代字符 + 八个替代字符 + 八个替代字符 + 八个替代字符

// 修复码点 将每段中的每个损坏字节替换为一个 U+FFFD，再拼接各段。bad 必须是各段单独解码时的损坏字节数之和。
func 修复码点(bad int, parts ...string) string {
	var out strings.Builder
	size := 2 * bad
	for _, s := range parts {
		size += len(s)
	}
	out.Grow(size)
	for index, s := range parts {
		if bad > 0 && len(s) <= math.MaxInt/3 {
			if p, end := utf8scan.RepeatPrefix(s); p != 0 {
				unit := s[:p]
				broken := utf8scan.InvalidBytes(unit)
				if broken == 0 {
					out.WriteString(s[:end])
				} else {
					start := out.Len()
					写入修复段(&out, unit, broken, true)
					total := broken * (end / p)
					重复末段(&out, start, end+2*total)
					bad -= total
				}
				s = s[end:]
			}
		}
		bad = 写入修复段(&out, s, bad, index == len(parts)-1)
	}
	return out.String()
}

// 写入修复段 按从左到右的顺序修复 s，返回仍未处理的损坏字节数。last 表示该段之后不再有其他损坏字节。
func 写入修复段(out *strings.Builder, s string, bad int, last bool) int {
	for len(s) > 0 && bad > 0 {
		// 最后一段剩余的字节全部损坏时，用已写入的替代字符补齐。
		if last && bad == len(s) && bad <= math.MaxInt/3 {
			start := out.Len()
			out.WriteString(连续替代字符[:3*min(64, bad)])
			重复末段(out, start, 3*bad)
			return 0
		}
		// 向量检查 4 KiB 需要三个后继字节。切口再向后移至多三字节，避免截断合法码点。
		const block = 4096 + 3
		n := len(s)
		if n > block+3 {
			n = 后移切口(s, block)
		}
		chunk := s[:n]
		s = s[n:]
		if n >= 256 && utf8scan.ValidString(chunk) {
			out.WriteString(chunk)
			continue
		}
		var start, i int
		start, i, bad = 写出损坏区间(out, chunk, bad)
		for i < len(chunk) && bad > 0 {
			if chunk[i] < utf8.RuneSelf {
				i++
				continue
			}
			// 非 ASCII 的合法首字节只能在 C2 至 F4 之间。
			if chunk[i] >= 0xc2 && chunk[i] <= 0xf4 {
				if _, width := utf8.DecodeRuneInString(chunk[i:]); width > 1 {
					i += width
					continue
				}
			}
			// 已知当前字节损坏。后续的孤立续字节和非法首字节也各自解码为一个替代字符。
			end := i + 1
			for end < len(chunk) && end-i < 64 {
				b := chunk[end]
				if b < utf8.RuneSelf || b >= 0xc2 && b <= 0xf4 {
					break
				}
				end++
			}
			out.WriteString(chunk[start:i])
			out.WriteString(连续替代字符[:3*(end-i)])
			bad -= end - i
			start, i = end, end
		}
		out.WriteString(chunk[start:])
	}
	out.WriteString(s)
	return bad
}

// 重复末段 将从 start 起已写入的非空片段扩充到 total 字节。仅从已写区域复制，允许最后一次只复制前缀。
func 重复末段(out *strings.Builder, start, total int) {
	for out.Len()-start < total {
		n := out.Len() - start
		out.WriteString(out.String()[start : start+min(n, total-n)])
	}
}

// 写出损坏区间 根据短块掩码批量修复。返回未复制片段的开头、下一个待解码位置和剩余损坏数。
func 写出损坏区间(out *strings.Builder, s string, left int) (int, int, int) {
	start, i := 0, 0
	for left > 0 {
		width, mask := utf8scan.InvalidPrefix(s[i:])
		if width == 0 {
			break
		}
		// 多个损坏区间交错时，每四个输入字节查表一次，合并后再写入。
		if mask != 0 && len(s)-i >= 64 && bits.OnesCount64(mask&^(mask<<1)) >= 4 {
			out.WriteString(s[start:i])
			left -= 转写损坏块(out, s[i:i+64], width, mask)
			i += width
			start = i
			continue
		}
		for mask != 0 {
			at := bits.TrailingZeros64(mask)
			n := bits.TrailingZeros64(^(mask >> at))
			if start < i+at {
				out.WriteString(s[start : i+at])
			}
			out.WriteString(连续替代字符[:3*n])
			left -= n
			start = i + at + n
			// 一次清除最低的连续 n 个 1。at+n 为 64 时无符号减法产生全 1 掩码。见 P115。
			mask &^= (uint64(1) << (at + n)) - 1
		}
		i += width
	}
	return start, i, left
}

// 搜索文本 先按约定转小写。有效子串的首字节一定在码点边界，除替代字符外可直接按字节匹配。
// 子串含替代字符或损坏字节时，统一解码双方，保证一个损坏字节匹配一个替代字符。
func 搜索文本(s, sub string, fold bool) (string, string) {
	if fold {
		s, sub = strings.ToLower(s), strings.ToLower(sub)
	} else if 短单字节串(sub) {
		return s, sub
	}
	if 查找串需解码(sub) {
		return 码点片段(s, len(s)), 码点片段(sub, len(sub))
	}
	return s, sub
}

// 短单字节串 快速排除短搜索串中出现损坏字节或替代字符的可能。
func 短单字节串(s string) bool {
	if len(s) > 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// 查找串需解码 报告查找串是否含有损坏字节或合法的替代字符，两者均可匹配原文中任一类字符。
func 查找串需解码(s string) bool {
	if len(s) >= 64 {
		return !utf8scan.ValidString(s) || strings.Contains(s, "\ufffd")
	}
	for len(s) > 0 {
		if s[0] < utf8.RuneSelf {
			s = s[1:]
			continue
		}
		if len(s) >= 8 && utf8scan.CommonPair(binary.LittleEndian.Uint64([]byte(s[:8]))) {
			s = s[6:]
			continue
		}
		// E1 至 EC 后接两个续字节一定合法，且 U+FFFD 的首字节 EF 不在其中。
		if len(s) >= 3 && s[0] >= 0xe1 && s[0] <= 0xec && s[1]&0xc0 == 0x80 && s[2]&0xc0 == 0x80 {
			s = s[3:]
			continue
		}
		return strings.ContainsRune(s, utf8.RuneError)
	}
	return false
}
