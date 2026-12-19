package httpclient_test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/httpclient"
)

// echoURL 在回环地址核对表单、请求头和字节正文，测试结束时关闭服务。
func echoURL(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "local", Path: "/"})
		value := r.Header.Get("X-Topic")
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			value = r.FormValue("name")
			if r.FormValue("count") != "" {
				t.Error("非文本字段不应写入表单")
			}
		} else if r.Method == http.MethodPost {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "读取失败", 400)
				return
			}
			value = string(data)
		}
		fmt.Fprintf(w, "%s:%s", r.Method, value)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// TestNewHttp 初始会话有独立的容器，尚无响应或超时。
func TestNewHttp(t *testing.T) {
	a, b := httpclient.NewHttp(), httpclient.NewHttp()
	if a.Cookies == nil || a.Cookies == b.Cookies || a.Response != nil || a.TimeOut != 0 {
		t.Fatal("客户端初始状态异常")
	}
}

// TestEhttp_SetTimeOut 写入指定秒数，传零可取消超时。
func TestEhttp_SetTimeOut(t *testing.T) {
	c := httpclient.NewHttp()
	if c.SetTimeOut(4) != c || c.TimeOut != 4 {
		t.Fatal("未更新请求超时")
	}
	if got := c.SetTimeOut(0).TimeOut; got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestEhttp_E设置超时时间 写入指定秒数，传零可取消超时。
func TestEhttp_E设置超时时间(t *testing.T) {
	c := httpclient.NewHttp()
	if c.E设置超时时间(4) != c || c.TimeOut != 4 {
		t.Fatal("未更新请求超时")
	}
	if got := c.E设置超时时间(0).TimeOut; got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestEhttp_SetProxy 为省略协议的地址补齐前缀，保留显式协议。
func TestEhttp_SetProxy(t *testing.T) {
	c := httpclient.NewHttp()
	c.SetProxy("localhost:8080", "demo:example")
	if got := c.Proxy; got != "http://localhost:8080" {
		t.Errorf("得到 %v，期望 %v", got, "http://localhost:8080")
	}
	if got := c.ProxyAuth; got != "demo:example" {
		t.Errorf("得到 %v，期望 %v", got, "demo:example")
	}
	c.SetProxy("https://localhost", "")
	if got := c.Proxy; got != "https://localhost" {
		t.Errorf("得到 %v，期望 %v", got, "https://localhost")
	}
}

// TestEhttp_E设置全局HTTP代理 为省略协议的地址补齐前缀，保留显式协议。
func TestEhttp_E设置全局HTTP代理(t *testing.T) {
	c := httpclient.NewHttp()
	c.E设置全局HTTP代理("localhost:8080", "demo:example")
	if got := c.Proxy; got != "http://localhost:8080" {
		t.Errorf("得到 %v，期望 %v", got, "http://localhost:8080")
	}
	if got := c.ProxyAuth; got != "demo:example" {
		t.Errorf("得到 %v，期望 %v", got, "demo:example")
	}
	c.E设置全局HTTP代理("https://localhost", "")
	if got := c.Proxy; got != "https://localhost" {
		t.Errorf("得到 %v，期望 %v", got, "https://localhost")
	}
}

// TestEhttp_E设置本次不使用代理 跳过代理后能访问本地服务，完成请求后恢复代理设置。
func TestEhttp_E设置本次不使用代理(t *testing.T) {
	url := echoURL(t)
	c := httpclient.NewHttp()
	c.SetProxy("%", "").E设置本次不使用代理()
	body, err := c.Get(url)
	if err != nil || body != "GET:" || c.E代理方式 != 0 || c.Proxy != "http://%" {
		t.Fatalf("正文 %q，代理 %v，错误 %v", body, c.Proxy, err)
	}
	if _, err = c.Get(url); err == nil {
		t.Error("恢复无效代理后请求应报错")
	}
}

// TestEhttp_E取伪造代理ip头信息 只核对本地生成的字段名和 IPv4 格式。
func TestEhttp_E取伪造代理ip头信息(t *testing.T) {
	c := httpclient.NewHttp()
	h := c.E取伪造代理ip头信息()
	key, value, ok := strings.Cut(h, ": ")
	if !ok || key != "X-Forwarded-For" || net.ParseIP(value).To4() == nil {
		t.Errorf("格式异常 %q", h)
	}
}

// TestEhttp_SetGlobalHeaders 后续请求可读取全局头，清空后不再携带。
func TestEhttp_SetGlobalHeaders(t *testing.T) {
	c := httpclient.NewHttp()
	url := echoURL(t)
	c.SetGlobalHeaders("X-Topic: go")
	for _, want := range []string{"GET:go", "GET:go", "GET:"} {
		if want == "GET:" {
			c.SetGlobalHeaders("")
		}
		body, err := c.Get(url)
		if err != nil || body != want {
			t.Fatalf("正文 %q，期望 %q，错误 %v", body, want, err)
		}
	}
}

// TestEhttp_E设置全局头信息 后续请求可读取全局头，清空后不再携带。
func TestEhttp_E设置全局头信息(t *testing.T) {
	c := httpclient.NewHttp()
	url := echoURL(t)
	c.E设置全局头信息(map[string]string{"X-Topic": "go"})
	for _, want := range []string{"GET:go", "GET:go", "GET:"} {
		if want == "GET:" {
			c.E设置全局头信息("")
		}
		body, err := c.Get(url)
		if err != nil || body != want {
			t.Fatalf("正文 %q，期望 %q，错误 %v", body, want, err)
		}
	}
}

// TestEhttp_SetAutoSaveCookie 写出并加载会话文件，停用后不再写入。
func TestEhttp_SetAutoSaveCookie(t *testing.T) {
	address := echoURL(t)
	file := filepath.Join(t.TempDir(), "jar.json")
	c := httpclient.NewHttp().SetAutoSaveCookie(file)
	if _, err := c.Get(address); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	next := httpclient.NewHttp().SetAutoSaveCookie(file)
	got := next.Cookies.Cookies(u)
	if len(got) != 1 || got[0].Name != "session" || got[0].Value != "local" {
		t.Fatalf("读取 Cookie %v", got)
	}
	next.SetAutoSaveCookie("")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Get(address); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("停用后文件状态 %v", err)
	}
}

// TestEhttp_E设置自动管理cookie 写出并加载会话文件，停用后不再写入。
func TestEhttp_E设置自动管理cookie(t *testing.T) {
	address := echoURL(t)
	file := filepath.Join(t.TempDir(), "jar.json")
	c := httpclient.NewHttp().E设置自动管理cookie(file)
	if _, err := c.Get(address); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	next := httpclient.NewHttp().E设置自动管理cookie(file)
	got := next.Cookies.Cookies(u)
	if len(got) != 1 || got[0].Name != "session" || got[0].Value != "local" {
		t.Fatalf("读取 Cookie %v", got)
	}
	next.E设置自动管理cookie("")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Get(address); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("停用后文件状态 %v", err)
	}
}

