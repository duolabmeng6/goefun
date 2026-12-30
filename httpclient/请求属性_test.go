package httpclient_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test请求正文属性 用回环服务逐字节回读正文，覆盖具名映射、特殊字符、空值、JSON 和字节切片。
func Test请求正文属性(t *testing.T) {
	type form map[string]string
	type label string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream; charset=UTF-8")
		testcheck.Checkf(t, r.Header.Get("X-Topic") == "go", "缺少附加请求头")
		io.Copy(w, r.Body)
	}))
	defer server.Close()
	c := httpclient.NewHttp().SetTimeOut(2)
	for _, s := range []string{"", "中文", "a+b=c&d", "a%20b", "x:y", "\n\r", "\x00\xff", "literal @file:example"} {
		for _, data := range []any{[]byte(s), label(s)} {
			got, err := c.PostByte(server.URL, data, form{"X-Topic": "go"})
			testcheck.Requiref(t, err == nil && bytes.Equal(got, []byte(s)), "类型 %T 发送 %q 收到 %q，错误 %v", data, s, got, err)
		}
		for _, data := range []any{form{"text": s}, map[string]any{"text": s}} {
			got, err := c.Post(server.URL, data, nil, form{"X-Topic": "go"})
			testcheck.NoError(t, err)
			values, e := url.ParseQuery(got)
			if e != nil || !reflect.DeepEqual(values, url.Values{"text": {s}}) {
				t.Fatalf("表单 %q 解码得 %q，%v", s, values, e)
			}
			got, err = c.Post(server.URL, data, form{"X-Topic": "go", "content-type": "application/json; charset=UTF-8"})
			expected, _ := json.Marshal(data)
			testcheck.Requiref(t, err == nil && got == string(expected), "JSON %q 得到 %q，错误 %v", s, got, err)
		}
	}
	const big int64 = 1<<55 + 3
	if got, err := c.Post(server.URL, map[string]int64{"n": big}, "X-Topic: go"); err != nil || got != "n="+strconv.FormatInt(big, 10) {
		t.Fatal("大整数失真", got, err)
	}
}

// Test上传字段属性 检查等号、独立附加头、多字段与畸形输入，出错时不能发出部分请求。
func Test上传字段属性(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		f, h, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			t.Error(err)
			return
		}
		fmt.Fprint(w, h.Filename, "|", string(data), "|", r.FormValue("name"), "|", r.Header.Get("X-Topic"))
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "a=b.txt")
	testcheck.NoError(t, os.WriteFile(path, []byte("例子"), 0600))
	c := httpclient.NewHttp().SetTimeOut(2)
	for _, field := range []string{"a", "a=b", ""} {
		body, err := c.Post(srv.URL, "name="+field+"&file=@file:"+path, "X-Topic: a:b")
		testcheck.Requiref(t, err == nil && body == "a=b.txt|例子|"+field+"|a:b", "得到 %q，错误 %v", body, err)
	}
	for _, body := range []any{nil, "bad&file=@file:" + path, "file=@file:" + path + ".missing", map[string]any{"bad": func() {}}} {
		if _, e := c.Post(srv.URL, body); e == nil {
			t.Errorf("未拒绝 %T", body)
		}
	}
	if calls.Load() != 3 {
		t.Fatalf("服务收到 %d 次请求", calls.Load())
	}
}

// Test跳转属性 301、302 允许相对路径和设置的跳转方式，其他响应保持原状态。跨来源不转发调用方请求头。
func Test跳转属性(t *testing.T) {
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Local") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" {
			t.Error("跨来源带有初始请求头")
		}
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		fmt.Fprint(w, "other")
	}))
	defer dst.Close()
	var loops atomic.Int32
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		switch r.URL.Path {
		case "/done":
			fmt.Fprint(w, r.Method, " ", r.Header.Get("X-Local"))
		case "/loop":
			loops.Add(1)
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/external":
			http.Redirect(w, r, dst.URL, http.StatusFound)
		default:
			code, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/"))
			http.Redirect(w, r, "/done", code)
		}
	}))
	defer src.Close()
	c := httpclient.NewHttp().SetGlobalHeaders("X-Local: yes\nAuthorization: local")
	for _, code := range []int{301, 302, 303, 307, 308} {
		for _, mode := range []int{0, 1, 2} {
			c.E重定向方式 = mode
			body, err := c.Post(src.URL+"/"+strconv.Itoa(code), "x=1")
			testcheck.NoError(t, err)
			if mode == 2 && code <= 302 {
				if body != "GET yes" || c.E取状态码() != 200 || c.Location != "/done" {
					t.Fatal(code, mode, body, c.Location)
				}
			} else if c.E取状态码() != code || ((mode == 1 && code <= 302) != (c.Location == "/done")) {
				t.Fatal(code, mode, c.E取状态码(), c.Location)
			}
		}
	}
	if got, e := c.Get(src.URL + "/external?private=value"); e != nil || got != "other" {
		t.Fatalf("跳转 %q %v", got, e)
	}
	if _, e := c.Get(src.URL + "/loop"); e == nil || loops.Load() > 11 {
		t.Fatal("循环跳转没有上界", loops.Load(), e)
	}
}

