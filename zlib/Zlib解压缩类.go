package zlib

import "github.com/duolabmeng6/goefun/v2/internal/deflate"

// Zlib压缩数据 将输入压缩为至少 13 字节的 zlib 数据流。
//
// 输入不足 13 字节时跳过压缩，直接返回原切片和 nil。
func Zlib压缩数据(data []byte) ([]byte, error) {
	return deflate.Zlib.Encode(data)
}

// Zlib解压数据 还原长度至少为 13 字节的 zlib 数据流。
//
// 输入不足 13 字节时，即使是合法的 zlib 数据流也直接返回原切片和 nil。
// 其他输入若格式错误或校验失败，则返回 nil 和错误。
func Zlib解压数据(data []byte) ([]byte, error) {
	return deflate.Zlib.Decode(data)
}
