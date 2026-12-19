// Package etext 提供按 Unicode 码点计数的易语言风格文本操作。
// 为兼容 ecore，正向查找返回从 1 开始的位置，倒找和截取使用从 0 开始的偏移。
package etext

import (
	"strings"
	"unicode/utf8"
)

// E取文本长度 返回文本的 Unicode 码点数。一个组合字符可能包含多个码点。
func E取文本长度(文本 string) int64 {
	return int64(utf8.RuneCountInString(文本))
}

// E取文本左边 从左侧取指定数目的码点。数目非正时返回空串，超过文本长度时返回全文。
func E取文本左边(文本 string, 数目 int64) string {
	return E取文本中间(文本, 0, 数目)
}

// E取文本右边 从右侧取指定数目的码点。数目非正时返回空串，超过文本长度时返回全文。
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

// E取文本中间 从指定的码点偏移开始截取文本，首个码点的偏移为 0。
//
// 负起点按 0 处理。数目非正或起点超出文本时返回空串，长度超过剩余文本时截到末尾。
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

// E寻找文本 返回首次匹配的码点位置，从 1 开始计数，未找到返回 -1。
//
// 起始位置小于 1 时从头查找。空子串可匹配到末尾后一位。忽略大小写时先将双方转为小写。将结果传给 [E取文本中间] 前，先判断是否命中，再减 1。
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

// E倒找文本 返回搜索范围内最后一次匹配的码点偏移，从 0 开始计数，未找到返回 -1。
//
// 起始搜寻位置指定从头起算的搜索长度，小于 1 或超过全文长度时搜索全文。空子串返回搜索长度。忽略大小写时先将双方转为小写。偏移可直接用于 [E取文本中间]。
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

// runes 将文本和子文本转成码点切片，fold 为真时先统一为小写。
func runes(s, sub string, fold bool) ([]rune, []rune) {
	if fold {
		s, sub = strings.ToLower(s), strings.ToLower(sub)
	}
	return []rune(s), []rune(sub)
}

// prefix 检查 r 是否以 sub 开头。调用者保证 r 的长度至少为 sub 的长度。
func prefix(r, sub []rune) bool {
	for j, c := range sub {
		if r[j] != c {
			return false
		}
	}
	return true
}
