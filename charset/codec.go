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

	"github.com/duolabmeng6/goefun/v2/internal/bom"
)

// ErrUnknown 表示未注册的编码名称。
var ErrUnknown = errors.New("unknown codec")

// Codec 按名称提供编解码器。[NewReader] 还接受与预读标记对应的检测名称。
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

// marker 返回编解码名称对应的字节顺序标记，未定义时返回空串。
func marker(codec string) string {
	for _, mark := range bom.Marks {
		if mark.Key == codec {
			return mark.Prefix
		}
	}
	return ""
}

// NewReader 把预读的 data 和后续输入 r 依次解码为 UTF-8。r 应位于 data 之后。
//
// codec 可以是 [Codec] 中的键。若 data 含完整的字节顺序标记，也接受 [Mostlike] 对该标记返回的名称，
// 包括 utf8、utf16-le、utf16-be、utf32-le 和 utf32-be。只移除开头匹配的一个标记。
// 建议预读至少四字节，避免将 UTF-32LE 的前两字节误判为 UTF-16LE。未知名称返回 [ErrUnknown]。
func NewReader(r io.Reader, codec string, data []byte) (io.Reader, error) {
	c, ok := Codec[codec]
	if !ok {
		m := bom.Detect(data)
		if codec == "" || m.Name != codec {
			return nil, ErrUnknown
		}
		codec, c = m.Key, Codec[m.Key]
	}
	data = bytes.TrimPrefix(data, []byte(marker(codec)))
	input := r
	if len(data) > 0 {
		input = io.MultiReader(bytes.NewReader(data), r)
	}
	var decoder transform.Transformer
	switch {
	case c == encoding.Nop:
		// UTF-8 原样交付字节。只暴露 Read，防止 io.Copy 走上游的 WriteTo 绕过读取错误。
		return struct{ io.Reader }{input}, nil
	case c != nil:
		decoder = c.NewDecoder()
	case codec == "utf-32be":
		decoder = UTF32BE.NewDecoder()
	case codec == "utf-32le":
		decoder = UTF32LE.NewDecoder()
	default:
		return nil, ErrUnknown
	}
	return transform.NewReader(input, decoder), nil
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
