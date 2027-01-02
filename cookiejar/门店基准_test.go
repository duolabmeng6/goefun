package cookiejar_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cookiejar"
)

// Benchmark门店偏好 先保存展示设置，再重复查询店内同一页面，核对命中数量和顺序。
func Benchmark门店偏好(b *testing.B) {
	page := &url.URL{Scheme: "https", Host: "book.example", Path: "/shelf/zh/386"}
	for _, tc := range []struct {
		label          string
		total, visible int
	}{
		{"无设置", 0, 0}, {"单项", 1, 1}, {"前三项", 3, 3}, {"一页", 12, 12},
		{"多栏目", 96, 6}, {"无匹配", 96, 0}, {"较多设置", 96, 96}, {"两百项", 200, 200},
		{"大站少用", 4096, 9}, {"多栏常用", 640, 75}, {"偏好渐多", 257, 257},
		{"少量匹配", 4096, 17}, {"半数匹配", 1024, 512}, {"中等设置", 48, 32},
		{"刚过一页", 17, 17}, {"扩容一项", 4096, 33}, {"大量匹配", 4096, 4096},
	} {
		b.Run(tc.label, func(b *testing.B) {
			j, err := cookiejar.New(nil)
			if err != nil {
				b.Fatal(err)
			}
			values := make([]*http.Cookie, tc.total)
			for i := range values {
				path := "/shelf"
				if i >= tc.visible {
					path = "/orders"
				}
				values[i] = &http.Cookie{Name: fmt.Sprintf("font-%03d", i), Value: "regular", Path: path}
			}
			j.SetCookies(page, values)
			var got []*http.Cookie
			for b.Loop() {
				got = j.Cookies(page)
			}
			if len(got) != tc.visible || tc.visible == 0 && got != nil {
				b.Fatal(len(got), tc.visible)
			}
			for i, c := range got {
				if c.Name != values[i].Name || c.Value != values[i].Value {
					b.Fatal(i, c)
				}
			}
		})
	}
}
