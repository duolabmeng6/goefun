package charset

// [\x00-\x7F]
// [\xA1-\xFE]{2}
type eucKR struct {
	byte
	wordCounts
}

// String 返回检测器的编码名称 euc-kr。
func (e *eucKR) String() string {
	return "euc-kr"
}

// Feed 检查下一个字节是否符合 euc-kr 的编码序列并更新状态，返回 false 时应排除此候选。
func (e *eucKR) Feed(x byte) bool {
	if e.byte == 0 {
		if x >= 0x00 && x <= 0x7F {
			return true
		}
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 1
			e.curr = rune(x) << 8
			return true
		}
	} else {
		if x >= 0xA1 && x <= 0xFE {
			e.byte = 0
			e.curr |= rune(x)
			e.count(eucKRIndex)
			return true
		}
	}
	return false
}

// Priority 按 euc-kr 的单字及相邻字对的统计分布为候选评分。
func (e *eucKR) Priority() float64 {
	return e.score(koreanRate[:], 18)
}
