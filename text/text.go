// Package text 提供按 Unicode 码点计数的易语言风格文本操作。
// 正向查找返回从 1 开始的位置，倒找和截取使用从 0 开始的偏移。
package text

import (
	"encoding/binary"
	"math/bits"
	"strings"
	"unicode/utf8"
)

// E取文本长度 返回文本的 Unicode 码点数。一个组合字符可能包含多个码点。
func E取文本长度(文本 string) int64 {
	return int64(码点数(文本))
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
	start, bad := 尾部偏移(文本, 数目)
	return 截取片段(文本[start:], len(文本), bad)
}

// E取文本中间 从指定的码点偏移开始截取文本，首个码点的偏移为 0。
//
// 负起点按 0 处理。数目非正或起点超出文本时返回空串，长度超过剩余文本时截到末尾。
func E取文本中间(文本 string, 起始位置, 数目 int64) string {
	if 数目 <= 0 {
		return ""
	}
	first, _ := 字节偏移(文本, 起始位置)
	end, _, bad := 前移(文本[first:], 数目)
	return 截取片段(文本[first:first+end], len(文本), bad)
}

// E寻找文本 返回首次匹配的码点位置，从 1 开始计数，未找到返回 -1。
//
// 起始位置小于 1 时从头查找。空子串可匹配到末尾后一位。忽略大小写时先将双方转为小写。将结果传给 [E取文本中间] 前，先判断是否命中，再减 1。
func E寻找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	if 起始搜寻位置 < 1 {
		起始搜寻位置 = 1
	}
	s, sub := 搜索文本(文本, 子文本, 是否不区分大小写)
	start, ok := 字节偏移(s, int64(起始搜寻位置-1))
	if !ok {
		return -1
	}
	s = s[start:]
	// 长文本遇到重复前缀时，先排除末字节一定不能匹配的起点。
	// 即使 skip 位于多字节字符内部，最终位置仍按完整前缀的码点数计算。
	skip := 0
	if last := len(sub) - 1; len(s) >= 64 && last > 0 && last < len(s) && s[last] != sub[last] {
		skip = strings.IndexByte(s[last:], sub[last])
		if skip < 0 {
			return -1
		}
	}
	i := strings.Index(s[skip:], sub)
	if i < 0 {
		return -1
	}
	return 起始搜寻位置 + 码点数(s[:skip+i])
}

// E倒找文本 返回搜索范围内最后一次匹配的码点偏移，从 0 开始计数，未找到返回 -1。
//
// 起始搜寻位置指定从头起算的搜索长度，小于 1 或超过全文长度时搜索全文。空子串返回搜索长度。忽略大小写时先将双方转为小写。偏移可直接用于 [E取文本中间]。
func E倒找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	s, sub := 搜索文本(文本, 子文本, 是否不区分大小写)
	if 起始搜寻位置 > 0 {
		end, _ := 字节偏移(s, int64(起始搜寻位置))
		s = s[:end]
	}
	i := strings.LastIndex(s, sub)
	if i < 0 {
		return -1
	}
	return 码点数(s[:i])
}

// 字节偏移 跳过至多 n 个码点。负数按零处理，到达末尾时区分恰好到达与越界。
func 字节偏移(s string, n int64) (int, bool) {
	if n > int64(len(s)) {
		return len(s), false
	}
	i, ok, _ := 前移(s, n)
	return i, ok
}

// 前移 同时检查选中范围内的损坏字节，避免在截取后再次验证整段 UTF-8。
func 前移(s string, n int64) (int, bool, bool) {
	if n <= 0 {
		return 0, true, false
	}
	i := 0
	bad := false
	for n >= 8 && len(s)-i >= 8 && binary.LittleEndian.Uint64([]byte(s[i:i+8]))&0x8080808080808080 == 0 {
		n -= 8
		i += 8
	}
	for n > 0 && i < len(s) {
		if s[i] < utf8.RuneSelf {
			i++
		} else {
			_, width := utf8.DecodeRuneInString(s[i:])
			bad = bad || width == 1
			i += width
		}
		n--
	}
	return i, n == 0, bad
}

// 尾部偏移 从末尾跳过至多 n 个码点，并记录遇到的损坏字节。
func 尾部偏移(s string, n int64) (int, bool) {
	end := len(s)
	bad := false
	for n >= 8 && end >= 8 && binary.LittleEndian.Uint64([]byte(s[end-8:end]))&0x8080808080808080 == 0 {
		n -= 8
		end -= 8
	}
	for n > 0 && end > 0 {
		if s[end-1] < utf8.RuneSelf {
			end--
		} else {
			_, width := utf8.DecodeLastRuneInString(s[:end])
			bad = bad || width == 1
			end -= width
		}
		n--
	}
	return end, bad
}

// 码点片段 检查未经扫描的剩余部分并按码点规则返回结果。
func 码点片段(s string, total int) string {
	return 截取片段(s, total, !utf8.ValidString(s))
}

// 截取片段 每个损坏字节替换为一个替代字符，从较大文本取出小片段时独立复制。
func 截取片段(s string, total int, bad bool) string {
	if s == "" {
		return ""
	}
	if bad {
		return string([]rune(s))
	}
	if total > 256 && len(s) < total/2 {
		return strings.Clone(s)
	}
	return s
}

// 搜索文本 先按约定转小写。有效子串的首字节一定在码点边界，除替代字符外可直接按字节匹配。
// 子串含替代字符或损坏字节时，统一解码双方，保证一个损坏字节匹配一个替代字符。
func 搜索文本(s, sub string, fold bool) (string, string) {
	if fold {
		s, sub = strings.ToLower(s), strings.ToLower(sub)
	}
	if strings.ContainsRune(sub, utf8.RuneError) {
		return string([]rune(s)), string([]rune(sub))
	}
	return s, sub
}

// 码点数 每次检查 32 个字节的最高位。纯 ASCII 块的字节数就是码点数。
// 遇到非 ASCII 块后，先尝试连续的完整码点，不满足快速路径时交还标准库。
func 码点数(s string) int {
	i := 0
	for len(s)-i >= 32 {
		block := []byte(s[i : i+32])
		word := binary.LittleEndian.Uint64(block) | binary.LittleEndian.Uint64(block[8:]) |
			binary.LittleEndian.Uint64(block[16:]) | binary.LittleEndian.Uint64(block[24:])
		if word&0x8080808080808080 != 0 {
			break
		}
		i += 32
	}
	s = s[i:]
	if len(s) >= 8 && s[0] >= 0xe0 {
		return i + 连续码点数(s)
	}
	return i + utf8.RuneCountInString(s)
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
