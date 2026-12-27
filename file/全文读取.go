//go:build !purego

package file

import "unsafe"

// 读取文件全文 将这一次读取独占的缓冲区交给返回字符串。不能借用调用者、文件号或缓冲池的可修改切片。
func 读取文件全文(name string) string {
	data := E读入文件(name)
	// 空文件、小文件或中途只读到一部分时，避免字符串长期保留过大的备用容量。
	if len(data) == 0 || cap(data)-len(data) > len(data)/4 {
		return string(data)
	}
	// E读入文件 直接调用 os.ReadFile。这里是 data 的唯一持有者，此后再无写入或复用。
	return unsafe.String(unsafe.SliceData(data), len(data))
}
