// Package intconv 为通用类型转换和字符串数组求和提供相同的整数截断规则。
package intconv

import (
	"bytes"
	"encoding/binary"
	"math"
	"strconv"
	"strings"
)

// Truncate 将浮点值向零截断，非有限值和越界值返回 0。
func Truncate(n float64) int64 {
	if n >= math.MinInt64 && n < 1<<63 {
		return int64(n)
	}
	return 0
}

// Parse 去掉首尾空白并将十进制文本向零截断，保留原有的十六进制浮点写法。
// 无效输入、非有限值和结果越界时返回 0。
func Parse(text string) int64 { return parse(strings.TrimSpace(text)) }

// ParseBytes 按 [Parse] 的规则截断字节切片，不保存输入。
func ParseBytes(data []byte) int64 { return parse(bytes.TrimSpace(data)) }

// parse 只处理去除首尾空白的文本和字节切片。
func parse[T string | []byte](text T) int64 {
	s := text
	negative := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		negative, s = s[0] == '-', s[1:]
	}
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		// 沿用原规则，十六进制文本还需含有点或 e、E，单独出现 p 不触发浮点解析。
		if !containsHexMark(s[2:]) {
			return 0
		}
		n, err := strconv.ParseFloat(string(text), 64)
		if err != nil {
			return 0
		}
		return Truncate(n)
	}

	// 去掉符号后，前 19 位十进制数字的值小于 10¹⁹，可完整放入 uint64。
	var significand uint64
	i := 0
	for ; i < min(len(s), 19); i++ {
		c := s[i] - '0'
		if c > 9 {
			break
		}
		significand = significand*10 + uint64(c)
	}
	if i == len(s) {
		return signed(significand, negative)
	}
	var decimalShift, exp, expSign int64
	var fraction, hasSeparator bool
	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			if expSign != 0 {
				exp = exp*10 + int64(c-'0')
				if exp > int64(len(s))+19 {
					return 0
				}
			} else if significand < 1e18 {
				significand = significand*10 + uint64(c-'0')
				if fraction {
					decimalShift--
				}
			} else {
				// 有效位已经填满，此后的整数位只移动小数点，小数位只需校验。
				n := digitPrefix(s[i+1:])
				i += n
				if !fraction {
					decimalShift += 1 + int64(n)
				}
			}
		case c == '_':
			if i == 0 || i+1 == len(s) || s[i-1]-'0' > 9 || s[i+1]-'0' > 9 {
				return 0
			}
			hasSeparator = true
		case c == '.' && !fraction && expSign == 0:
			fraction = true
		case (c == 'e' || c == 'E') && expSign == 0:
			expSign = 1
			if i+1 < len(s) && (s[i+1] == '-' || s[i+1] == '+') {
				i++
				if s[i] == '-' {
					expSign = -1
				}
			}
			if i+1 == len(s) {
				return 0
			}
		default:
			return 0
		}
	}
	if hasSeparator && !fraction && expSign == 0 {
		return 0
	}
	decimalShift += expSign * exp
	if decimalShift <= -19 || decimalShift >= 19 {
		return 0
	}
	if decimalShift < 0 {
		significand /= powers[-decimalShift]
	} else if decimalShift > 0 {
		// 移动后达到 10¹⁹ 必然越界。在相乘前判定，避免 uint64 回绕。
		if significand >= powers[19-decimalShift] {
			return 0
		}
		significand *= powers[decimalShift]
	}
	return signed(significand, negative)
}

// signed 检查截断后的绝对值并恢复符号，负数允许恰好为 2⁶³。
func signed(significand uint64, negative bool) int64 {
	if negative && significand <= 1<<63 {
		return -int64(significand)
	}
	if significand > math.MaxInt64 {
		return 0
	}
	return int64(significand)
}

// digitPrefix 返回连续十进制数字的字节数。
func digitPrefix[T string | []byte](s T) int {
	i := 0
	// 同时检查八个字节是否都在 '0' 到 '9' 之间，见 P164。
	const ones = 0x0101010101010101
	for i <= len(s)-8 {
		w := binary.LittleEndian.Uint64([]byte(s[i : i+8]))
		if (w|(w-0x30*ones)|(w+0x46*ones))&(0x80*ones) != 0 {
			break
		}
		i += 8
	}
	for i < len(s) && s[i]-'0' <= 9 {
		i++
	}
	return i
}

// powers 记录十的零次幂到十八次幂，最大项可放入 uint64。
var powers = [...]uint64{
	1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18,
}

// containsHexMark 判断十六进制前缀之后是否含有点、e 或 E。
func containsHexMark[T string | []byte](s T) bool {
	// 短输入逐字节判断。长输入由标准库批量查找，避免提前复制字节切片。
	if len(s) > 8 {
		switch v := any(s).(type) {
		case string:
			return strings.IndexByte(v, '.') >= 0 || strings.IndexByte(v, 'e') >= 0 || strings.IndexByte(v, 'E') >= 0
		case []byte:
			return bytes.IndexByte(v, '.') >= 0 || bytes.IndexByte(v, 'e') >= 0 || bytes.IndexByte(v, 'E') >= 0
		}
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '.' || s[i] == 'e' || s[i] == 'E' {
			return true
		}
	}
	return false
}
