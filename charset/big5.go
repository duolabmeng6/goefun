package charset

// [\x00-\x7F]
// [\xA1-\xF9][\x40-\x7E\xA1-\xFE]
type big5 struct {
	byte
	hanCounts
}

// String 返回检测器的编码名称 big5。
func (b *big5) String() string {
	return "big5"
}

// Feed 检查下一个字节是否符合 big5 的编码序列并更新状态，返回 false 时应排除此候选。
func (b *big5) Feed(x byte) (ans bool) {
	if b.byte == 0 {
		if x >= 0x00 && x <= 0x7F {
			return true
		}
		if x >= 0xA1 && x <= 0xF9 {
			b.byte = 1
			b.rune = rune(x) << 8
			return true
		}
	} else {
		if (x >= 0x40 && x <= 0x7E) || (x >= 0xA1 && x <= 0xFE) {
			b.byte = 0
			b.rune |= rune(x)
			b.count(big5Index)
			return true
		}
	}
	return false
}
