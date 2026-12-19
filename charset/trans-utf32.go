package charset

import (
	"golang.org/x/text/transform"
	. "unicode/utf8"
)

var (
	// UTF32BE 提供大端 UTF-32 编解码器工厂，未注册到 [Codec]。
	UTF32BE = &utf32be{}
	// UTF32LE 提供小端 UTF-32 编解码器工厂，未注册到 [Codec]。
	UTF32LE = &utf32le{}
)

type u32bt8 struct {
	hold []byte
}

// Transform 将 UTF-32BE 转为 UTF-8，返回写入和消耗的字节数。目标空间不足时保留余下输出，处理新输入前须重置。
func (u *u32bt8) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	ld, ls := len(dst), len(src)
	us := []rune{}
	for nSrc < ls {
		if nSrc+3 >= ls {
			if !atEOF {
				err = transform.ErrShortSrc
				break
			}
			us = append(us, 0xFFFD)
			nSrc++
		} else {
			a := src[nSrc]
			nSrc++
			b := src[nSrc]
			nSrc++
			c := src[nSrc]
			nSrc++
			d := src[nSrc]
			nSrc++
			us = append(us, (rune(a)<<24)|(rune(b)<<16)|(rune(c)<<8)|rune(d))
		}
	}
	if l := len(us); l > 0 {
		u.hold = append(u.hold, string(us)...)
	}
	lu := len(u.hold)
	copy(dst, u.hold)
	if lu > ld {
		u.hold = u.hold[ld:]
		return ld, nSrc, transform.ErrShortDst
	}
	nDst = lu
	return
}

// Reset 清除前一次转换保留的输出，以便重新处理独立的输入。
func (u *u32bt8) Reset() {
	u.hold = nil
}

type u32lt8 struct {
	hold []byte
}

// Transform 将 UTF-32LE 转为 UTF-8，返回写入和消耗的字节数。目标空间不足时保留余下输出，处理新输入前须重置。
func (u *u32lt8) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	ld, ls := len(dst), len(src)
	us := []rune{}
	for nSrc < ls {
		if nSrc+3 >= ls {
			if !atEOF {
				err = transform.ErrShortSrc
				break
			}
			us = append(us, 0xFFFD)
			nSrc++
		} else {
			a := src[nSrc]
			nSrc++
			b := src[nSrc]
			nSrc++
			c := src[nSrc]
			nSrc++
			d := src[nSrc]
			nSrc++
			us = append(us, (rune(d)<<24)|(rune(c)<<16)|(rune(b)<<8)|rune(a))
		}
	}
	if l := len(us); l > 0 {
		u.hold = append(u.hold, string(us)...)
	}
	lu := len(u.hold)
	copy(dst, u.hold)
	if lu > ld {
		u.hold = u.hold[ld:]
		return ld, nSrc, transform.ErrShortDst
	}
	nDst = lu
	return
}

// Reset 清除前一次转换保留的输出，以便重新处理独立的输入。
func (u *u32lt8) Reset() {
	u.hold = nil
}

type u8t32b struct {
	hold []byte
}

// Transform 将 UTF-8 转为 UTF-32BE，返回写入和消耗的字节数。目标空间不足时保留余下输出，处理新输入前须重置。
func (u *u8t32b) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	ld, ls := len(dst), len(src)
	rs := []rune{}
	for nSrc < ls {
		r, n := DecodeRune(src[nSrc:])
		if n == 1 && r == 0xFFFD {
			if nSrc+1 >= ls {
				if !atEOF {
					err = transform.ErrShortSrc
					break
				}
			}
		}
		rs = append(rs, r)
		nSrc += n
	}
	for _, r := range rs {
		a := byte((r >> 0x18) & 255)
		b := byte((r >> 0x10) & 255)
		c := byte((r >> 0x08) & 255)
		d := byte((r >> 0x00) & 255)
		u.hold = append(u.hold, a, b, c, d)
	}
	lu := len(u.hold)
	copy(dst, u.hold)
	if lu > ld {
		u.hold = u.hold[ld:]
		return ld, nSrc, transform.ErrShortDst
	}
	nDst = lu
	return
}

// Reset 清除前一次转换保留的输出，以便重新处理独立的输入。
func (u *u8t32b) Reset() {
	u.hold = nil
}

type u8t32l struct {
	hold []byte
}

// Transform 将 UTF-8 转为 UTF-32LE，返回写入和消耗的字节数。目标空间不足时保留余下输出，处理新输入前须重置。
func (u *u8t32l) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {
	ld, ls := len(dst), len(src)
	rs := []rune{}
	for nSrc < ls {
		r, n := DecodeRune(src[nSrc:])
		if n == 1 && r == 0xFFFD {
			if nSrc+1 >= ls {
				if !atEOF {
					err = transform.ErrShortSrc
					break
				}
			}
		}
		rs = append(rs, r)
		nSrc += n
	}
	for _, r := range rs {
		a := byte((r >> 0x18) & 255)
		b := byte((r >> 0x10) & 255)
		c := byte((r >> 0x08) & 255)
		d := byte((r >> 0x00) & 255)
		u.hold = append(u.hold, d, c, b, a)
	}
	lu := len(u.hold)
	copy(dst, u.hold)
	if lu > ld {
		u.hold = u.hold[ld:]
		return ld, nSrc, transform.ErrShortDst
	}
	nDst = lu
	return
}

// Reset 清除前一次转换保留的输出，以便重新处理独立的输入。
func (u *u8t32l) Reset() {
	u.hold = nil
}

type utf32le struct{}

// NewDecoder 创建独立的 UTF-32LE 到 UTF-8 的解码器。
func (u utf32le) NewDecoder() transform.Transformer {
	return new(u32lt8)
}

// NewEncoder 创建独立的 UTF-32LE 编码器，输入应为 UTF-8。
func (u utf32le) NewEncoder() transform.Transformer {
	return new(u8t32l)
}

type utf32be struct{}

// NewDecoder 创建独立的 UTF-32BE 到 UTF-8 的解码器。
func (u utf32be) NewDecoder() transform.Transformer {
	return new(u32bt8)
}

// NewEncoder 创建独立的 UTF-32BE 编码器，输入应为 UTF-8。
func (u utf32be) NewEncoder() transform.Transformer {
	return new(u8t32b)
}
