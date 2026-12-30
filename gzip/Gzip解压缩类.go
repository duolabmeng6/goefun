package gzip

import "github.com/duolabmeng6/goefun/v2/internal/deflate"

// Gzip压缩数据 把数据压缩为 gzip 格式，返回压缩结果和错误。
//
// 省略级别时使用默认压缩级别，否则使用第一个级别。无效的级别会返回错误。
func Gzip压缩数据(data []byte, level ...int) ([]byte, error) {
	return deflate.Gzip.Encode(data, level...)
}

// Gzip解压数据 在内存中还原 gzip 数据。头部、压缩内容或校验不正确时返回错误。
func Gzip解压数据(data []byte) ([]byte, error) {
	return deflate.Gzip.Decode(data)
}
