// Package uuid 为记录标识和翻译请求生成随机 UUID。
package uuid

import (
	"crypto/rand"
	"encoding/hex"
)

// New 生成小写、带连字符的 UUID v4。系统随机源失败时终止生成。
func New() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	var out [36]byte
	out[8], out[13], out[18], out[23] = '-', '-', '-', '-'
	hex.Encode(out[:8], raw[:4])
	hex.Encode(out[9:13], raw[4:6])
	hex.Encode(out[14:18], raw[6:8])
	hex.Encode(out[19:23], raw[8:10])
	hex.Encode(out[24:], raw[10:])
	return string(out[:])
}
