package middleware

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v2/internal/jsonname"
)

// ResponseWriterWrapper 同时缓存并转发响应，调用方须提供非 nil 的 Body 与 ResponseWriter。
type ResponseWriterWrapper struct {
	gin.ResponseWriter
	Body      *bytes.Buffer // 缓存
	CamelCase bool          // 真驼峰 假下划线
}

// Write 向缓存和响应写入字节。响应类型为 application/json 时先解析完整 JSON 并按 CamelCase 转换键名。
//
// 保留原始数字文本。解析失败时不写入并返回错误。响应头未发出时同步修正已有的 Content-Length。
// 返回的字节数按转换后的数据计算，不能分段写入 JSON。
func (w ResponseWriterWrapper) Write(b []byte) (int, error) {
	if strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		raw, err := formatJSON(b)
		if err != nil {
			return 0, err
		}
		b = jsonname.Apply(raw, w.CamelCase)
		if h := w.Header(); h.Get("Content-Length") != "" && !w.Written() {
			h.Set("Content-Length", strconv.Itoa(len(b)))
		}
	}

	w.Body.Write(b)
	return w.ResponseWriter.Write(b)
}

// WriteString 将字符串原样写入缓存和底层响应，返回底层写入的字节数及错误。此路径不会转换 JSON 字段名。
func (w ResponseWriterWrapper) WriteString(s string) (int, error) {
	w.Body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// JsonFormatMiddleware 对路径以 UrlPrefix 开头的响应启用 JSON 键名转换。CamelCase 为真时转为小驼峰，否则转为下划线形式。
//
// 处理完整的 JSON 字节写入，字符串写入规则见 [ResponseWriterWrapper.WriteString]。
func JsonFormatMiddleware(CamelCase bool, UrlPrefix string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if strings.HasPrefix(ctx.Request.URL.Path, UrlPrefix) {
			w := &ResponseWriterWrapper{Body: new(bytes.Buffer), ResponseWriter: ctx.Writer, CamelCase: CamelCase}
			ctx.Writer = w
		}
		ctx.Next()
	}
}

// formatJSON 整理空白、转义和键序，保留原始数字。遇到重复键、无效字符或排序规则差异时沿用标准库原有映射语义。
func formatJSON(data []byte) ([]byte, error) {
	raw, err := jsontext.AppendFormat(nil, data, jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true), jsontext.ReorderRawObjects(true))
	if err == nil && !needsByteOrder(raw) {
		return raw, nil
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil || len(bytes.Trim(data[dec.InputOffset():], " \t\r\n")) > 0 {
		// 返回原先整份解析时的语法错误，包括第二个 JSON 值的位置。
		return nil, json.Unmarshal(data, &v)
	}
	return json.Marshal(v)
}

// needsByteOrder 排查 U+E000 至 U+FFFF 与补充平面字符共存的情形。
// 只有两者都存在，RFC 8785 的 UTF-16 顺序才可能与原映射的 UTF-8 字节序不同。
func needsByteOrder(raw []byte) bool {
	if bytes.IndexByte(raw, 0xee) < 0 && bytes.IndexByte(raw, 0xef) < 0 {
		return false
	}
	for _, c := range raw {
		if c >= 0xf0 {
			return true
		}
	}
	return false
}
