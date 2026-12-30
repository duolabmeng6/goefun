package ginhelper_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper"
	"github.com/gin-gonic/gin"
)

// Benchmark下单校验 为同一批商品分别提交 JSON 和查询参数，每次使用全新请求。
func Benchmark下单校验(b *testing.B) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, n := range []int{1, 4, 16, 64} {
		fields := make([]reflect.StructField, n)
		values := make(map[string]string, n)
		var query []string
		for i := range n {
			k := fmt.Sprintf("code%d", i)
			fields[i] = reflect.StructField{Name: fmt.Sprint("ID", i), Type: reflect.TypeFor[string](), Tag: reflect.StructTag(fmt.Sprintf(`json:"%s" rule:"required|length:4,4"`, k))}
			values[k] = "0386"
			query = append(query, k+"=0386")
		}
		typ := reflect.StructOf(fields)
		j, err := json.Marshal(values)
		if err != nil {
			b.Fatal(err)
		}
		for _, source := range []string{"JSON", "查询"} {
			b.Run(fmt.Sprintf("%d/%s", n, source), func(b *testing.B) {
				payload, url := string(j), "/"
				if source == "查询" {
					payload, url = "", "/?"+strings.Join(query, "&")
				}
				var dst reflect.Value
				for b.Loop() {
					c, _ := gin.CreateTestContext(httptest.NewRecorder())
					c.Request = httptest.NewRequest("POST", url, strings.NewReader(payload))
					if source == "JSON" {
						c.Request.Header.Set("Content-Type", "application/json; charset=utf-8")
					}
					dst = reflect.New(typ)
					if err := ginhelper.Verify(c, dst.Interface()); err != nil {
						b.Fatal(err)
					}
				}
				for i := range fields {
					if dst.Elem().Field(i).String() != "0386" {
						b.Fatal(i)
					}
				}
			})
		}
	}
}

// Benchmark消息字段 比较同一请求下逐次单独取值。
func Benchmark消息字段(b *testing.B) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/?id=0386", strings.NewReader(`{"shop":"中文","qty":2}`))
	c.Request.Header.Set("Content-Type", "application/json")
	for _, tc := range []struct{ key, want string }{{"json.shop", "中文"}, {"shop", "中文"}, {"id", "0386"}, {"get.id", "0386"}, {"json.qty", "2"}, {"missing", "-"}} {
		b.Run(tc.key, func(b *testing.B) {
			var actual string
			for b.Loop() {
				actual = ginhelper.I(c, tc.key, "-")
			}
			if actual != tc.want {
				b.Fatal(actual)
			}
		})
	}
}

// Benchmark优惠码 比较重复处理规则、多个表达式和长规则的解析成本。
func Benchmark优惠码(b *testing.B) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?code=0386", nil)
	for _, tc := range []struct{ name, spec string }{
		{"必填", "required"},
		{"普通", "required|length:4,4|in:0386,0387,0123"},
		{"正则", "required|regex:^[0-9]{4}$"},
		{"多正则", "required|regex:^[0-9]{4}$|not-regex:^1"},
		{"长规则", strings.Repeat("required|", 116) + "regex:^[0-9]{4}$"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if v, err := ginhelper.IVerify(c, "get.code", "", tc.spec, ""); err != nil || v != "0386" {
					b.Fatal(v, err)
				}
			}
		})
	}
}
