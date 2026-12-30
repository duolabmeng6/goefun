package ginhelper_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper"
	"github.com/duolabmeng6/goefun/v2/ginhelper/errorx"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// TestI 比较自动查找顺序、显式来源和空字段默认值。
func TestI(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/?name=query&blank=", strings.NewReader("name=form&only=body"))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.Params = gin.Params{{Key: "name", Value: "path"}}
	c.Request.Header.Set("Name", "header")
	c.Request.AddCookie(&http.Cookie{Name: "name", Value: "cookie"})
	for key, want := range map[string]string{"name": "path", "get.name": "query", "path.name": "path", "post.name": "form", "header.name": "header", "cookie.name": "cookie", "unknown": "fallback", "blank": "fallback", "only": "body"} {
		if got := ginhelper.I(c, key, "fallback"); got != want {
			t.Errorf("%s 得到 %q，期望 %q", key, got, want)
		}
	}
}

// TestItoInt64 核对有符号数和文本默认值。
func TestItoInt64(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?n=-9", nil)
	if got := ginhelper.ItoInt64(c, "get.n", ""); got != int64(-9) {
		t.Errorf("得到 %v，期望 %v", got, int64(-9))
	}
	if got := ginhelper.ItoInt64(c, "missing", "23"); got != int64(23) {
		t.Errorf("得到 %v，期望 %v", got, int64(23))
	}
}

// TestIVerify 核对验证成功、原值和缺失参数的自定义消息。
func TestIVerify(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?name=Go", nil)
	v, err := ginhelper.IVerify(c, "name", "", "required", "请填写名称")
	testcheck.Checkf(t, err == nil && v == "Go", "原值 %q，错误 %v", v, err)
	v, err = ginhelper.IVerify(c, "lang", "", "required", "请填写语言")
	testcheck.Checkf(t, err != nil && strings.Contains(err.Error(), "请填写语言") && v == "", "缺失参数返回 %q，错误 %v", v, err)
}

// TestIAll 核对 JSON、表单与查询合并，显式来源仍可读取原字段。
func TestIAll(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/?lang=query", strings.NewReader(`{"lang":"body","page":2}`))
	c.Request.Header.Set("Content-Type", "application/json")
	testcheck.DeepEqual(t, ginhelper.IAll(c), map[string]interface{}{"lang": "query", "page": float64(2)})
	testcheck.Equal(t, ginhelper.I(c, "json.lang", ""), "body")
	testcheck.Equal(t, ginhelper.I(c, "page", ""), "2")
	form, _ := gin.CreateTestContext(httptest.NewRecorder())
	form.Request = httptest.NewRequest("POST", "/?name=A&name=B", strings.NewReader("name=C&n=1&n=2"))
	form.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	testcheck.DeepEqual(t, ginhelper.IAll(form), map[string]interface{}{"name": "A", "n": "1"})
}

// TestVerify 验证字段标签、数值、布尔值和结构体指针限制。
func TestVerify(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?name=Go&active=true&n=5", nil)
	var req struct {
		Name    string `i:"get.name" json:"alt" rule:"required"`
		Page    int    `json:"page" default:"3"`
		N       uint64 `i:"n"`
		Active  bool   `i:"active"`
		Ignored string
	}
	testcheck.NoError(t, ginhelper.Verify(c, &req))
	if req.Name != "Go" || req.Page != 3 || req.N != 5 || !req.Active || req.Ignored != "" {
		t.Fatalf("绑定结果 %+v", req)
	}
	if err := ginhelper.Verify(c, req); err == nil {
		t.Error("非指针参数应返回错误")
	}
}

// TestAutoVerifyHandler 验证成功、自定义错误、普通错误及参数缺失均按响应契约处理。
func TestAutoVerifyHandler(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	type query struct {
		Name string `i:"get.name" rule:"required" msg:"名称必填"`
		Page int    `json:"page" default:"1"`
	}
	handler := ginhelper.AutoVerifyHandler(func(c *gin.Context, req *query) (gin.H, error) {
		switch req.Name {
		case "busy":
			return nil, ginhelper.NewError(409, "稍后重试")
		case "bad":
			return nil, errors.New("无效名称")
		}
		return gin.H{"name": req.Name}, nil
	})
	for _, tc := range []struct {
		name string
		want gin.H
	}{
		{"ok", gin.H{"name": "ok"}},
		{"busy", gin.H{"status": float64(1), "code": float64(409), "msg": "稍后重试"}},
		{"bad", gin.H{"status": float64(1), "code": float64(400), "msg": "无效名称"}},
		{"", gin.H{"status": float64(1), "code": float64(400), "msg": "名称必填"}},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/?name="+tc.name, nil)
		handler(c)
		var got gin.H
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tc.want) || w.Code != 200 {
			t.Errorf("请求 %q，得到 %d %s，期望 %v，错误 %v", tc.name, w.Code, w.Body, tc.want, err)
		}
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ginhelper.AutoVerifyHandler(func(c *gin.Context) { c.String(200, "ready") })(c)
	testcheck.Requiref(t, w.Body.String() == "ready", "单参数处理器未写入响应")
}

// TestNewError 保留自定义错误的业务码与消息。
func TestNewError(t *testing.T) {
	err := ginhelper.NewError(404, "缺失")
	var e *errorx.CodeError
	testcheck.Requiref(t, errors.As(err, &e) && e.Code == 404 && e.Msg == "缺失", "业务错误 %v", err)
}

