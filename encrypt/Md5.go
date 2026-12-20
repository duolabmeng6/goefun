package encrypt

import (
	"crypto/md5"
	"encoding/hex"

	"github.com/duolabmeng6/goefun/v2/internal/legacybytes"
)

// Md5加密 将输入转为字节后计算 MD5，返回小写十六进制摘要及错误。仅用于兼容已有校验值。
//
// 字符串和字节切片直接参与计算，nil 视为空数据。int 和 uint 按上界选取宽度，负 int 只取低字节。
// 定宽数值按小端序编码，无法二进制编码的值及空指针按 %v 格式转成文本。
func Md5加密(data interface{}) (encrypt string, err error) {
	h := md5.New()
	if _, err = h.Write(legacybytes.Encode(data)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Md5加密从文件 读取指定路径的文件并返回小写十六进制 MD5 摘要。无法打开或读取文件时返回错误。
func Md5加密从文件(path string) (encrypt string, err error) {
	return 文件摘要(path, md5.New())
}
