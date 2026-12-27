package utf8scan

import "unicode/utf8"

// InvalidPrefix 尝试标出首块的每个损坏字节，掩码第 i 位对应第 i 个字节。
// 返回值 n 是可独立解码的前缀字节数，至多 64。n 为零时调用方应改用常规解码。
func InvalidPrefix(s string) (n int, mask uint64) {
	if 短块掩码 == nil || len(s) < 32 {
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
	_, mask = 短块掩码(s[:n])
	return n, mask
}
