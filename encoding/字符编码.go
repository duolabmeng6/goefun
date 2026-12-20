package encoding

import (
	"strings"

	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/convert"
)

// E文本编码转换 将来源编码的原始字节转换为目标编码，结果字符串存放目标字节。
// 来源留空时先尝试检测。编码相同、未知或转换失败时返回原文本。
func E文本编码转换(str any, 来源编码, 目标编码 string) string {
	raw := convert.E到文本(str)
	if 来源编码 == "" {
		来源编码 = charset.MostlikeString(raw)
	}
	if strings.EqualFold(来源编码, 目标编码) || 来源编码 == "" || 目标编码 == "" {
		return raw
	}
	src, err := htmlindex.Get(来源编码)
	if err != nil {
		return raw
	}
	dst, err := htmlindex.Get(目标编码)
	if err != nil {
		return raw
	}
	decoded, err := src.NewDecoder().String(raw)
	if err != nil {
		return raw
	}
	result, err := dst.NewEncoder().String(decoded)
	if err != nil {
		return raw
	}
	return result
}

// E编码_是否为gbk 报告检测器是否把数据识别为 GBK。短文本和多种编码都有效的内容可能被误判。
func E编码_是否为gbk(data []byte) bool {
	return E编码_检测(data) == "gbk"
}

// E编码_是否为utf8 报告检测器是否把数据识别为 UTF-8，结果受样本内容影响。
func E编码_是否为utf8(data []byte) bool {
	return E编码_检测(data) == "utf-8"
}

// E编码_utf8到gbk 将 UTF-8 文本编码为存放 GBK 字节的字符串。忽略编码错误，遇到无法表示的字符时可能丢失数据。
func E编码_utf8到gbk(str string) string {
	gbkData, _ := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(str)) //使用官方库将utf-8转换为gbk
	return string(gbkData)
}

// E编码_gbk到utf8 把字符串中的 GBK 字节解码为 UTF-8 文本。忽略解码错误，非法序列可能变为替换字符。
func E编码_gbk到utf8(str string) string {
	gbkData, _ := simplifiedchinese.GBK.NewDecoder().Bytes([]byte(str))
	return string(gbkData)
}

// E编码_检测 根据输入字节推测字符编码，返回检测器选出的名称。短样本的结果可能不准确。
func E编码_检测(s interface{}) string {
	if text, ok := s.(string); ok {
		return charset.MostlikeString(text)
	}
	return charset.Mostlike(convert.E到字节集(s))
}