// TestCopyStruct 检查同名字段浅复制及类型或名称不匹配。
func TestCopyStruct(t *testing.T) {
	src := struct{ Values []int }{[]int{1}}
	var dst struct{ Values []int }
	testcheck.NoError(t, ginhelper.CopyStruct(&src, &dst))
	src.Values[0] = 4
	testcheck.Requiref(t, dst.Values[0] == 4, "切片应为浅复制")
	for _, bad := range []interface{}{dst, new(string), &struct{ Other []int }{}, &struct{ Values int }{}} {
		if err := ginhelper.CopyStruct(&src, bad); err == nil {
			t.Errorf("未拒绝 %T", bad)
		}
	}
}

// TestE获取文件 回读实际保存路径和文件内容，核对缺失字段的错误。
func TestE获取文件(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, name := range []string{"a.txt"} {
		part, err := form.CreateFormFile("data", name)
		testcheck.NoError(t, err)
		if _, err = io.WriteString(part, "内容"); err != nil {
			t.Fatal(err)
		}
	}
	testcheck.NoError(t, form.Close())
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", &body)
	c.Request.Header.Set("Content-Type", form.FormDataContentType())
	path, err := ginhelper.E获取文件(c, "data", dir+string(os.PathSeparator))
	testcheck.NoError(t, err)
	if _, err = ginhelper.E获取文件(c, "missing", dir); err == nil {
		t.Error("缺少表单字段应报错")
	}
	paths := []string{path}
	for i, path := range paths {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != "内容" || path != filepath.Join(dir, []string{"a.txt", "b.txt"}[i]) {
			t.Errorf("路径 %q，内容 %q，错误 %v", path, got, err)
		}
	}
}

// TestE获取多个文件 回读实际保存路径和文件内容，核对目录错误的逐项返回值。
func TestE获取多个文件(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, name := range []string{"a.txt", "b.txt"} {
		part, err := form.CreateFormFile("data[]", name)
		testcheck.NoError(t, err)
		if _, err = io.WriteString(part, "内容"); err != nil {
			t.Fatal(err)
		}
	}
	testcheck.NoError(t, form.Close())
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", &body)
	c.Request.Header.Set("Content-Type", form.FormDataContentType())
	paths, errs := ginhelper.E获取多个文件(c, "data", dir+string(os.PathSeparator))
	testcheck.Requiref(t, errs == nil && len(paths) == 2, "路径 %q，错误 %v", paths, errs)
	if _, errs = ginhelper.E获取多个文件(c, "data", paths[0]+string(os.PathSeparator)); len(errs) != 2 || errs[0] == nil || errs[1] == nil {
		t.Errorf("目录冲突时的错误 %v", errs)
	}
	for i, path := range paths {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != "内容" || path != filepath.Join(dir, []string{"a.txt", "b.txt"}[i]) {
			t.Errorf("路径 %q，内容 %q，错误 %v", path, got, err)
		}
	}
}

// TestE加载html模板路径 核对响应状态及模板变量替换结果。
func TestE加载html模板路径(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	testcheck.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte("你好，{{.}}"), 0600))
	r := gin.New()
	ginhelper.E加载html模板路径(r, filepath.Join(dir, "*.html"))
	r.GET("/", func(c *gin.Context) { c.HTML(200, "index.html", "Go") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || w.Body.String() != "你好，Go" {
		t.Fatalf("得到 %d %q", w.Code, w.Body.String())
	}
}

// TestE绑定静态文件目录 核对响应状态及根文件和子目录文件内容。
func TestE绑定静态文件目录(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	testcheck.NoError(t, os.Mkdir(filepath.Join(dir, "images"), 0700))
	testcheck.NoError(t, os.WriteFile(filepath.Join(dir, "images", "logo.txt"), []byte("icon"), 0600))
	testcheck.NoError(t, os.WriteFile(filepath.Join(dir, "guide.txt"), []byte("文档"), 0600))
	r := gin.New()
	ginhelper.E绑定静态文件目录(r, dir)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/guide.txt", nil))
	if w.Code != 200 || w.Body.String() != "文档" {
		t.Fatalf("得到 %d %q", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/images/logo.txt", nil))
	if w.Code != 200 || w.Body.String() != "icon" {
		t.Fatalf("得到 %d %q", w.Code, w.Body.String())
	}
}

// bindingProbe 模拟按调用顺序改写内容的自定义校验器。
type bindingProbe struct{ calls int }

// Engine 满足 Gin 校验器接口，无需真实引擎。
func (*bindingProbe) Engine() any { return nil }

// ValidateStruct 将绑定次数写入 id，便于观察是否跳过回调。
func (p *bindingProbe) ValidateStruct(value any) error {
	p.calls++
	(*value.(*map[string]any))["id"] = p.calls
	return nil
}

// Test请求内容复用范围 同一请求替换正文后重新绑定，自定义校验器仍逐次执行。
func Test请求内容复用范围(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"id":"0386"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	var order struct {
		A string `json:"id"`
		B string `i:"json.id"`
	}
	check := func(first, second string) {
		t.Helper()
		testcheck.NoError(t, ginhelper.Verify(c, &order))
		if order.A != first || order.B != second {
			t.Fatalf("取到 %q、%q，期望 %q、%q", order.A, order.B, first, second)
		}
	}
	check("0386", "0386")
	c.Set(gin.BodyBytesKey, []byte(`{"id":"0007"}`))
	check("0007", "0007")
	before := binding.Validator
	defer func() { binding.Validator = before }()
	binding.Validator = new(bindingProbe)
	check("1", "2")
}
