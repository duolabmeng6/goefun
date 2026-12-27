//go:build purego

package file

// 读取文件全文 在纯 Go 构建中按语言的字节切片到字符串转换规则复制内容。
func 读取文件全文(name string) string { return string(E读入文件(name)) }
