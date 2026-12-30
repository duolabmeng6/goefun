package httpclient_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cookiejar"
	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test站点边界属性 不同站点不得通过公共后缀共享 Cookie。按旧规则保存的数据要重新分组，保留合法记录。
func Test站点边界属性(t *testing.T) {
	for _, suffix := range []string{"co.uk", "com.cn", "github.io"} {
		site := "a." + suffix
		src := &url.URL{Scheme: "https", Host: "www." + site, Path: "/"}
		batch := []*http.Cookie{{Name: "host", Value: "h"}, {Name: "site", Value: "s", Domain: "." + site}, {Name: "bad", Value: "b", Domain: "." + suffix}}
		for _, restore := range []bool{false, true} {
			jar := httpclient.NewHttp().Cookies
			if restore {
				old, _ := cookiejar.New(nil)
				old.SetCookies(src, batch)
				data, err := old.JsonSerialize()
				testcheck.NoError(t, err)
				testcheck.NoError(t, jar.JsonDeserialize(data))
			} else {
				jar.SetCookies(src, batch)
			}
			for host, want := range map[string]string{src.Host: "hs", site: "s", "api." + site: "s", "b." + suffix: "", suffix: ""} {
				got := ""
				for _, c := range jar.Cookies(&url.URL{Scheme: "https", Host: host, Path: "/"}) {
					got += c.Value
				}
				if got != want {
					t.Fatalf("恢复 %t，主机 %s，得到 %q，期待 %q", restore, host, got, want)
				}
			}
		}
	}
}
