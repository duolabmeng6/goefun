//go:build !linux

package file

import "os"

// 磁盘长度 通过已打开的文件查询当前字节数，路径被替换后仍查询原文件。
func 磁盘长度(f *os.File) (int64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
