package translatetest_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// Test模拟服务 核对工厂恢复、请求类型、固定响应及凭据拦截。
func Test模拟服务(t *testing.T) {
	s := &translatetest.Sample{Reply: "ok", Token: true}
	testcheck.Equal(t, s.E取状态码(), 200)
	restore := translatetest.Use(s)
	testcheck.Requiref(t, translatehttp.NewClient() == s, "未切换模拟客户端")
	restore()
	testcheck.Requiref(t, translatehttp.NewClient() != s, "未恢复默认客户端")
	if got, e := s.Get("local"); e != nil || got != "local" {
		t.Fatal(got, e)
	}
	for _, key := range []string{"Cookie", "COOKIE", "cookie", "COoKie"} {
		if _, e := s.Get("local", map[string]string{key: "example"}); e == nil {
			t.Fatal("遗漏会话头", key)
		}
	}
	for _, v := range []any{"{}", []byte("{}"), map[string]string{}} {
		if got, e := s.Post("local", v); e != nil || got != "ok" || s.Request != "{}" {
			t.Fatal(got, e, s.Request)
		}
	}
	if !reflect.DeepEqual(s.Actions, []string{"GET", "POST", "POST", "POST"}) {
		t.Fatal(s.Actions)
	}
	testcheck.Requiref(t, testcheck.ErrOf(s.Post("local", make(chan int))) != nil, "忽略非法请求正文")
	s.Fail = true
	testcheck.Requiref(t, testcheck.ErrOf(s.Get("local")) != nil, "未模拟获取失败")
	testcheck.Requiref(t, testcheck.ErrOf(s.Post("local", "")) != nil, "未模拟提交失败")
}

// 为测试提供本地应答，并在退出时恢复工厂。
func ExampleUse() {
	s := &translatetest.Sample{Reply: "本地"}
	defer translatetest.Use(s)()
	fmt.Println(translatehttp.NewClient() == s)
	// Output: true
}

// 返回固定响应并记录地址。
func ExampleSample_Get() {
	s := &translatetest.Sample{Reply: "成功"}
	out, err := s.Get("local")
	fmt.Println(out, s.Request, err)
	// Output: 成功 local <nil>
}

// 检查提交的请求正文。
func ExampleSample_Post() {
	s := &translatetest.Sample{Reply: "收到"}
	out, err := s.Post("local", []byte("你好"))
	fmt.Println(out, s.Request, err)
	// Output: 收到 你好 <nil>
}

// 客户端收到模拟应答时，调用方也能核对状态码。
func ExampleSample_E取状态码() {
	s := &translatetest.Sample{Reply: "ok"}
	fmt.Println(s.E取状态码())
	// Output: 200
}
