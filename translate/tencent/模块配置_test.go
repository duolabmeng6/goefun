package tencent

import (
	"errors"
	"net/http"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNew腾讯翻译 验证腾讯翻译的语言映射和初始化参数约定。
func TestNew腾讯翻译(t *testing.T) {
	svc := New腾讯翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"SecretId", "SecretKey"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test腾讯翻译_配置检查 缺少凭据或只有空白时返回错误及空译文，不应提交原文。
func Test腾讯翻译_配置检查(t *testing.T) {
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = localTransport(func(*http.Request) (*http.Response, error) {
		t.Error("不应提交正文")
		return nil, errors.New("本地应答")
	})
	for i, args := range [][2]string{{"", ""}, {"\t", "local"}, {"local", "\u3000"}} {
		got, err := New腾讯翻译(args[0], args[1]).E翻译("hello", "en_US", "zh_CN")
		testcheck.Checkf(t, got == "" && err != nil, "第 %d 组配置得到 %q 和 %v", i, got, err)
	}
}
