package charset

import (
	"bytes"
	"errors"
	"io"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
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
	c, ok := Codec[codec]
	if !ok {
		return nil, ErrUnknown
	}
	data = bytes.TrimPrefix(data, []byte(marker(codec)))
	return transform.NewReader(io.MultiReader(bytes.NewReader(data), r), c.NewDecoder()), nil
}

// NeWriter 创建把 UTF-8 转为指定编码并写入 w 的写入器。codec 必须是 [Codec] 中的键，未知名称返回 [ErrUnknown]。
//
// bom 为 true 时先写入支持的字节顺序标记，失败时返回写入错误。用完后应关闭返回的 [io.Closer] 以刷新缓冲区。
func NeWriter(w io.Writer, codec string, bom bool) (io.Writer, error) {
	c, ok := Codec[codec]
	if !ok {
		return nil, ErrUnknown
	}
	if bom {
		if prefix := marker(codec); prefix != "" {
			n, err := io.WriteString(w, prefix)
			if err != nil {
				return nil, err
			}
			if n != len(prefix) {
				return nil, io.ErrShortWrite
			}
		}
	}
	return transform.NewWriter(w, c.NewEncoder()), nil
}
