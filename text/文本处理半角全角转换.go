package text

import (
	"strings"
	"unicode/utf8"
)

// 每一行从连续的半角码点起算。正向、反向转换共用一份对应表。
var 宽度对应 = []struct {
	半角起点 rune
	全角字符 string
}{
	{0x00A2, "￠￡"},
	{0x00A5, "￥￤"},
	{0x00AC, "￢"},
	{0x00AF, "￣"},
	{0x20A9, "￦"},
	{0x2985, "｟｠"},
	{0xFF61, "。「」、・ヲァィゥェォャュョッーアイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワン゛゜"},
	{0xFFA0, "\u3164ㄱㄲㄳㄴㄵㄶㄷㄸㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅃㅄㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ"},
	{0xFFC2, "ㅏㅐㅑㅒㅓㅔ"},
	{0xFFCA, "ㅕㅖㅗㅘㅙㅚ"},
	{0xFFD2, "ㅛㅜㅝㅞㅟㅠ"},
	{0xFFDA, "ㅡㅢㅣ"},
	{0xFFE8, "│←↑→↓■○"},
}

// isSBC 判断码点是否在内置的半角字符范围内，包含 ASCII 控制字符。
func isSBC(c rune) bool { return c <= 0x1f || toSBC(c) != c }

// toDBC 将内置映射中的全角码点转为半角，包括空格和假名。
func toDBC(c rune) rune {
	if c == '　' {
		return ' '
	}
	if c >= 0xFF01 && c <= 0xFF5E {
		return toASCIIDBC(c)
	}
	for _, row := range 宽度对应 {
		if i := strings.IndexRune(row.全角字符, c); i >= 0 {
			return row.半角起点 + rune(utf8.RuneCountInString(row.全角字符[:i]))
		}
	}
	return c
}

// toSBC 将内置映射中的半角码点转为全角，保留没有映射的字符。
func toSBC(c rune) rune {
	if c <= 0x7e {
		return toASCIISBC(c)
	}
	for _, row := range 宽度对应 {
		if c < row.半角起点 {
			break
		}
		index := row.半角起点
		for _, v := range row.全角字符 {
			if c == index {
				return v
			}
			index++
		}
	}
	return c
}

// toASCIIDBC 将全角 ASCII 可见字符转换为半角，保留全角空格。
func toASCIIDBC(r rune) rune {
	if r >= 0xFF01 && r <= 0xFF5E {
		return r - 0xFEE0
	}
	return r
}

// toASCIISBC 将 ASCII 空格和可见字符转换为全角。
func toASCIISBC(r rune) rune {
	if r == ' ' {
		return '　'
	}
	if r >= '!' && r <= '~' {
		return r + 0xFEE0
	}
	return r
}
