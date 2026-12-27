//go:build purego

package file

// 借用数值字节 在纯 Go 构建中不创建内存视图，按元素读写小端字节。
func 借用数值字节(any) ([]byte, bool) { return nil, false }

// 尝试读数值 在纯 Go 构建中使用通用解码路径。
func 尝试读数值(*打开项, int, any) (handled, ok bool) { return false, false }
