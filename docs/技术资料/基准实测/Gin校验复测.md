# Gin 请求校验复测

参见[改造前七轮](Gin校验移除框架前.txt)、[改造后七轮](Gin校验移除框架后.txt)和[结果解读](../移除GoFrame验证.md#重复校验的耗时)。使用 Go 1.27.5，Linux amd64。基准只请求内存中的 Gin 路由。每次校验返回的原文与错误，路由还检查状态码和响应正文。

将下面的文件保存为临时目录里的 `request_test.go`，在该目录执行文末命令。首次准备模块需要下载两个提交及其依赖。

~~~go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/duolabmeng6/goefun/v3/ginhelper"
	"github.com/gin-gonic/gin"
)

// BenchmarkField 校验单个参数，分别测量必填、长度、错误、正则与数组。
func BenchmarkField(b *testing.B) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	for _, tc := range []struct{ name, input, rule, msg, want string }{
		{"Required", "中文名称", "required", "必填", ""},
		{"Length", "中文名称", "required|length:2,8", "必填|请输入 {min} 到 {max} 个字符", ""},
		{"Error", "易", "required|length:2,8", "必填|请输入 {min} 到 {max} 个字符", "请输入 2 到 8 个字符"},
		{"Regex", "订单-35789", `regex:^(会员|订单)-\d{5}$`, "格式错误", ""},
		{"Each", `[1,"2",3,4]`, "array|foreach|integer", "", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				v, e := ginhelper.IVerify(c, "get.x", tc.input, tc.rule, tc.msg)
				if v != tc.input || (e == nil) != (tc.want == "") || e != nil && e.Error() != tc.want {
					b.Fatalf("%q %v", v, e)
				}
			}
		})
	}
}

// BenchmarkRoute 测量构造请求、读取标签、校验和响应的完整过程。
func BenchmarkRoute(b *testing.B) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/orders", func(c *gin.Context) {
		var order struct {
			ID    string `i:"get.id" rule:"required|regex:^(会员|订单)-[0-9]{5}$"`
			Items int    `i:"get.items" rule:"integer|between:1,100"`
			Name  string `i:"get.name" rule:"required|length:2,8"`
		}
		if err := ginhelper.Verify(c, &order); err != nil {
			c.String(http.StatusBadRequest, "参数错误")
			return
		}
		c.String(http.StatusOK, "%s/%d/%s", order.ID, order.Items, order.Name)
	})
	for _, tc := range []struct {
		name, id, text string
		status         int
	}{{"Success", "订单-35789", "订单-35789/3/小易", 200}, {"Error", "订单-1", "参数错误", 400}} {
		b.Run(tc.name, func(b *testing.B) {
			path := fmt.Sprintf("/orders?id=%s&items=3&name=小易", tc.id)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
				if w.Code != tc.status || w.Body.String() != tc.text {
					b.Fatalf("code=%d %s", w.Code, w.Body.String())
				}
			}
		})
	}
}
~~~

在同一台机器上交替运行，避免把先后顺序误认为版本差异。原测量使用 `taskset -c 3` 绑定一颗可用的逻辑 CPU。其他环境可选用本机允许的核。

~~~bash
set -e
for rev in 7ceb8d37615a 5fdd9c01fca3; do
  mkdir "$rev"
  cp request_test.go "$rev/"
  (
    cd "$rev"
    go mod init example.org/consumer
    go mod edit -go=1.20
    go get "github.com/duolabmeng6/goefun/v3/ginhelper@$rev"
    go test -c -o "../$rev.test"
  )
  taskset -c 3 "./$rev.test" -test.run='^$' -test.cpu=1 -test.bench=Route -test.benchtime=350ms -test.cpuprofile="$rev.prof"
done
for round in 1 2 3 4 5 6 7; do
  for rev in 7ceb8d37615a 5fdd9c01fca3; do
    taskset -c 3 "./$rev.test" -test.run='^$' -test.cpu=1 -test.bench=. -test.benchtime=160ms -test.benchmem >> "$rev.txt"
  done
done
~~~

计时不含编译和独立 CPU 采样。用 `go tool pprof -top -cum 5fdd9c01fca3.test 5fdd9c01fca3.prof` 查看新版的累计 CPU 样本。各场景分别取七次 `ns/op` 的中位数，保留范围。请求路由包含多个操作，不能把单条规则的倍率直接套到整个请求上。
