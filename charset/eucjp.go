package charset

// [\x00-\x7F]
// [\xA1-\xFE]{2}
// \x8F[\xA1-\xFE]{2}
// \x8E[\xA1-\xDF]
type eucJP struct {
	byte
	wordCounts
}

// String 返回检测器的编码名称 euc-jp。
func (e *eucJP) String() string {
	return "euc-jp"
}

// Feed 检查下一个字节是否符合 euc-jp 的编码序列并更新状态，返回 false 时应排除此候选。
func (e *eucJP) Feed(x byte) bool {
	switch e.byte {
	case 0:
		if x >= 0x00 && x <= 0x7F {
			return true
		}
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 1
			e.curr = rune(x) << 8
			return true
		}
		if x == 0x8F {
			e.byte = 2
			return true
		}
		if x == 0x8E {
			e.byte = 4
			return true
		}
	case 1:
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 0
			e.curr |= rune(x)
			e.count(eucJPIndex)
			return true
		}
	case 2:
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 3
			return true
		}
	case 3:
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 0
			return true
		}
	default:
		if x >= 0xA1 && x <= 0xDE {
			e.byte = 0
			return true
		}
	}
	return false
}

// Priority 按 euc-jp 的单字及相邻字对的统计分布为候选评分。
func (e *eucJP) Priority() float64 {
	return e.score(japaneseRate[:], 19)
}
