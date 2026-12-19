package translate

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/httpclient"
)

// TestDeepL免费翻译_E翻译 核对DeepL免费翻译的请求方法、样本文本、译文提取和请求错误。
func TestDeepL免费翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"result":{"texts":[{"text":"你好"}]}}`}
	defer useTranslationSample(sample)()
	service := NewDeepL免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	if !strings.Contains(sample.request, `"target_lang":"ZH"`) || !strings.Contains(sample.request, `"source_lang_user_selected":"EN"`) {
		t.Error("区域映射错误")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// TestDeepL翻译_E翻译 核对DeepL翻译的请求方法、样本文本、译文提取和请求错误。
func TestDeepL翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"translations":[{"text":"你好"}]}`}
	defer useTranslationSample(sample)()
	service := NewDeepL翻译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	if sample.request != "text=hello&target_lang=ZH&source_lang=EN" {
		t.Error("源语言与目标语言参数错误")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test百度翻译_E翻译 核对百度翻译的请求方法、样本文本、译文提取和请求错误。
func Test百度翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"trans_result":[{"dst":"你好"}]}`}
	defer useTranslationSample(sample)()
	service := New百度翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "GET" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test有道翻译_E翻译 核对有道翻译的请求方法、样本文本、译文提取和请求错误。
func Test有道翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"translation":"你好"}`}
	defer useTranslationSample(sample)()
	service := New有道翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test彩云小译_E翻译 核对彩云小译的请求方法、样本文本、译文提取和请求错误。
func Test彩云小译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"target":"你好"}`}
	defer useTranslationSample(sample)()
	service := New彩云小译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test必应免费翻译_E翻译 核对必应免费翻译的请求方法、样本文本、译文提取和请求错误。
func Test必应免费翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `[{"translations":[{"text":"你好"}]}]`, token: true}
	defer useTranslationSample(sample)()
	service := New必应免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "GET POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test搜狗免费翻译_E翻译 核对搜狗免费翻译的请求方法、样本文本、译文提取和请求错误。
func Test搜狗免费翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"dit":"你好"}`}
	defer useTranslationSample(sample)()
	service := New搜狗免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "GET" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test阿里云免费翻译_E翻译 核对阿里云免费翻译的请求方法、样本文本、译文提取和请求错误。
func Test阿里云免费翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"data":{"translateText":"你&amp;好"}}`}
	defer useTranslationSample(sample)()
	service := New阿里云免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你&好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "GET" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test爱词霸免费翻译_E翻译 核对爱词霸免费翻译的请求方法、样本文本、译文提取和请求错误。
func Test爱词霸免费翻译_E翻译(t *testing.T) {
	sample := &translationSample{reply: `{"content":{"out":"你好"}}`}
	defer useTranslationSample(sample)()
	service := New爱词霸免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil || result != "你好" {
		t.Errorf("译文 %q，错误 %v", result, err)
	}
	if strings.Join(sample.actions, " ") != "POST" || !strings.Contains(sample.request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test默认翻译客户端 默认工厂每次创建相互独立的 HTTP 客户端。
func Test默认翻译客户端(t *testing.T) {
	a, b := newTranslationClient(), newTranslationClient()
	if a == b {
		t.Fatal("重复使用同一客户端")
	}
	if _, ok := a.(*httpclient.Ehttp); !ok {
		t.Fatal("生产工厂未使用 httpclient")
	}
}

// Test有道翻译_签名输入 按既有接口约定核对字节长度边界与标准摘要的十六进制表示。
func Test有道翻译_签名输入(t *testing.T) {
	svc := New有道翻译("", "")
	for _, tc := range []struct{ input, want string }{
		{"12345678901234567890", "12345678901234567890"},
		{"1234567890abc1234567890", "1234567890231234567890"},
	} {
		if got := svc.Truncate(tc.input); got != tc.want {
			t.Errorf("输入 %q 得到 %q，期望 %q", tc.input, got, tc.want)
		}
	}
	sum := sha256.Sum256([]byte("sample"))
	if got := svc.Encrypt("sample"); got != hex.EncodeToString(sum[:]) {
		t.Error("与标准库摘要不一致")
	}
}
