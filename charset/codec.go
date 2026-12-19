package charset

import (
	"bytes"
	"errors"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	"io"
)

// ErrUnknown 表示未注册的编码名称。
var ErrUnknown = errors.New("unknown codec")

// Codec 按名称提供编解码器。读取器和写入器严格按这些名称查找。
var Codec = map[string]encoding.Encoding{
	"utf-8":    encoding.Nop,
	"utf-16be": unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM),
	"utf-16le": unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM),

	"hz-gb2312":   simplifiedchinese.HZGB2312,
	"gbk":         simplifiedchinese.GBK,
	"big5":        traditionalchinese.Big5,
	"gb18030":     simplifiedchinese.GB18030,
	"euc-kr":      korean.EUCKR,
	"euc-jp":      japanese.EUCJP,
	"iso-2022-jp": japanese.ISO2022JP,
	"shift-jis":   japanese.ShiftJIS,
}

// NewReader 依次解码预读的 data 和剩余输入 r，返回提供 UTF-8 字节的读取器。调用方应将 r 定位在 data 之后。
//
// codec 必须是 [Codec] 中的键，未知名称返回 [ErrUnknown]。只有 data 开头与编码匹配的字节顺序标记会被移除。
func NewReader(r io.Reader, codec string, data []byte) (io.Reader, error) {
	switch codec {
	case "utf-16be":
		if len(data) >= 2 && string(data[:2]) == "\xFE\xFF" {
			data = data[2:]
		}
	case "utf-16le":
		if len(data) >= 2 && string(data[:2]) == "\xFF\xFE" {
			data = data[2:]
		}
	case "utf-8":
		if len(data) >= 3 && string(data[:3]) == "\xEF\xBB\xBF" {
			data = data[3:]
		}
	case "utf-32be":
		if len(data) >= 4 && string(data[:4]) == "\x00\x00\xFE\xFF" {
			data = data[4:]
		}
	case "utf-32le":
		if len(data) >= 4 && string(data[:4]) == "\xFF\xFE\x00\x00" {
			data = data[4:]
		}
	case "gb18030":
		if len(data) >= 4 && string(data[:4]) == "\x84\x31\x95\x33" {
			data = data[4:]
		}
	}
	if c, ok := Codec[codec]; ok {
		return transform.NewReader(io.MultiReader(bytes.NewReader(data), r), c.NewDecoder()), nil
	} else {
		return nil, ErrUnknown
	}
}

// NeWriter 创建把 UTF-8 转为指定编码并写入 w 的写入器。codec 必须是 [Codec] 中的键，未知名称返回 [ErrUnknown]。
//
// bom 为 true 时先尝试写入支持的字节顺序标记，再查找编码器，写入标记的错误会被忽略。用完后应关闭返回的 [io.Closer] 以刷新缓冲区。
func NeWriter(w io.Writer, codec string, bom bool) (io.Writer, error) {
	if bom {
		switch codec {
		case "utf-16be":
			w.Write([]byte("\xFE\xFF"))
		case "utf-16le":
			w.Write([]byte("\xFF\xFE"))
		case "utf-8":
			w.Write([]byte("\xEF\xBB\xBF"))
		case "utf-32be":
			w.Write([]byte("\x00\x00\xFE\xFF"))
		case "utf-32le":
			w.Write([]byte("\xFF\xFE\x00\x00"))
		case "gb18030":
			w.Write([]byte("\x84\x31\x95\x33"))
		}
	}
	if c, ok := Codec[codec]; ok {
		return transform.NewWriter(w, c.NewEncoder()), nil
	} else {
		return nil, ErrUnknown
	}
}
