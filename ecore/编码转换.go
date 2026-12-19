package ecore

import (
	"github.com/axgle/mahonia"
	"github.com/duolabmeng6/goefun/v2/src/chardet"
	"github.com/gogf/gf/v2/encoding/gbase64"
	"github.com/gogf/gf/v2/encoding/gurl"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// Base64编码 按标准 Base64 编码字节切片，必要时在末尾添加等号填充。
func Base64编码(data []byte) string {
	return gbase64.EncodeToString(data)
}

// Base64解码 将 Base64 文本还原为字符串。忽略解码错误，结果可能为空或不完整。
func Base64解码(data string) string {
	str, _ := gbase64.DecodeToString(data)
	return str
}

//HTML关键字编码
//将HTML中的关键字 &、"、'、<、> 转换成转义符 &amp;、&quot;、&apos;、&lt;、&gt;。
//参数<1>的名称为“HTML文本”，类型为“文本型（text）”。待编码的HTML文本。
//

//HTML关键字解码
//将转义的HTML中的转义符 &amp;、&quot;、&apos;、&lt;、&gt; 恢复成关键字 &、"、'、<、>。
//参数<1>的名称为“HTML文本”，类型为“文本型（text）”。待解码的HTML文本。
//

// URL编码 转义单个 URL 查询参数值。空格编码为加号，原有加号编码为 %2B。
func URL编码(str string) string {
	return gurl.Encode(str)
}

// URL解码 还原 URL 查询值中的百分号转义和加号，转义格式错误时返回空串。
func URL解码(str string) string {
	s, _ := gurl.Decode(str)
	return s
}

// URL解析 将 URL 拆分为由 component 位掩码指定的字段。解析失败时返回 nil。
//
// 传 -1 选择全部字段。可按位或组合 scheme 1、host 2、port 4、user 8、pass 16、path 32、query 64 和 fragment 128。
func URL解析(str string, component int) map[string]string {
	s, _ := gurl.ParseURL(str, component)
	return s
}

// E文本编码转换 按来源编码解码输入，再交给目标编码的解码器处理。
//
// 来源为空时尝试检测，检测结果与目标相同或不在 gbk、utf-8 中时返回原文本。未知编码可能导致 panic。
//
// 需要将 UTF-8 编码成 GBK 时请使用 [E编码_utf8到gbk]。
func E文本编码转换(str interface{}, 来源编码 string, 目标编码 string) string {
	if 来源编码 == "" {
		来源编码 = E编码_检测(E到文本(str))
		//如果编码是一致的那么就不需要转换了
		if 来源编码 == 目标编码 {
			return E到文本(str)
		}
		if !(来源编码 == "gbk" || 来源编码 == "utf-8") {
			return E到文本(str)
		}
	}
	srcDecoder := mahonia.NewDecoder(来源编码)
	desDecoder := mahonia.NewDecoder(目标编码)
	resStr := srcDecoder.ConvertString(E到文本(str))
	_, resBytes, _ := desDecoder.Translate(E到字节集(resStr), true)
	return E到文本(resBytes)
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
	return chardet.Mostlike(E到字节集(s))
}
