package encrypt

import (
	"github.com/gogf/gf/util/gconv"
	"hash/crc32"
)

// Crc32加密 按 IEEE 多项式计算输入字节的 CRC-32 校验值。适合检测传输中的意外错误。
func Crc32加密(v interface{}) uint32 {
	return crc32.ChecksumIEEE(gconv.Bytes(v))
}
