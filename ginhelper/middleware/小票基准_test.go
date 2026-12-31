package middleware_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jsonconv"
	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
)

// Benchmark小票字段 用同一行商品分别构造单件票、整批小票和已转好的字段。
func Benchmark小票字段(b *testing.B) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		mode         string
		camel        bool
		key, desired string
	}{
		{"下划线", false, "unitPrice", "unit_price"}, {"驼峰", true, "unit_price", "unitPrice"}, {"原样", true, "unitPrice", "unitPrice"},
	} {
		row := map[string]any{"sku": "000386", "name": "青禾书店", "amount": 980, "count": 3, tc.key: 980, "标题": "优惠 50% & +"}
		for _, n := range []int{1, 256} {
			rows := make([]any, n)
			for i := range rows {
				rows[i] = row
			}
			input, err := json.Marshal(rows)
			if err != nil {
				b.Fatal(err)
			}
			title := "单件"
			if n > 1 {
				title = "批量"
			}
			check := func(b *testing.B, raw []byte) {
				if !json.Valid(raw) || strings.Count(string(raw), tc.desired) != n || bytes.Count(raw, []byte("000386")) != n {
					b.Fatal("响应改变")
				}
			}
			b.Run(title+"/响应/"+tc.mode, func(b *testing.B) {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				rec.Header().Set("Content-Type", "application/json; charset=utf-8")
				w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: tc.camel}
				for b.Loop() {
					rec.Body.Reset()
					w.Body.Reset()
					if _, e := w.Write(input); e != nil {
						b.Fatal(e)
					}
				}
				if !bytes.Equal(w.Body.Bytes(), rec.Body.Bytes()) {
					b.Fatal("缓存不匹配")
				}
				check(b, w.Body.Bytes())
			})
			b.Run(title+"/字段/"+tc.mode, func(b *testing.B) {
				var obj json.Marshaler = jsonconv.JsonSnakeCase{Value: rows}
				if tc.camel {
					obj = jsonconv.JsonCamelCase{Value: rows}
				}
				var out []byte
				var err error
				for b.Loop() {
					out, err = obj.MarshalJSON()
					if err != nil {
						b.Fatal(err)
					}
				}
				check(b, out)
			})
		}
	}
}