// TestEhttp_GetLcation 多值头取首项，空头返回空串。
func TestEhttp_GetLcation(t *testing.T) {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	if got := c.GetLcation(); got != "/next" {
		t.Errorf("得到 %v，期望 %v", got, "/next")
	}
	c.Response.Header = nil
	if got := c.GetLcation(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestEhttp_E取头信息 多值头取首项，空头返回空串。
func TestEhttp_E取头信息(t *testing.T) {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	if got := c.E取头信息("location"); got != "/next" {
		t.Errorf("得到 %v，期望 %v", got, "/next")
	}
	c.Response.Header = nil
	if got := c.E取头信息("location"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestEhttp_E取所有头信息 多值头取首项，空头返回空串。
func TestEhttp_E取所有头信息(t *testing.T) {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	if got := c.E取所有头信息(); got != "Location: /next\r\n" {
		t.Errorf("得到 %v，期望 %v", got, "Location: /next\r\n")
	}
	c.Response.Header = nil
	if got := c.E取所有头信息(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestEhttp_E取状态码 对照初始状态和多种 HTTP 响应码。
func TestEhttp_E取状态码(t *testing.T) {
	c := httpclient.NewHttp()
	if got := c.E取状态码(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
	for _, code := range []int{200, 201, 302, 404, 500} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
				w.WriteHeader(code)
			}))
			defer server.Close()
			c.E重定向方式 = 1
			if _, err := c.Get(server.URL); err != nil {
				t.Fatal(err)
			}
			if got := c.E取状态码(); got != code {
				t.Errorf("得到 %v，期望 %v", got, code)
			}
		})
	}
}

// TestEhttp_E访问失败 对照初始状态和多种 HTTP 响应码。
func TestEhttp_E访问失败(t *testing.T) {
	c := httpclient.NewHttp()
	if got := c.E访问失败(); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	for _, code := range []int{200, 201, 302, 404, 500} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
				w.WriteHeader(code)
			}))
			defer server.Close()
			c.E重定向方式 = 1
			if _, err := c.Get(server.URL); err != nil {
				t.Fatal(err)
			}
			if got := c.E访问失败(); got != (code != 200 && code != 302) {
				t.Errorf("得到 %v，期望 %v", got, (code != 200 && code != 302))
			}
		})
	}
}

