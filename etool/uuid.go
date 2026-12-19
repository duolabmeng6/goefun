package etool

import (
	_ "crypto/md5"
	"github.com/gogf/guuid"
	"github.com/teris-io/shortid"
)

// E取UUID 返回随机生成的第 4 版 UUID，文本包含四个连字符。底层随机源失败时可能 panic。
func E取UUID() string {
	return guuid.New().String()
}

// E取短Id 生成适合标识普通记录的短字符串。忽略生成错误，使用前应检查是否为空。
func E取短Id() string {
	s, _ := shortid.Generate()
	return s
}
