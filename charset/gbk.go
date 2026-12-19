package charset

// [\x00-\x7F]
// [\x81-\xFE][\x40-\x7E\x80-\xFE]
type gbk struct {
	byte
	hanCounts
}

// String 返回检测器的编码名称 gbk。
func (g *gbk) String() string {
	return "gbk"
}

// Feed 检查下一个字节是否符合 gbk 的编码序列并更新状态，返回 false 时应排除此候选。
func (g *gbk) Feed(x byte) (ans bool) {
	if g.byte == 0 {
		if x >= 0x00 && x <= 0x7F {
			return true
		}
		if x >= 0x81 && x <= 0xFE {
			g.byte = 1
			g.rune = rune(x) << 8
			return true
		}
	} else {
		if (x >= 0x40 && x <= 0x7E) || (x >= 0x80 && x <= 0xFE) {
			g.byte = 0
			g.rune |= rune(x)
			g.count(gbIndex)
			return true
		}
	}
	return false
}

// [\x00-\x7F]
// [\x81-\xFE][\x40-\x7E\x80-\xFE]
// [\x81-\xFE][\x30-\x39][\x81-\xFE][\x30-\x39]
type gb18030 struct {
	byte
}

// String 返回检测器的编码名称 gb18030。
func (g *gb18030) String() string {
	return "gb18030"
}

// Feed 检查下一个字节是否符合 gb18030 的编码序列并更新状态，返回 false 时应排除此候选。
func (g *gb18030) Feed(x byte) bool {
	switch g.byte {
	case 0:
		if x >= 0x00 && x <= 0x7F {
			return true
		}
		if x >= 0x81 && x <= 0xFE {
			g.byte = 1
			return true
		}
	case 1:
		if (x >= 0x40 && x <= 0x7E) || (x >= 0x80 && x <= 0xFE) {
			g.byte = 0
			return true
		}
		if x >= 0x30 && x <= 0x39 {
			g.byte = 2
			return true
		}
	case 2:
		if x >= 0x81 && x <= 0xFE {
			g.byte = 3
			return true
		}
	default:
		if x >= 0x30 && x <= 0x39 {
			g.byte = 0
			return true
		}
	}
	return false
}

// Priority 为 GB 18030 返回固定的后备分数 -100。
func (g *gb18030) Priority() float64 {
	return -100
}