// TestEhttp_Get 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_Get(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.Get(address, "X-Topic: docs", "")
	if err != nil || string(body) != `GET:docs` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.Get("%", "X-Topic: docs", ""); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_GetByte 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_GetByte(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.GetByte(address, "X-Topic: ignored")
	if err != nil || string(body) != `GET:` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.GetByte("%", "X-Topic: ignored"); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_Post 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_Post(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.Post(address, map[string]string{"name": "go"})
	if err != nil || string(body) != `POST:name=go` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.Post("%", map[string]string{"name": "go"}); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_PostByte 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_PostByte(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.PostByte(address, map[string]string{"name": "库"}, map[string]string{"Content-Type": "application/json"})
	if err != nil || string(body) != `POST:{"name":"库"}` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.PostByte("%", map[string]string{"name": "库"}, map[string]string{"Content-Type": "application/json"}); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_PostFile 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_PostFile(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.PostFile(address, map[string]interface{}{"name": "go", "count": 12})
	if err != nil || string(body) != `POST:go` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.PostFile("%", map[string]interface{}{"name": "go", "count": 12}); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_E访问 核对本地服务实际收到的请求、重置后的状态和无效 URL 错误。
func TestEhttp_E访问(t *testing.T) {
	address := echoURL(t)
	c := httpclient.NewHttp()
	c.SetTimeOut(3)
	body, err := c.E访问(address, "POST", "name=go", "")
	if err != nil || string(body) != `POST:name=go` {
		t.Fatalf("回显 %q，错误 %v", body, err)
	}
	if c.TimeOut != 15 || c.E重定向方式 != 2 || c.Response == nil {
		t.Fatal("成功后未重置请求设置或未记录响应")
	}
	if _, err := c.E访问("%", "POST", "name=go", ""); err == nil {
		t.Error("无效 URL 应报错")
	}
}

// TestEhttp_E访问_upload 在回环地址核对临时文件名、内容以及本地文件不存在时的错误。
func TestEhttp_E访问_upload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		f, h, err := r.FormFile("data")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer f.Close()
		b, err := io.ReadAll(f)
		if err != nil {
			t.Error(err)
		}
		fmt.Fprintf(w, "%s:%s:%s", r.FormValue("key"), h.Filename, b)
	}))
	defer server.Close()
	filename := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(filename, []byte("测试"), 0600); err != nil {
		t.Fatal(err)
	}
	c := httpclient.NewHttp().SetTimeOut(3)
	body, err := c.E访问(server.URL, "POST", "key=go&data=@file:"+filename, "")
	if err != nil || string(body) != "go:sample.txt:测试" {
		t.Errorf("上传回显 %q，错误 %v", body, err)
	}
	if _, err = c.Post(server.URL, "data=@file:"+filename+".absent"); err == nil {
		t.Fatal("缺失文件应报错")
	}
}
