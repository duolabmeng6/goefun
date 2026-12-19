package etranslation

import "regexp"

// E内容语言类型检测 按字符集合推断区域标识。依次检查日文假名、汉字和韩文，分别返回 ja_JP、zh_CN、ko_KR，其他输入含空串返回 en_US。
//
// 此方法按字符匹配，无法可靠区分只含汉字的日文与中文。
func E内容语言类型检测(text string) string {
	// 匹配日文
	if regexp.MustCompile(`[\p{Hiragana}\p{Katakana}]`).MatchString(text) {
		return "ja_JP"
	}
	// 匹配中文
	if regexp.MustCompile(`[\p{Han}]`).MatchString(text) {
		return "zh_CN"
	}
	// 匹配韩文
	if regexp.MustCompile(`[\p{Hangul}]`).MatchString(text) {
		return "ko_KR"
	}

	// 匹配英文和其他语言
	return "en_US"
}

// E简写转中文 将 zh_CN、en_US、ja_JP 和 ko_KR 转为中文语言名，其他值默认返回“英文”。
func E简写转中文(abbreviation string) string {
	switch abbreviation {
	case "zh_CN":
		return "中文"
	case "en_US":
		return "英文"
	case "ja_JP":
		return "日文"
	case "ko_KR":
		return "韩文"
	default:
		return "英文"
	}
}
