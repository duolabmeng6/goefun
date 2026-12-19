package middleware

import (
	"bytes"
	"encoding/json"
	"github.com/duolabmeng6/goefun/v3/ginhelper/jsonconv"
	"github.com/gin-gonic/gin"
	"strings"
)

// ResponseWriterWrapper 同时缓存并转发响应，调用方须提供非 nil 的 Body 与 ResponseWriter。
type ResponseWriterWrapper struct {
	gin.ResponseWriter
	Body      *bytes.Buffer // 缓存
	CamelCase bool          // 真驼峰 假下划线

}

// Write 向缓存和响应写入字节。响应类型为 application/json 时先解析完整 JSON 并按 CamelCase 转换键名。
//
// 解析失败时不写入并返回错误。返回的字节数按转换后的数据计算，不能分段写入 JSON。
func (w ResponseWriterWrapper) Write(b []byte) (int, error) {
	//如果是json格式
	if strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		var u interface{}
		err := json.Unmarshal(b, &u)
		if err != nil {
			return 0, err
		}
		var marshal []byte
		if w.CamelCase {
			marshal, _ = json.Marshal(jsonconv.JsonCamelCase{Value: u})
		} else {
			marshal, _ = json.Marshal(jsonconv.JsonSnakeCase{Value: u})
		}

		b = marshal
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
// 处理完整的 JSON 字节写入，字符串写入规则见 [ResponseWriterWrapper.WriteString]。会输出请求路径和配置前缀。
func JsonFormatMiddleware(CamelCase bool, UrlPrefix string) gin.HandlerFunc {
	// CamelCase true 驼峰 false 下划线
	return func(ctx *gin.Context) {
		//检查 UrlPrefix 前缀是否匹配 如果匹配则修改json返回格式
		print("ctx.Request.URL.Path=", ctx.Request.URL.Path, " UrlPrefix=", UrlPrefix, "\n")
		if strings.HasPrefix(ctx.Request.URL.Path, UrlPrefix) {
			w := &ResponseWriterWrapper{Body: bytes.NewBufferString(""), ResponseWriter: ctx.Writer, CamelCase: CamelCase}
			ctx.Writer = w
		}
		ctx.Next()
	}

}
