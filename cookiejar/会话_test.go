package cookiejar_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cookiejar"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"golang.org/x/net/publicsuffix"
)

// TestJar_JsonDeserialize 保留会话和 Secure 属性，非法 JSON 不覆盖原记录。
func TestJar_JsonDeserialize(t *testing.T) {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	testcheck.NoError(t, err)
	u := &url.URL{Scheme: "https", Host: "example.com", Path: "/"}
	jar.SetCookies(u, []*http.Cookie{{Name: "lang", Value: "zh", Secure: true}})
	data, err := jar.JsonSerialize()
	testcheck.Requiref(t, err == nil && json.Valid(data), "未生成有效数据 %v", err)
	next, err := cookiejar.New(nil)
	testcheck.NoError(t, err)
	if err = next.JsonDeserialize(data); err != nil {
		t.Fatal(err)
	}
	if err = next.JsonDeserialize([]byte("{")); err == nil {
		t.Fatal("损坏的输入应返回错误")
	}
	testcheck.Requiref(t, next.Get("lang") == "zh" && next.Get("absent") == "" && len(next.Entries()) == 1, "记录未还原")
	if got := next.Cookies(u); len(got) != 1 || got[0].Value != "zh" {
		t.Fatalf("未还原 HTTPS Cookie %v", got)
	}
	u.Scheme = "http"
	testcheck.Requiref(t, len(next.Cookies(u)) == 0, "HTTP 请求不应携带 Secure 条目")
	next.SetEntries(make(map[string]map[string]cookiejar.Entry))
	testcheck.Checkf(t, next.Get("lang") == "" && len(next.Entries()) == 0 && jar.Get("lang") == "zh", "替换容器相互干扰")
}
