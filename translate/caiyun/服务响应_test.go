package caiyun

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// Test彩云小译_E翻译 核对彩云小译的请求方法、样本文本、译文提取和请求错误。
func Test彩云小译_E翻译(t *testing.T) {
	sample := &translatetest.Sample{Reply: `{"target":"你好"}`}
	defer translatetest.Use(sample)()
	service := New彩云小译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	testcheck.Checkf(t, err == nil && result == "你好", "译文 %q，错误 %v", result, err)
	if strings.Join(sample.Actions, " ") != "POST" || !strings.Contains(sample.Request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.Fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}
