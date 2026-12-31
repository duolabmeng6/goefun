package ip

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// useLocalIPResponses 让当前用例只读取固定样本，返回恢复原请求方法的函数。
func useLocalIPResponses() func() {
	original := queryIP
	queryIP = func(_ *httpclient.Ehttp, addr string, _ ...any) (string, error) {
		switch addr {
		case "https://www.taobao.com/help/getip.php":
			return `{ip:"203.0.113.8"}`, nil
		case "http://ip.taobao.com/service/getIpInfo.php?ip=203.0.113.8":
			return `{"data":{"country":"示例国","region":"示例省","city":"示例市","isp":"示例网络"}}`, nil
		default:
			return "", errors.New("未配置的本地样本")
		}
	}
	return func() { queryIP = original }
}

// TestE获取本机ip 验证固定响应的提取和请求失败的回退值。
func TestE获取本机ip(t *testing.T) {
	t.Cleanup(useLocalIPResponses())
	testcheck.RequireEqualf(t, E获取本机ip(), "203.0.113.8", "出口地址")
	queryIP = func(_ *httpclient.Ehttp, _ string, _ ...any) (string, error) { return "", errors.New("offline") }
	testcheck.RequireEqualf(t, E获取本机ip(), "", "查询失败")
}

// TestE获取ip信息 验证响应字段顺序、请求地址和失败回退。
func TestE获取ip信息(t *testing.T) {
	t.Cleanup(useLocalIPResponses())
	testcheck.Equalf(t, E获取ip信息("203.0.113.8"), "示例国 示例省 示例市 示例网络", "查询结果")
	testcheck.Equalf(t, E获取ip信息("192.0.2.1"), "", "失败时")
}

// Test归属结果 回环服务提供失败页面、带旧地址的业务拒绝、缺失位置和不同字段类型。
func Test归属结果(t *testing.T) {
	old := queryIP
	t.Cleanup(func() { queryIP = old })
	service := func(status int, body string) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(status)
			io.WriteString(w, body)
		}))
		t.Cleanup(srv.Close)
		queryIP = func(c *httpclient.Ehttp, url string, _ ...any) (string, error) {
			if url != "https://www.taobao.com/help/getip.php" && url != "http://ip.taobao.com/service/getIpInfo.php?ip=2001%3Adb8%3A%3A1" {
				t.Fatal("查询值未经编码")
			}
			return c.Get(srv.URL)
		}
	}
	for _, tc := range []struct {
		code      int
		raw, want string
	}{
		{200, `{"code":0,"data":{"country":"本地","city":"北店","isp":102}}`, "本地  北店 102"},
		{200, `{"code":"0","data":{"isp":false}}`, "   false"},
		{200, `{"code":1,"data":{"country":"旧记录"}}`, ""},
		{200, `{"code":1,"data":"无记录"}`, ""},
		{200, `{"code":"1","data":{"country":"上次地点"}}`, ""},
		{200, `{"data":{"Country":"旧键名","city":"南店"}}`, "  南店 "},
		{200, `{"data":{}}`, ""},
		{200, `{"data":{"country":"","city":null}}`, ""},
		{200, `<html>未找到</html>`, ""},
		{503, `{"data":{"country":"错误"}}`, ""},
	} {
		service(tc.code, tc.raw)
		testcheck.Equal(t, E获取ip信息("2001:db8::1"), tc.want)
	}
	service(503, `{ip:"203.0.113.8"}`)
	testcheck.Equal(t, E获取本机ip(), "")
}
