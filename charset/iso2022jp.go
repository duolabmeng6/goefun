package charset

type iso2022JP struct {
	byte
	wordCounts
}

// String 返回检测器的编码名称 iso-2022-jp。
func (i *iso2022JP) String() string {
	return "iso-2022-jp"
}

// Feed 检查下一个字节是否符合 iso-2022-jp 的编码序列并更新状态，返回 false 时应排除此候选。
func (i *iso2022JP) Feed(x byte) bool {
	if i.byte&15 == 0 {
		if x == 0x1B {
			i.byte = 4 << 4
			return true
		}
		switch i.byte >> 4 {
		case 0:
			if (x >= 0x00 && x <= 0x7F) || (x >= 0xA1 && x <= 0xDF) {
				return true
			}
		case 1:
			if x >= 0x21 && x <= 0x7E {
				i.byte++
				return true
			}
		case 2:
			if x >= 0x21 && x <= 0x7E {
				i.byte++
				i.curr = rune(x) << 8
				return true
			}
		case 4:
			if x == '(' {
				i.byte |= 1
				return true
			}
			if x == '$' {
				i.byte |= 2
				return true
			}
		}
	} else {
		switch i.byte >> 4 {
		case 1:
			if x >= 0x21 && x <= 0x7E {
				i.byte = 1 << 4
				return true
			}
		case 2:
			if x >= 0x21 && x <= 0x7E {
				i.byte = 2 << 4
				i.curr |= rune(x)
				i.count(isoJPIndex)
				return true
			}
		case 4:
			switch i.byte & 15 {
			case 1:
				if x == 'B' {
					i.byte = 0
					return true
				}
				if x == 'J' {
					i.byte = 1 << 4
					return true
				}
			case 2:
				if x == '@' {
					i.byte = 1 << 4
					return true
				}
				if x == 'B' {
					i.byte = 2 << 4
					return true
				}
			}
		}
	}
	return false
}

// Priority 按 iso-2022-jp 的单字及相邻字对的统计分布为候选评分。
func (i *iso2022JP) Priority() float64 {
	return i.score(japaneseRate[:], 19)
}
