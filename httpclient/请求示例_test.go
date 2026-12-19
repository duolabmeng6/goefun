package httpclient_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v3/httpclient"
)

// exampleServer 启动本地回显服务，返回地址及关闭函数。
func exampleServer() (string, func()) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "demo", Path: "/"})
		value := r.Header.Get("X-Topic")
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			value = r.FormValue("name")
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
	return server.URL, server.Close
}

// 为两次会话创建相互独立的 Cookie 容器。
func ExampleNewHttp() {
	a, b := httpclient.NewHttp(), httpclient.NewHttp()
	fmt.Println(a.Cookies != b.Cookies)
	// Output:
	// true
}

// 在首个请求前设置三秒超时。
func ExampleEhttp_SetTimeOut() {
	c := httpclient.NewHttp()
	fmt.Println(c.SetTimeOut(3).TimeOut)
	// Output:
	// 3
}

// 在首个请求前设置三秒超时。
func ExampleEhttp_E设置超时时间() {
	c := httpclient.NewHttp()
	fmt.Println(c.E设置超时时间(3).TimeOut)
	// Output:
	// 3
}

// 仅在实例中配置代理地址。
func ExampleEhttp_SetProxy() {
	c := httpclient.NewHttp()
	c.SetProxy("127.0.0.1:8080", "")
	fmt.Println(c.Proxy)
	// Output:
	// http://127.0.0.1:8080
}

// 仅在实例中配置代理地址。
func ExampleEhttp_E设置全局HTTP代理() {
	c := httpclient.NewHttp()
	c.E设置全局HTTP代理("127.0.0.1:8080", "")
	fmt.Println(c.Proxy)
	// Output:
	// http://127.0.0.1:8080
}

// 临时停用代理后，原地址仍保留在实例上。
func ExampleEhttp_E设置本次不使用代理() {
	c := httpclient.NewHttp()
	c.SetProxy("localhost:8080", "").E设置本次不使用代理()
	fmt.Println(c.E代理方式, c.Proxy)
	// Output:
	// 1 http://localhost:8080
}

// 检查返回文本的字段名。
func ExampleEhttp_E取伪造代理ip头信息() {
	c := httpclient.NewHttp()
	key, _, _ := strings.Cut(c.E取伪造代理ip头信息(), ":")
	fmt.Println(key)
	// Output:
	// X-Forwarded-For
}

// 设置后续请求的主题头，返回原实例以便链式调用。
func ExampleEhttp_SetGlobalHeaders() {
	c := httpclient.NewHttp()
	fmt.Println(c.SetGlobalHeaders("X-Topic: go") == c)
	// Output:
	// true
}

// 设置后续请求的主题头，返回原实例以便链式调用。
func ExampleEhttp_E设置全局头信息() {
	c := httpclient.NewHttp()
	fmt.Println(c.E设置全局头信息(map[string]string{"X-Topic": "go"}) == c)
	// Output:
	// true
}

// 在临时目录中保存服务端发来的会话，再用新实例读取。
func ExampleEhttp_SetAutoSaveCookie() {
	dir, err := os.MkdirTemp("", "cookies-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "cookies.json")
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp().SetAutoSaveCookie(file)
	_, err = c.Get(address)
	if err != nil {
		panic(err)
	}
	u, err := url.Parse(address)
	if err != nil {
		panic(err)
	}
	next := httpclient.NewHttp().SetAutoSaveCookie(file)
	fmt.Println(next.Cookies.Cookies(u)[0].Value)
	// Output:
	// demo
}

// 在临时目录中保存服务端发来的会话，再用新实例读取。
func ExampleEhttp_E设置自动管理cookie() {
	dir, err := os.MkdirTemp("", "cookies-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "cookies.json")
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp().E设置自动管理cookie(file)
	_, err = c.Get(address)
	if err != nil {
		panic(err)
	}
	u, err := url.Parse(address)
	if err != nil {
		panic(err)
	}
	next := httpclient.NewHttp().E设置自动管理cookie(file)
	fmt.Println(next.Cookies.Cookies(u)[0].Value)
	// Output:
	// demo
}

// 从一份本地响应中读取跳转头的首个值。
func ExampleEhttp_GetLcation() {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	fmt.Println(strings.TrimSpace(c.GetLcation()))
	// Output:
	// /next
}

// 从一份本地响应中读取跳转头的首个值。
func ExampleEhttp_E取头信息() {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	fmt.Println(strings.TrimSpace(c.E取头信息("location")))
	// Output:
	// /next
}

// 从一份本地响应中读取跳转头的首个值。
func ExampleEhttp_E取所有头信息() {
	c := httpclient.NewHttp()
	c.Response = &http.Response{Header: http.Header{"Location": {"/next", "/last"}}}
	fmt.Println(strings.TrimSpace(c.E取所有头信息()))
	// Output:
	// Location: /next
}

// 读取本地请求的响应状态。
func ExampleEhttp_E取状态码() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	if _, err := c.Get(address); err != nil {
		panic(err)
	}
	fmt.Println(c.E取状态码())
	// Output:
	// 200
}

// 读取本地请求的响应状态。
func ExampleEhttp_E访问失败() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	if _, err := c.Get(address); err != nil {
		panic(err)
	}
	fmt.Println(c.E访问失败())
	// Output:
	// false
}

// 请求本地服务的文本。
func ExampleEhttp_Get() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.Get(address)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// GET:
}

// 以字节读取本地响应。
func ExampleEhttp_GetByte() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.GetByte(address)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// GET:
}

// 提交一个表单字段。
func ExampleEhttp_Post() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.Post(address, "name=go")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// POST:name=go
}

// 提交 JSON 并检查服务端回显。
func ExampleEhttp_PostByte() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.PostByte(address, map[string]string{"name": "go"}, "Content-Type: application/json")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// POST:{"name":"go"}
}

// 用多段表单提交文本字段。
func ExampleEhttp_PostFile() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.PostFile(address, map[string]string{"name": "go"})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// POST:go
}

// 为本次 GET 请求指定附加头。
func ExampleEhttp_E访问() {
	address, closeServer := exampleServer()
	defer closeServer()
	c := httpclient.NewHttp()
	body, err := c.E访问(address, "GET", "", "X-Topic: go")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output:
	// GET:go
}
