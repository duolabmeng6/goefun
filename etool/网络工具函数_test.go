package etool

import (
	"errors"
	"testing"

	"github.com/duolabmeng6/goefun/v3/httpclient"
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
	if got := E获取本机ip(); got != "203.0.113.8" {
		t.Fatalf("出口地址 %q", got)
	}
	queryIP = func(_ *httpclient.Ehttp, _ string, _ ...any) (string, error) { return "", errors.New("offline") }
	if got := E获取本机ip(); got != "" {
		t.Fatalf("查询失败得到 %q", got)
	}
}

// TestE获取ip信息 验证响应字段顺序、请求地址和失败回退。
func TestE获取ip信息(t *testing.T) {
	t.Cleanup(useLocalIPResponses())
	if got := E获取ip信息("203.0.113.8"); got != "示例国 示例省 示例市 示例网络" {
		t.Errorf("查询结果 %q", got)
	}
	if got := E获取ip信息("192.0.2.1"); got != "" {
		t.Errorf("失败时得到 %q", got)
	}
}
