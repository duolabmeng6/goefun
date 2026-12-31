package middleware_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/duolabmeng6/goefun/v2/ginhelper/middleware"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test预检中止属性 各 HTTP 方法和不同来源均只对预检提前返回，通配来源不同时启用浏览器凭据模式。
func Test预检中止属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.CrossMiddleware())
	router.Any("/", func(c *gin.Context) { c.Status(http.StatusAccepted) })
	for _, method := range []string{"OPTIONS", "GET", "POST", "DELETE", "PATCH", "PUT", "HEAD"} {
		for _, origin := range []string{"", "null", "https://example.com"} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, "/", nil)
			req.Header.Set("Origin", origin)
			router.ServeHTTP(rec, req)
			want := http.StatusAccepted
			if method == "OPTIONS" {
				want = http.StatusNoContent
			}
			if rec.Code != want || rec.Header().Get("Access-Control-Allow-Origin") != "*" || rec.Header().Get("Access-Control-Allow-Credentials") == "true" {
				t.Fatalf("%s %q 状态 %d，头 %v", method, origin, rec.Code, rec.Header())
			}
		}
	}
}

// Test响应写入属性 逐个截断完整 JSON，错误输入不得进入缓存或响应。合法输入的两份输出必须一致。
func Test响应写入属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	source := []byte(`{"user_id":7,"note":"中文"}`)
	for _, camel := range []bool{true, false} {
		for n := 0; n <= len(source); n++ {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			rec.Header().Set("Content-Type", "application/json; charset=utf-8")
			w := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: camel}
			count, err := w.Write(source[:n])
			if n < len(source) {
				if err == nil || count != 0 || w.Body.Len() != 0 || rec.Body.Len() != 0 {
					t.Fatalf("短输入 %d 写入部分结果", n)
				}
			} else if err != nil || count != rec.Body.Len() || !bytes.Equal(w.Body.Bytes(), rec.Body.Bytes()) || !json.Valid(rec.Body.Bytes()) {
				t.Fatal("完整输入输出不一致")
			}
		}
	}
}

// Test访问字段属性 验证日志的键值配对、状态与耗时，查询参数中的凭据不能出现在日志中。
func Test访问字段属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	defer zap.ReplaceGlobals(zap.L())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	t.Chdir(dir)
	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.Any("/demo", func(c *gin.Context) { c.Status(202) })
	methods := []string{"GET", "PUT", "POST", "DELETE"}
	for i, method := range methods {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, fmt.Sprintf("/demo?q=%d&access_token=privateMarker", i), nil))
	}
	data, err := os.ReadFile(filepath.Join(dir, "log", "gin.log"))
	if err != nil || bytes.Contains(data, []byte("privateMarker")) {
		t.Fatal("敏感值未隐藏或日志读取失败", err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
	testcheck.Requiref(t, len(lines) == len(methods), "日志行数 %d", len(lines))
	for i, b := range lines {
		var e struct {
			URL      string
			Method   string
			Status   int
			Cost     string
			RemoteIP string
		}
		if err := json.Unmarshal(b, &e); err != nil || e.Status != 202 || e.Method != methods[i] || !strings.Contains(e.URL, fmt.Sprintf("q=%d", i)) || !strings.HasSuffix(e.Cost, "ms") || e.RemoteIP == "" {
			t.Fatalf("第 %d 行访问字段不完整", i)
		}
	}
}

// Test小票响应 以客户端实际读取的正文核对长单号、金额和声明长度。两种命名方式会向相反方向改变长度。
func Test小票响应(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	const fields = ":%s,\"中文\":\"青禾\",\"明细\":[%s]}"
	for _, camel := range []bool{false, true} {
		before, after := "OrderId", "order_id"
		if camel {
			before, after = "order_id", "orderId"
		}
		r := gin.New()
		r.Use(middleware.JsonFormatMiddleware(camel, "/ticket"))
		r.GET("/ticket", func(c *gin.Context) {
			val := c.Query("amount")
			body := fmt.Sprintf("{%q"+fields, before, val, val)
			c.Header("Content-Length", fmt.Sprint(len(body)))
			c.Data(200, "application/json; charset=utf-8", []byte(body))
		})
		server := httptest.NewServer(r)
		t.Cleanup(server.Close)
		for _, n := range []string{"2138416562611531777", "18446744073709551615", "-9223372036854775808", "9.80", "1.200000000001e-8", "1e309", "-0"} {
			resp, err := server.Client().Get(server.URL + "/ticket?amount=" + n)
			testcheck.NoError(t, err)
			data, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			want := fmt.Sprintf("{%q"+fields, after, n, n)
			if e != nil || resp.ContentLength != int64(len(data)) || string(data) != want {
				t.Fatalf("声明长度 %d 期望 %s，得到 %s，错误 %v", resp.ContentLength, want, data, e)
			}
		}
	}
}

// Test响应格式边界 重复键保留最后一个值。对转义后的键名和补充平面字符沿用原来的字节序，拒绝多份数据。
func Test响应格式边界(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct{ body, want string }{
		{"{\"a_b\":123,\"a_b\":2138416562611531777}", "{\"aB\":2138416562611531777}"},
		{"{\"𐀀\":1,\"\ufff0\":2}", "{\"\ufff0\":2,\"𐀀\":1}"},
		{"{\"\\u0061_b\":\"<\\u2028>\"}", "{\"aB\":\"\\u003c\\u2028\\u003e\"}"},
		{"{} 1", ""}, {"[] false", ""}, {"[1,]", ""}, {"", ""},
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Header("Content-Type", "application/json")
		writer := middleware.ResponseWriterWrapper{ResponseWriter: c.Writer, Body: new(bytes.Buffer), CamelCase: true}
		n, e := writer.Write([]byte(tc.body))
		if (e != nil) != (tc.want == "") || n != len(tc.want) || writer.Body.String() != tc.want || rec.Body.String() != tc.want {
			t.Fatalf("输入 %q 写入 %d 字节，缓存 %q 正文 %q 错误 %v", tc.body, n, writer.Body.String(), rec.Body.String(), e)
		}
	}
}
