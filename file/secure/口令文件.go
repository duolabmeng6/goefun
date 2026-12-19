// Package secure 用 PBKDF2 将口令派生为文件密钥。读写、定位和关闭使用 file 或 core 的文件号命令。
package secure

import (
	"crypto/sha256"

	"github.com/duolabmeng6/goefun/v3/file"
	"golang.org/x/crypto/pbkdf2"
)

// E打开加密文件 用非空口令打开 GoEfun 加密文件，失败返回 0。明文区长度可省略，单位为字节。
//
// 每个新文件独立生成随机盐，使用 600000 次 PBKDF2-HMAC-SHA256 派生密钥。
// 明文区也会校验完整性。重新打开时须使用原口令和相同的明文区长度。
// 仅支持 [file.E打开加密文件] 的格式和容量范围。请使用足够长的随机口令并妥善保管。
func E打开加密文件(文件名 string, 打开方式, 共享方式 int, 文件密码 string, 明文区长度 ...int) int {
	if 文件密码 == "" {
		return 0
	}
	return file.E打开加密文件(文件名, 打开方式, 共享方式, func(salt [16]byte) [32]byte {
		return [32]byte(pbkdf2.Key([]byte(文件密码), salt[:], 600000, 32, sha256.New))
	}, 明文区长度...)
}
