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
		// 只保留上一行的匹配长度。相同长度优先较早的第一串位置，其次为第二串位置。
		row := make([]int, len(b)+1)
		left, right, size := 0, 0, 0
		for i := 0; i < len(a); i++ {
			previous := 0
			for j := 0; j < len(b); j++ {
				current := row[j+1]
				row[j+1] = 0
				if a[i] == b[j] {
					row[j+1] = previous + 1
					if row[j+1] > size {
						size = row[j+1]
						left = i + 1 - size
						right = j + 1 - size
					}
				}
				previous = current
			}
		}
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
