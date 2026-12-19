package charset

import (
	"encoding/binary"
	unicode8 "unicode/utf8"

	"golang.org/x/text/encoding/unicode/utf32"
	"golang.org/x/text/transform"
)

var (
	// UTF32BE 提供大端 UTF-32 编解码器工厂，未注册到 [Codec]。
	UTF32BE = &utf32be{}
	// UTF32LE 提供小端 UTF-32 编解码器工厂，未注册到 [Codec]。
	UTF32LE = &utf32le{}
)

type utf32be struct{}
type utf32le struct{}

// NewDecoder 创建独立的 UTF-32BE 到 UTF-8 的解码器。
func (utf32be) NewDecoder() transform.Transformer {
	return decode32{order: binary.BigEndian}
}

// NewEncoder 创建不添加字节序标记的 UTF-32BE 编码器，输入应为 UTF-8。
func (utf32be) NewEncoder() transform.Transformer {
	return utf32.UTF32(utf32.BigEndian, utf32.IgnoreBOM).NewEncoder()
}

// NewDecoder 创建独立的 UTF-32LE 到 UTF-8 的解码器。
func (utf32le) NewDecoder() transform.Transformer {
	return decode32{order: binary.LittleEndian}
}

// NewEncoder 创建不添加字节序标记的 UTF-32LE 编码器，输入应为 UTF-8。
func (utf32le) NewEncoder() transform.Transformer {
	return utf32.UTF32(utf32.LittleEndian, utf32.IgnoreBOM).NewEncoder()
}

// decode32 按指定字节序逐个解码，不保留已消费的输入或已交付的输出。
type decode32 struct {
	transform.NopResetter
	order binary.ByteOrder
}

// Transform 仅消费能完整写入的码点。未结束的短片段留给下一次调用，
// 流末尾的残余字节按历史约定每字节写入一个 U+FFFD。
func (d decode32) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	for nSrc < len(src) {
		r, size := unicode8.RuneError, 1
		if len(src)-nSrc >= 4 {
			r, size = rune(d.order.Uint32(src[nSrc:])), 4
			if !unicode8.ValidRune(r) {
				r = unicode8.RuneError
			}
		} else if !atEOF {
			return nDst, nSrc, transform.ErrShortSrc
		}
		if len(dst)-nDst < unicode8.RuneLen(r) {
			return nDst, nSrc, transform.ErrShortDst
		}
		nDst += unicode8.EncodeRune(dst[nDst:], r)
		nSrc += size
	}
	return nDst, nSrc, nil
}
