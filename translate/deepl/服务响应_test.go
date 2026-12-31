package deepl

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// TestDeepL免费翻译_E翻译 核对DeepL免费翻译的请求方法、样本文本、译文提取和请求错误。
func TestDeepL免费翻译_E翻译(t *testing.T) {
	sample := &translatetest.Sample{Reply: `{"result":{"texts":[{"text":"你好"}]}}`}
	defer translatetest.Use(sample)()
	service := NewDeepL免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	testcheck.Checkf(t, err == nil && result == "你好", "译文 %q，错误 %v", result, err)
	if strings.Join(sample.Actions, " ") != "POST" || !strings.Contains(sample.Request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	if !strings.Contains(sample.Request, `"target_lang":"ZH"`) || !strings.Contains(sample.Request, `"source_lang_user_selected":"EN"`) {
		t.Error("区域映射错误")
	}
	sample.Fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// TestDeepL翻译_E翻译 核对DeepL翻译的请求方法、样本文本、译文提取和请求错误。
func TestDeepL翻译_E翻译(t *testing.T) {
	sample := &translatetest.Sample{Reply: `{"translations":[{"text":"你好"}]}`}
	defer translatetest.Use(sample)()
	if v, err := NewDeepL翻译("").E翻译("hello", "en_US", "zh_CN"); v != "" || err == nil || len(sample.Actions) != 0 {
		t.Fatal("未设置密钥时不应提交原文")
	}
	service := NewDeepL翻译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	testcheck.Checkf(t, err == nil && result == "你好", "译文 %q，错误 %v", result, err)
	if strings.Join(sample.Actions, " ") != "POST" || !strings.Contains(sample.Request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	testcheck.Checkf(t, sample.Request == "text=hello&target_lang=ZH&source_lang=EN", "源语言与目标语言参数错误")
	sample.Fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}
