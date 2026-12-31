// Package jsonname 转换紧凑 JSON 中的 ASCII 字段。
package jsonname

import "bytes"

// Apply 从紧凑 JSON 中的冒号回看键名，仅处理完整匹配的 ASCII 字段。输入必须是已经验证的紧凑 JSON。
// 无需改名时返回原切片。调用方不应修改输入或返回的切片。
func Apply(data []byte, camel bool) []byte {
	var out []byte
	start := 0
	for pos := 0; pos < len(data); {
		skip := bytes.IndexByte(data[pos:], ':')
		if skip < 0 {
			break
		}
		end := pos + skip - 1
		pos = end + 2
		if end < 3 || data[end] != '"' {
			continue
		}
		// 键以双引号开始，前面紧跟左花括号或逗号。忽略正文以及带转义的复合键。
		lo := end
		changed := false
		for lo > 0 {
			c := data[lo-1]
			if c != '_' && (c < '0' || c > '9') && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
				break
			}
			if camel && c == '_' || !camel && c >= 'A' && c <= 'Z' {
				changed = true
			}
			lo--
		}
		if lo < 2 || lo == end || data[lo-1] != '"' || (data[lo-2] != '{' && data[lo-2] != ',') {
			continue
		}
		if !changed && (!camel || data[lo] < 'A' || data[lo] > 'Z') {
			continue
		}
		if out == nil {
			size := len(data)
			if !camel && size < 1<<30 {
				size += size / 8
			}
			out = make([]byte, 0, size)
		}
		out = append(out, data[start:lo]...)
		out = appendField(out, data[lo:end], camel)
		start = end
	}
	if start == 0 {
		return data
	}
	return append(out, data[start:]...)
}

// appendField 追加字段名，保留连续大写字母的非重叠匹配规则。
func appendField(dst, key []byte, camel bool) []byte {
	first, next := len(dst), 1
	for i, c := range key {
		upper := 'A' <= c && c <= 'Z'
		if camel {
			switch {
			case c == '_':
				continue
			case len(dst) == first:
				if upper {
					c += 'a' - 'A'
				}
			case i > 0 && key[i-1] == '_' && 'a' <= c && c <= 'z':
				c -= 'a' - 'A'
			}
		} else if upper {
			if i >= next {
				dst = append(dst, '_')
				next = i + 2
			}
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}
