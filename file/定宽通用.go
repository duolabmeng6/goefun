//go:build purego

package file

// 数值写入源 在纯 Go 构建中由标准库编码所有数值字段。
func 数值写入源(any) ([]byte, bool) { return nil, false }

// 尝试读数值 在纯 Go 构建中使用通用解码路径。
func 尝试读数值(*打开项, int, any) (handled, ok bool) { return false, false }
