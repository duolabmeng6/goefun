package encrypt

import (
	"encoding/hex"
	"hash"
	"io"
	"os"
)

// 文件摘要 流式读取文件，返回小写十六进制摘要或打开、读取时的错误。
func 文件摘要(path string, h hash.Hash) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
