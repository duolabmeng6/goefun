package sogou

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// Test搜狗免费翻译_E翻译 核对搜狗免费翻译的请求方法、样本文本、译文提取和请求错误。
func Test搜狗免费翻译_E翻译(t *testing.T) {
	sample := &translatetest.Sample{Reply: `{"dit":"你好"}`}
	defer translatetest.Use(sample)()
	service := New搜狗免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	testcheck.Checkf(t, err == nil && result == "你好", "译文 %q，错误 %v", result, err)
	if strings.Join(sample.Actions, " ") != "GET" || !strings.Contains(sample.Request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.Reply = `<html><script>data = {"a":"dit", "dit" : "站点\n\"甲\""};</script></html>`
	testcheck.Result(service.E翻译("hello", "en_US", "zh_CN")).Require(t, "站点\n\"甲\"", "网页内嵌译文")
	sample.Fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}
