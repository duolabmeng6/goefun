package charset

// marks 让检测、去标记和写入共用同一张表。UTF-32LE 必须先于前缀相同的 UTF-16LE。
var marks = []struct{ key, name, prefix string }{
	{"utf-32le", "utf32-le", "\xff\xfe\x00\x00"},
	{"utf-32be", "utf32-be", "\x00\x00\xfe\xff"},
	{"utf-16le", "utf16-le", "\xff\xfe"},
	{"utf-16be", "utf16-be", "\xfe\xff"},
	{"utf-8", "utf8", "\xef\xbb\xbf"},
	{"gb18030", "gb18030", "\x84\x31\x95\x33"},
}

// checkbom 检查起始字节中的编码标记，匹配时返回历史名称，未匹配则返回空串。
func checkbom[T []byte | string](data T) string {
	for _, mark := range marks {
		if n := len(mark.prefix); len(data) >= n && string(data[:n]) == mark.prefix {
			return mark.name
		}
	}
	return ""
}

// marker 返回编解码名称对应的字节顺序标记，未定义时返回空串。
func marker(codec string) string {
	for _, mark := range marks {
		if mark.key == codec {
			return mark.prefix
		}
	}
	return ""
}
