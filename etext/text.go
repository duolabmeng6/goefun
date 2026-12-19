// Package etext 提供按 Unicode 码点计数的易语言风格文本操作。
// 为兼容 ecore，正向查找返回从 1 开始的位置，倒找和截取使用从 0 开始的偏移。
package etext

import (
	"strings"
	"unicode/utf8"
)

// E取文本长度 返回码点数，组合字符可能占多个码点。
func E取文本长度(文本 string) int64 {
	return int64(utf8.RuneCountInString(文本))
}

// E取文本左边 最多取左侧指定数目的码点，非正数返回空文本。
func E取文本左边(文本 string, 数目 int64) string {
	return E取文本中间(文本, 0, 数目)
}

// E取文本右边 最多取右侧指定数目的码点，非正数返回空文本。
func E取文本右边(文本 string, 数目 int64) string {
	if 数目 <= 0 {
		return ""
	}
	r := []rune(文本)
	start := int64(len(r)) - 数目
	if start < 0 {
		start = 0
	}
	return string(r[start:])
}

// E取文本中间 从偏移 0 开始，负起点按 0 处理，超长截到末尾。
func E取文本中间(文本 string, 起始位置, 数目 int64) string {
	if 数目 <= 0 {
		return ""
	}
	if 起始位置 < 0 {
		起始位置 = 0
	}
	r := []rune(文本)
	remaining := int64(len(r)) - 起始位置
	if remaining <= 0 {
		return ""
	}
	if 数目 > remaining {
		数目 = remaining
	}
	return string(r[起始位置 : 起始位置+数目])
}

// E寻找文本 从第 1 个码点起计数，返回首次匹配的位置，未找到返回 -1。
func E寻找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	if 起始搜寻位置 < 1 {
		起始搜寻位置 = 1
	}
	r, sub := runes(文本, 子文本, 是否不区分大小写)
	for i := 起始搜寻位置 - 1; i <= len(r)-len(sub); i++ {
		if prefix(r[i:], sub) {
			return i + 1
		}
	}
	return -1
}

// E倒找文本 在前 N 个码点中倒找。N 小于 1 或超长时搜索全文。
// 返回匹配开头从 0 开始的偏移，未找到返回 -1。
func E倒找文本(文本, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int {
	r, sub := runes(文本, 子文本, 是否不区分大小写)
	if 起始搜寻位置 < 1 || 起始搜寻位置 > len(r) {
		起始搜寻位置 = len(r)
	}
	for i := 起始搜寻位置 - len(sub); i >= 0; i-- {
		if prefix(r[i:], sub) {
			return i
		}
	}
	return -1
}

func runes(s, sub string, fold bool) ([]rune, []rune) {
	if fold {
		s, sub = strings.ToLower(s), strings.ToLower(sub)
	}
	return []rune(s), []rune(sub)
}

// 调用方已限制起点，保证剩余长度足够。
func prefix(r, sub []rune) bool {
	for j, c := range sub {
		if r[j] != c {
			return false
		}
	}
	return true
}
