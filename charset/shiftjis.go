package charset

// [\x00-\x7F]
// [\xA1-\xDF]
// [\x81-\x9F\xE0-\xEF][\x40-\x7E\x80-\xFC]
type shiftJIS struct {
	byte
	wordCounts
}

// String 返回检测器的编码名称 shift-jis。
func (s *shiftJIS) String() string {
	return "shift-jis"
}

// Feed 检查下一个字节是否符合 shift-jis 的编码序列并更新状态，返回 false 时应排除此候选。
func (s *shiftJIS) Feed(x byte) bool {
	if s.byte == 0 {
		if (x >= 0x00 && x <= 0x7F) || (x >= 0xA1 && x <= 0xDF) {
			s.curr = rune(x)
			s.count(shiftJISIndex)
			return true
		}
		if (x >= 0x81 && x <= 0x9F) || (x >= 0xE0 && x <= 0xEF) {
			s.byte = 1
			s.curr = rune(x) << 8
			return true
		}
	} else {
		if (x >= 0x40 && x <= 0x7E) || (x >= 0x80 && x <= 0xFC) {
			s.byte = 0
			s.curr |= rune(x)
			s.count(shiftJISIndex)
			return true
		}
	}
	return false
}

// Priority 按 shift-jis 的单字及相邻字对的统计分布为候选评分。
func (s *shiftJIS) Priority() float64 {
	return s.score(japaneseRate[:], 19)
}
