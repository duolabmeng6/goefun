package utf8scan

import "unicode/utf8"

// InvalidPrefix 尝试标出首块的每个损坏字节，掩码第 i 位对应第 i 个字节。
// 返回值 n 是可独立解码的前缀字节数，至多 64。n 为零时调用方应改用常规解码。
func InvalidPrefix(s string) (n int, mask uint64) {
	if len(s) < 32 || 短块掩码 == nil && len(s) < 67 {
		return 0, 0
	}
	n = len(s)
	if n > 64 {
		// 从偏移 61 向后至多跳过三个续字节，不会切断完整码点。见 P85。
		n = 61
		for n < 64 && !utf8.RuneStart(s[n]) {
			n++
		}
	}
	if 短块掩码 == nil {
		// 通用计算需要三个后继字节，切口之后的标记留给下一块。
		return n, 损坏掩码(s[:67]) & ((uint64(1) << n) - 1)
	}
	_, mask = 短块掩码(s[:n])
	return n, mask
}

// 取高位 按小端次序将八个字节的最高位压至最低字节。见 P106。
func 取高位(x uint64) uint64 {
	return ((x & 0x8080808080808080) * 0x0002040810204081) >> 56
}

// 损坏输出 让扫描器按位置保留损坏标记，跳过长度计算。
type 损坏输出 struct{ bits *uint64 }

// 损坏掩码 根据恰好 67 字节的输入，标记前 64 个位置的损坏字节。
func 损坏掩码(s string) uint64 {
	var v uint64
	混排码点数(s, 损坏输出{&v})
	return v
}
