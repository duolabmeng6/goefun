package utf8scan

import (
	"encoding/binary"
	"math/bits"
)

// 短块掩码 的第 i 位对应第 i 个字节。只有当前平台同时支持掩码生成与起点选择时才启用。
var 短块掩码 func(s string) (starts, bad uint64)
var 选取起点 func(starts, bad uint64, first, last int) (start, end, errors int)

// 全部单字节 判断开头十六字节是否都是 ASCII。调用方保证长度充足。
func 全部单字节(s string) bool {
	a := binary.LittleEndian.Uint64([]byte(s[:8]))
	b := binary.LittleEndian.Uint64([]byte(s[8:16]))
	return (a|b)&0x8080808080808080 == 0
}

// PrefixBounds 尝试在首个短块中定位从 first 开始的 n 个码点。
// 成功时返回半开字节区间和区间内的损坏字节数。超出窗口或平台无法处理时返回 ok=false，调用方改用常规解码。
func PrefixBounds(s string, first, n int64) (start, end, bad int, ok bool) {
	if len(s) < 16 || n <= 0 || first < 0 || first > 63-n {
		return
	}
	last := first + n
	if last <= 16 && 全部单字节(s) {
		return int(first), int(last), 0, true
	}
	if 短块掩码 == nil {
		return
	}
	starts, broken := 短块掩码(s[:min(len(s), 64)])
	start, end, bad = 选取起点(starts, broken, int(first), int(last))
	if len(s) <= 64 {
		return min(start, len(s)), min(end, len(s)), bad, true
	}
	// 只有末三个字节可能是被窗口截断的首字节，不能用它们的解码宽度。
	return start, end, bad, end <= 61
}

// SuffixBounds 尝试定位末尾 n 个码点。成功时返回起始字节下标和损坏字节数，否则应改用常规解码。
func SuffixBounds(s string, n int64) (start, bad int, ok bool) {
	if len(s) < 16 || n <= 0 || n > 15 {
		return
	}
	if 全部单字节(s[len(s)-16:]) {
		return len(s) - int(n), 0, true
	}
	if 短块掩码 == nil {
		return
	}
	// 最多取 15×4 字节，窗口开头可能被截断的续字节不会落入结果。
	skip := max(0, len(s)-64)
	starts, broken := 短块掩码(s[skip:])
	first := max(0, bits.OnesCount64(starts)-int(n))
	_, i, early := 选取起点(starts, broken, 0, first)
	return skip + i, bits.OnesCount64(broken) - early, true
}

// CommonPair 判断小端字的低六字节是否是两个首字节均为 E4 至 EB 的完整三字节码点。
// 返回 false 时仍可能是其他合法序列，调用方应按普通 UTF-8 规则解码。
func CommonPair(w uint64) bool { return 汉字对(w) == 0 }
