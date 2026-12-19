// Package ezlib 在内存中处理 zlib 格式的数据。
//
// 输入少于 13 字节时，[Zlib压缩数据] 和 [Zlib解压数据] 都会直接返回原切片和 nil。
package ezlib
