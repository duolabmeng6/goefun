package cookiejar_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/duolabmeng6/goefun/v2/src/cookiejar"
	"golang.org/x/net/publicsuffix"
)

// 只有一个同名条目时取出本地偏好。
func ExampleJar_Get() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	fmt.Println(jar.Get("lang"))
	// Output:
	// zh
}

// 检查已保存的站点数量。
func ExampleJar_Entries() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	fmt.Println(len(jar.Entries()))
	// Output:
	// 1
}

// 独占使用容器时将所有条目替换为空映射。
func ExampleJar_SetEntries() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	jar.SetEntries(make(map[string]map[string]cookiejar.Entry))
	fmt.Println(len(jar.Entries()))
	// Output:
	// 0
}

// Secure 条目只出现在 HTTPS 请求中。
func ExampleJar_Cookies() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	fmt.Println(len(jar.Cookies(u)))
	u.Scheme = "http"
	fmt.Println(len(jar.Cookies(u)))
	// Output:
	// 1
	// 0
}

// 按来源地址写入语言偏好。
func ExampleJar_SetCookies() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	for _, c := range jar.Cookies(u) {
		fmt.Println(c.Name, c.Value)
	}
	// Output:
	// lang zh
}

// 确认导出数据可作为 JSON 读取，避免直接打印会话内容。
func ExampleJar_JsonSerialize() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	data, err := jar.JsonSerialize()
	if err != nil {
		panic(err)
	}
	fmt.Println(json.Valid(data))
	// Output:
	// true
}

// 在另一个容器中恢复已保存的偏好。
func ExampleJar_JsonDeserialize() {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	data, err := jar.JsonSerialize()
	if err != nil {
		panic(err)
	}
	next, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		panic(err)
	}
	if err := next.JsonDeserialize(data); err != nil {
		panic(err)
	}
	fmt.Println(next.Get("lang"))
	// Output:
	// zh
}