// Test会话隐私属性 自签名且未受信任的回环服务器不得建立会话，正常或失败请求均不输出完整地址。
func Test会话隐私属性(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()
	out, err := os.CreateTemp(t.TempDir(), "output")
	testcheck.NoError(t, err)
	defer out.Close()
	old := os.Stdout
	defer func() { os.Stdout = old }()
	os.Stdout = out
	c := httpclient.NewHttp().SetTimeOut(3)
	if _, err = c.Get(server.URL + "?example=private"); err == nil {
		t.Error("接受了未受信任的证书")
	}
	if _, err = c.Get(echoURL(t) + "?example=private"); err != nil {
		t.Fatal(err)
	}
	stat, err := out.Stat()
	testcheck.Requiref(t, err == nil && stat.Size() == 0, "请求向标准输出写入信息")
}

// Test多段表单属性 PostFile 按原字节提交文本，忽略空值、整数、切片和映射，路径和 JSON 文本均不自动展开。
func Test多段表单属性(t *testing.T) {
	type label string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 16); err != nil {
			t.Error(err)
			return
		}
		if len(r.MultipartForm.File) != 0 || len(r.MultipartForm.Value) != 1 || len(r.MultipartForm.Value["text"]) != 1 {
			t.Error("提交了额外字段或缺失文本")
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		fmt.Fprint(w, r.FormValue("text"))
	}))
	defer server.Close()
	c := httpclient.NewHttp().SetTimeOut(2)
	for _, value := range []string{"", "中文", "@file:data.txt", `["a","b"]`, "\x00\xff"} {
		for _, extra := range []any{nil, 42, []string{"a", "b"}, []byte("bytes"), map[string]string{"a": "b"}} {
			b, err := c.PostFile(server.URL, map[string]any{"text": label(value), "extra": extra})
			testcheck.Requiref(t, err == nil && string(b) == value, "附加字段 %T，收到 %q，期望 %q，错误 %v", extra, b, value, err)
		}
	}
}

// Test多段表单数字属性 对照 JSON 字符串和原生数值，验证普通表单仍保留完整的大整数。
func Test多段表单数字属性(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			if err := r.ParseMultipartForm(1 << 16); err != nil {
				t.Error(err)
				return
			}
		} else {
			if err := r.ParseForm(); err != nil {
				t.Error(err)
				return
			}
			testcheck.Equal(t, r.Header.Get("20"), "2305843009213693953")
		}
		fmt.Fprint(w, r.PostForm.Encode())
	}))
	defer srv.Close()
	client := httpclient.NewHttp()
	type record struct {
		ID  int64 `json:"9,string"`
		Qty any   `json:"20"`
	}
	for _, quantity := range []any{0, int64(1<<61 + 1), -2.5, json.Number("1e999"), true, nil} {
		for _, v := range []any{map[int]any{9: "00386", 20: quantity}, record{386, quantity}} {
			want := "9=00386"
			if _, ok := v.(record); ok {
				want = "9=386"
			}
			got, err := client.PostFile(srv.URL, v)
			if err != nil || string(got) != want {
				t.Fatalf("%T 数量 %v，收到 %q，期望 %q，错误 %v", v, quantity, got, want, err)
			}
		}
	}
	direct, err := client.PostFile(srv.URL, map[string]any{"9": json.Number("386"), "20": 42})
	testcheck.NoError(t, err)
	testcheck.Equal(t, string(direct), "9=386")
	big := int64(1<<61 + 1)
	raw, err := client.Post(srv.URL, map[int]any{9: "00386", 20: big}, map[int]any{20: big})
	testcheck.NoError(t, err)
	testcheck.Equal(t, raw, "20=2305843009213693953&9=00386")
}
