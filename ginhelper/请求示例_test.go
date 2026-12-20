package ginhelper_test

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v3/ginhelper"
	"github.com/gin-gonic/gin"
)

// 按指定来源读取查询参数，缺失时使用默认值。
func ExampleI() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?name=Go", nil)
	fmt.Println(ginhelper.I(c, "get.name", "无"), ginhelper.I(c, "lang", "zh"))
	// Output:
	// Go zh
}

// 将页码转换为整数。
func ExampleItoInt64() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?page=4", nil)
	fmt.Println(ginhelper.ItoInt64(c, "page", "1"))
	// Output:
	// 4
}

// 依次检查必填和长度，在错误提示里使用长度上下限。
func ExampleIVerify() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?name=Go", nil)
	const rules = "required|length:2,8"
	const messages = "名称必填|请输入 {min} 到 {max} 个字符"
	name, err := ginhelper.IVerify(c, "get.name", "", rules, messages)
	fmt.Println(name, err)
	alias, err := ginhelper.IVerify(c, "get.alias", "易", rules, messages)
	fmt.Println(alias, err)
	// Output:
	// Go <nil>
	// 易 请输入 2 到 8 个字符
}

// 查询参数覆盖同名 JSON 字段。
func ExampleIAll() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/?lang=query", strings.NewReader(`{"lang":"body","page":2}`))
	c.Request.Header.Set("Content-Type", "application/json")
	params := ginhelper.IAll(c)
	fmt.Println(params["lang"], params["page"])
	// Output:
	// query 2
}

// 把查询参数写入结构体，并给未提供的页码设置默认值。
func ExampleVerify() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?name=Go", nil)
	type query struct {
		Name string `i:"get.name" rule:"required" msg:"名称必填"`
		Page int    `json:"page" default:"1"`
	}
	var req query
	if err := ginhelper.Verify(c, &req); err != nil {
		panic(err)
	}
	fmt.Println(req.Name, req.Page)
	// Output:
	// Go 1
}

// 在调用控制器前完成验证。
func ExampleAutoVerifyHandler() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?name=Go", nil)
	type query struct {
		Name string `i:"get.name" rule:"required" msg:"名称必填"`
		Page int    `json:"page" default:"1"`
	}
	handler := ginhelper.AutoVerifyHandler(func(c *gin.Context, req *query) (gin.H, error) {
		return gin.H{"name": req.Name}, nil
	})
	handler(c)
	fmt.Println(w.Body.String())
	// Output:
	// {"name":"Go"}
}

// 创建带业务错误码的路由错误。
func ExampleNewError() {
	err := ginhelper.NewError(409, "已存在")
	fmt.Println(err)
	// Output:
	// 已存在
}

// 在同结构对象之间复制字段。
func ExampleCopyStruct() {
	type item struct{ Name string }
	var dst item
	if err := ginhelper.CopyStruct(&item{Name: "茶"}, &dst); err != nil {
		panic(err)
	}
	fmt.Println(dst.Name)
	// Output:
	// 茶
}

// 将本地构造的上传文件保存到临时目录。
func ExampleE获取文件() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, name := range []string{"a.txt"} {
		part, err := form.CreateFormFile("data", name)
		if err != nil {
			panic(err)
		}
		if _, err = io.WriteString(part, "内容"); err != nil {
			panic(err)
		}
	}
	if err := form.Close(); err != nil {
		panic(err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", &body)
	c.Request.Header.Set("Content-Type", form.FormDataContentType())
	path, err := ginhelper.E获取文件(c, "data", dir+string(os.PathSeparator))
	if err != nil {
		panic(err)
	}
	fmt.Println(filepath.Base(path))
	// Output:
	// a.txt
}

// 将本地构造的多文件表单按顺序保存到临时目录。
func ExampleE获取多个文件() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, name := range []string{"a.txt", "b.txt"} {
		part, err := form.CreateFormFile("data[]", name)
		if err != nil {
			panic(err)
		}
		if _, err = io.WriteString(part, "内容"); err != nil {
			panic(err)
		}
	}
	if err := form.Close(); err != nil {
		panic(err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", &body)
	c.Request.Header.Set("Content-Type", form.FormDataContentType())
	paths, errs := ginhelper.E获取多个文件(c, "data", dir+string(os.PathSeparator))
	if errs != nil {
		panic(errs)
	}
	for _, path := range paths {
		fmt.Println(filepath.Base(path))
	}
	// Output:
	// a.txt
	// b.txt
}

// 在内存中请求本地模板渲染的页面。
func ExampleE加载html模板路径() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("你好，{{.}}"), 0600); err != nil {
		panic(err)
	}
	r := gin.New()
	ginhelper.E加载html模板路径(r, filepath.Join(dir, "*.html"))
	r.GET("/", func(c *gin.Context) { c.HTML(200, "index.html", "Go") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	fmt.Println(w.Body.String())
	// Output:
	// 你好，Go
}

// 在内存中请求临时目录里的公开文件。
func ExampleE绑定静态文件目录() {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir, err := os.MkdirTemp("", "gin-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "guide.txt"), []byte("文档"), 0600); err != nil {
		panic(err)
	}
	r := gin.New()
	ginhelper.E绑定静态文件目录(r, dir)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/guide.txt", nil))
	fmt.Println(w.Body.String())
	// Output:
	// 文档
}
