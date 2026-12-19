package encrypt

import (
	"github.com/gogf/gf/crypto/gmd5"
	"github.com/gogf/gf/util/gconv"
)

// Md5加密 将输入转为字节后计算 MD5，返回小写十六进制摘要及错误。仅用于兼容已有校验值。
func Md5加密(data interface{}) (encrypt string, err error) {
	return gmd5.EncryptBytes(gconv.Bytes(data))
}

// Md5加密从文件 读取指定路径的文件并返回小写十六进制 MD5 摘要。无法打开文件时返回错误。
func Md5加密从文件(path string) (encrypt string, err error) {
	return gmd5.EncryptFile(path)
}
