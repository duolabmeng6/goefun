package encrypt

import (
	"hash/crc32"

	"github.com/duolabmeng6/goefun/v3/internal/legacybytes"
)

// Crc32加密 按 IEEE 多项式计算输入字节的 CRC-32 校验值。输入编码规则见 [Md5加密]。适合检测传输中的意外错误。
func Crc32加密(v interface{}) uint32 {
	return crc32.ChecksumIEEE(legacybytes.Encode(v))
}
