package text

import (
	"strings"

	"github.com/duolabmeng6/goefun/v3/random"
)

// 随机文本 从给定码点表中有放回地抽样，空表或非正长度返回空串。
func 随机文本(字符表 string, 长度 int) string {
	if 字符表 == "" || 长度 <= 0 {
		return ""
	}
	候选 := []rune(字符表)
	var out strings.Builder
	for i := 0; i < 长度; i++ {
		out.WriteRune(候选[random.E取随机数(0, len(候选)-1)])
	}
	return out.String()
}

// 最长公共片段 返回最长连续匹配在两串中的字节起点和长度。
// 同长时优先第一串起点较早的匹配，再优先第二串起点较早的匹配。
func 最长公共片段(a, b string) (left, right, size int) {
	swapped := len(a) > len(b)
	if swapped {
		a, b = b, a
	}
	for groupStart, need := 0, 1; groupStart <= len(a)-need; {
		anchor, anchorEnd := groupStart+(need-1)/2, groupStart+need
		for hit := 0; ; hit++ {
			offset := strings.Index(b[hit:], a[anchor:anchorEnd])
			if offset < 0 {
				break
			}
			hit += offset
			x, y := anchor, hit
			for x > groupStart && y > 0 && a[x-1] == b[y-1] {
				x--
				y--
			}
			length := anchorEnd - x
			for length < len(a)-x && length < len(b)-y && a[x+length] == b[y+length] {
				length++
			}
			atGroupStart := x == groupStart
			if swapped {
				x, y = y, x
			}
			if length > size || length == size && (x < left || x == left && y < right) {
				left, right, size = x, y, length
				anchorEnd = groupStart + length
				if atGroupStart {
					if anchorEnd == len(a) {
						return
					}
					anchorEnd++
				}
			}
		}
		groupStart = anchor + 1
		need = size + 1
		canImproveTie := swapped && left > 0
		if canImproveTie {
			need = size
		}
	}
	return
}

// 相同字节数 取最长公共连续片段，再分别匹配它左侧和右侧的剩余内容。
// 使用显式栈避免大量零散匹配造成调用栈递归过深。
func 相同字节数(first, second string) int {
	type pair struct{ a, b string }
	stack := []pair{{first, second}}
	total := 0
	for len(stack) > 0 {
		part := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		a, b := part.a, part.b
		if a == b {
			total += len(a)
			continue
		}
		if len(a) == 0 || len(b) == 0 {
			continue
		}
		left, right, size := 最长公共片段(a, b)
		if size == 0 {
			continue
		}
		total += size
		if left > 0 && right > 0 {
			stack = append(stack, pair{a[:left], b[:right]})
		}
		if left+size < len(a) && right+size < len(b) {
			stack = append(stack, pair{a[left+size:], b[right+size:]})
		}
	}
	return total
}
