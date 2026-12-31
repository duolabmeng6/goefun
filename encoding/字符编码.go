package encoding

import (
	"io"
	"strings"

	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/bom"
	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// transcode 小段直接转换。长文本流入最终字符串，避免整份复制输入和输出。
func transcode(t transform.Transformer, s string, decode bool) (string, error) {
	if len(s) <= 4096 {
		data, _, err := transform.Bytes(t, []byte(s))
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	size := len(s)
	// GBK 的两个字节常转为三个 UTF-8 字节。控制额外预留，超出时由 Builder 扩容。
	if decode && size <= 64<<20 {
		size += size / 2
	}
	var out strings.Builder
	out.Grow(size)
	in := transform.NewReader(strings.NewReader(s), t)
	if _, err := io.CopyBuffer(&out, in, make([]byte, 2048)); err != nil {
		return "", err
	}
	return out.String(), nil
}

// E文本编码转换 将来源编码的原始字节转换为目标编码，字符串保存目标字节。
// 来源留空时自动检测。来源名称与文件头一致时，先移除一个字节顺序标记再转换。
// 名称相同、编码未知或转换失败时返回原文。
func E文本编码转换(str any, 来源编码, 目标编码 string) string {
	raw := convert.E到文本(str)
	if 来源编码 == "" {
		来源编码 = charset.MostlikeString(raw)
	}
	if strings.EqualFold(来源编码, 目标编码) || 来源编码 == "" || 目标编码 == "" {
		return raw
	}
	dst, err := htmlindex.Get(目标编码)
	if err != nil {
		return raw
	}
	data := raw
	var decoder transform.Transformer
	if m := bom.Detect(raw); m.Name != "" && (strings.EqualFold(来源编码, m.Name) || strings.EqualFold(来源编码, m.Key)) {
		来源编码, data = m.Key, raw[len(m.Prefix):]
		switch m.Key {
		case "utf-32be":
			decoder = charset.UTF32BE.NewDecoder()
		case "utf-32le":
			decoder = charset.UTF32LE.NewDecoder()
		}
	}
	if decoder == nil {
		src, err := htmlindex.Get(来源编码)
		if err != nil {
			return raw
		}
		if src != unicode.UTF8 || !utf8scan.ValidString(data) {
			decoder = src.NewDecoder()
		}
	}
	if decoder != nil {
		data, err = transcode(decoder, data, true)
		if err != nil {
			return raw
		}
	}
	if dst == unicode.UTF8 {
		return data
	}
	result, err := transcode(dst.NewEncoder(), data, false)
	if err != nil {
		return raw
	}
	return result
}

// E编码_是否为gbk 报告检测器是否把数据识别为 GBK。短文本和多种编码都有效的内容可能被误判。
func E编码_是否为gbk(data []byte) bool {
	return E编码_检测(data) == "gbk"
}

// E编码_是否为utf8 报告检测器是否把数据识别为 UTF-8，包括带字节顺序标记的输入。短样本可能误判。
func E编码_是否为utf8(data []byte) bool {
	name := E编码_检测(data)
	return name == "utf-8" || name == "utf8"
}

// E编码_utf8到gbk 将 UTF-8 文本编码为存放 GBK 字节的字符串。忽略编码错误，遇到无法表示的字符时可能丢失数据。
func E编码_utf8到gbk(str string) string {
	gbkData, _ := transcode(simplifiedchinese.GBK.NewEncoder(), str, false)
	return gbkData
}

// E编码_gbk到utf8 把字符串中的 GBK 字节解码为 UTF-8 文本。忽略解码错误，非法序列可能变为替换字符。
func E编码_gbk到utf8(str string) string {
	gbkData, _ := transcode(simplifiedchinese.GBK.NewDecoder(), str, true)
	return gbkData
}

// E编码_检测 根据输入字节推测字符编码，返回检测器选出的名称。短样本的结果可能不准确。
func E编码_检测(s interface{}) string {
	if text, ok := s.(string); ok {
		return charset.MostlikeString(text)
	}
	return charset.Mostlike(convert.E到字节集(s))
}
