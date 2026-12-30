package httpclient_test

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test代理切换属性 通过两个独立的本地服务验证代理选择、凭据轮换及单次直连后的恢复。
func Test代理切换属性(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testcheck.Checkf(t, r.Header.Get("Proxy-Authorization") == "" && r.Header.Get("Authorization") == "", "直连不应携带代理凭据")
		fmt.Fprint(w, "direct")
	}))
	defer origin.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !r.URL.IsAbs() || r.URL.String() != origin.URL+"/request" || r.Header.Get("Authorization") != "" {
			t.Errorf("代理请求地址或认证位置不正确 %s", r.URL)
		}
		fmt.Fprint(w, "proxy "+r.Header.Get("Proxy-Authorization"))
	}))
	defer proxy.Close()
	c := httpclient.NewHttp()
	for _, address := range []string{proxy.URL, strings.TrimPrefix(proxy.URL, "http://")} {
		for _, auth := range []string{"", "demo:secret", "demo:含中文:@/%", "empty:", "", "user:edit"} {
			want := "proxy "
			if auth != "" {
				want += "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))
			}
			c.E设置全局HTTP代理(address, auth)
			for _, direct := range []bool{false, true, false, true, false} {
				out := want
				if direct {
					c.E设置本次不使用代理()
					out = "direct"
				}
				body, err := c.Get(origin.URL + "/request")
				if err != nil || body != out || c.Proxy != proxy.URL || c.ProxyAuth != auth || c.E代理方式 != 0 {
					t.Fatalf("地址 %s 单次直连 %t 请求是否正确 %t，错误 %v", address, direct, body == out, err)
				}
			}
		}
	}
	c.SetProxy("", "unused:unused")
	if body, err := c.Get(origin.URL); err != nil || body != "direct" {
		t.Fatalf("关闭代理后得到 %q，错误 %v", body, err)
	}
}

// Test代理隧道属性 本地代理只接收建连请求并拒绝转发，核对两类目标的凭据编码规则相同。
func Test代理隧道属性(t *testing.T) {
	got := make(chan string, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "CONNECT" || r.Header.Get("Authorization") != "" {
			t.Errorf("建连类型或凭据位置错误 %s", r.Method)
		}
		got <- r.Header.Get("Proxy-Authorization")
		w.WriteHeader(http.StatusProxyAuthRequired)
	}))
	defer proxy.Close()
	for _, auth := range []string{"", "demo:local", "demo:test:more", "demo:中文@%"} {
		c := httpclient.NewHttp().SetProxy(proxy.URL, auth).SetTimeOut(3)
		if _, err := c.Get("https://127.0.0.1:1/"); err == nil {
			t.Fatal("拒绝建连时应返回错误")
		}
		want := ""
		if auth != "" {
			want = "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))
		}
		select {
		case header := <-got:
			testcheck.Requiref(t, header == want, "代理凭据编码错误")
		default:
			t.Fatal("未收到建连请求")
		}
	}
}
