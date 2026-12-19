package charset

type hzgb2312 struct {
	byte
	hanCounts
}

// String 返回检测器的编码名称 hz-gb2312。
func (h *hzgb2312) String() string {
	return "hz-gb2312"
}

// Feed 检查下一个字节是否符合 hz-gb2312 的编码序列并更新状态，返回 false 时应排除此候选。
func (h *hzgb2312) Feed(x byte) bool {
	switch h.byte {
	case 0:
		if x == '~' {
			h.byte = 1
			return true
		}
		if x >= 0x00 && x <= 0x7F {
			return true
		}
	case 1:
		if x == '~' {
			h.byte = 0
			return true
		}
		if x == '{' {
			h.byte = 2
			return true
		}
	case 2:
		if x == '~' {
			h.byte = 3
			return true
		}
		if x >= 0x21 && x <= 0x77 {
			h.byte = 4
			h.rune = (rune(x) | 0x80) << 8
			return true
		}
	case 3:
		if x == '}' {
			h.byte = 0
			return true
		}
	case 4:
		if x >= 0x21 && x <= 0x7E {
			h.byte = 2
			h.rune |= rune(x) | 0x80
			h.count(gbIndex)
			return true
		}
	}
	return false
}
