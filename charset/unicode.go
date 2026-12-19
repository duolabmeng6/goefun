package charset

// unicodePrefix 实现候选前缀检测，允许样本在字符中途结束。
// 这里只排除不匹配的候选，不验证整个字符串的 Unicode 合法性。
type unicodePrefix struct {
	name string
	step byte
}

// String 返回编码器查找所用的候选名称。
func (u *unicodePrefix) String() string { return u.name }

// Priority 为尚未被排除的 Unicode 候选返回固定分数 0。
func (u *unicodePrefix) Priority() float64 { return 0 }

// Feed 按当前字节位置和字节序推进状态，遇到不匹配的前缀返回 false。
func (u *unicodePrefix) Feed(x byte) bool {
	switch u.name {
	case "utf-8":
		if u.step != 0 {
			if x&0xc0 != 0x80 {
				return false
			}
			u.step--
			return true
		}
		// 延续原有前缀规则，严格的 UTF-8 校验由 unicode/utf8.Valid 完成。
		switch {
		case x < 0x80:
			return true
		case x < 0xc0 || x >= 0xf8:
			return false
		case x < 0xe0:
			u.step = 1
		case x < 0xf0:
			u.step = 2
		default:
			u.step = 3
		}
	case "utf-16be", "utf-16le":
		// 0、1 是普通码元的字节位置。高代理项之后用 2、3 检查配对。
		var high byte
		if u.name == "utf-16le" {
			high = 1
		}
		switch u.step {
		case 2:
			u.step = 3
		case 3:
			if x < 0xdc || x > 0xdf {
				return false
			}
			u.step = 1 - high
		case high:
			if x >= 0xdc && x <= 0xdf {
				return false
			}
			if x >= 0xd8 && x <= 0xdb {
				u.step = 2
			} else {
				u.step ^= 1
			}
		default:
			u.step ^= 1
		}
	case "utf-32be", "utf-32le":
		pos := u.step
		if u.name == "utf-32le" {
			pos = 3 - pos
		}
		if pos == 0 && x != 0 || pos == 1 && x > 0x1f {
			return false
		}
		u.step = (u.step + 1) % 4
	default:
		return false
	}
	return true
}
