// Package bom 让编码检测、流式读取和文本转换共用一份字节顺序标记表。
package bom

// Mark 保存编解码器名称、检测器的历史名称和文件头字节。
type Mark struct{ Key, Name, Prefix string }

// Marks 按匹配优先级排列，只读。UTF-32LE 的标记必须排在它的前缀 UTF-16LE 前面。
var Marks = [...]Mark{
	{"utf-32le", "utf32-le", "\xff\xfe\x00\x00"},
	{"utf-32be", "utf32-be", "\x00\x00\xfe\xff"},
	{"utf-16le", "utf16-le", "\xff\xfe"},
	{"utf-16be", "utf16-be", "\xfe\xff"},
	{"utf-8", "utf8", "\xef\xbb\xbf"},
	{"gb18030", "gb18030", "\x84\x31\x95\x33"},
}

// Detect 返回输入起点的完整标记，未匹配时返回零值。
func Detect[T []byte | string](data T) Mark {
	for _, m := range Marks {
		if n := len(m.Prefix); len(data) >= n && string(data[:n]) == m.Prefix {
			return m
		}
	}
	return Mark{}
}
