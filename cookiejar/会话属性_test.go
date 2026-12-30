package cookiejar_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cookiejar"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test会话作用域属性 核对不同地址、路径与传输条件，持久化前后选择结果一致。
func Test会话作用域属性(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "demo.example.org", Path: "/docs/page"}
	for _, secure := range []bool{true, false} {
		jar, _ := cookiejar.New(nil)
		jar.SetCookies(base, []*http.Cookie{{Name: "a", Value: "1", Secure: secure, Path: "/docs"}})
		data, e := jar.JsonSerialize()
		testcheck.NoError(t, e)
		restored, _ := cookiejar.New(nil)
		if e = restored.JsonDeserialize(data); e != nil {
			t.Fatal(e)
		}
		for _, invalid := range []string{"null", "{", "[]", "false"} {
			if restored.JsonDeserialize([]byte(invalid)) == nil || restored.Get("a") != "1" {
				t.Fatalf("无效内容影响会话 %q", invalid)
			}
		}
		for _, host := range []string{"demo.example.org", "other.example.org", "sub.demo.example.org"} {
			for _, scheme := range []string{"https", "http"} {
				for _, path := range []string{"/", "/docs", "/docs/abc", "/docs-old"} {
					u := &url.URL{Scheme: scheme, Host: host, Path: path}
					want := host == base.Host && (scheme == "https" || !secure) && (path == "/docs" || path == "/docs/abc")
					for _, j := range []*cookiejar.Jar{jar, restored} {
						if got := j.Cookies(u); (len(got) == 1) != want {
							t.Fatalf("%s 安全标志 %t 选择错误", u, secure)
						}
					}
				}
			}
		}
		restored.SetEntries(nil)
		restored.SetCookies(base, []*http.Cookie{{Name: "b", Value: "2"}})
		testcheck.Requiref(t, restored.Get("a") == "" && restored.Get("b") == "2", "清空后不可用")
	}
}

// Test并发会话属性 独立键的读写与 JSON 快照并发执行，序列化始终有效且各键最终值不丢失。
func Test并发会话属性(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	u := &url.URL{Scheme: "https", Host: "example.org", Path: "/"}
	var wg sync.WaitGroup
	for k := 0; k < 4; k++ {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			for i := 0; i < 60; i++ {
				v := fmt.Sprint(i)
				jar.SetCookies(u, []*http.Cookie{{Name: key, Value: v}})
				if data, e := jar.JsonSerialize(); e != nil || !json.Valid(data) || jar.Get(key) != v {
					t.Error("会话读写不一致")
					return
				}
			}
		}(fmt.Sprintf("item%d", k))
	}
	wg.Wait()
	testcheck.Requiref(t, len(jar.Cookies(u)) == 4, "丢失会话条目")
}
