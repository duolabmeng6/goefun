package aliyun

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNew阿里云翻译 验证阿里云翻译的语言映射和初始化参数约定。
func TestNew阿里云翻译(t *testing.T) {
	svc := New阿里云翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"Access Key ID", "Access Key Secret"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test阿里云翻译_配置检查 缺少凭据或只有空白时返回错误及空译文，不应提交原文。
func Test阿里云翻译_配置检查(t *testing.T) {
	original := rpcClient
	defer func() { rpcClient = original }()
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("不应提交正文") }))
	defer server.Close()
	rpcClient = &http.Client{Transport: localTransport{server.Listener.Addr().String(), server.Client().Transport}}
	for i, args := range [][2]string{{"", ""}, {"\t", "local"}, {"local", "\u3000"}} {
		got, err := New阿里云翻译(args[0], args[1]).E翻译("hello", "en_US", "zh_CN")
		testcheck.Checkf(t, got == "" && err != nil, "第 %d 组配置得到 %q 和 %v", i, got, err)
	}
}
