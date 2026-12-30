package openai_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/openai"
)

// TestNewOpenAI翻译 验证OpenAI翻译的语言映射和初始化参数约定。
func TestNewOpenAI翻译(t *testing.T) {
	svc := openai.NewOpenAI翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"prompt", "openai key"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
	testcheck.Requiref(t, svc.Prompt != "", "默认提示词缺失")
}

// TestOpenAI翻译_配置检查 缺少凭据时OpenAI翻译返回错误及空译文。
func TestOpenAI翻译_配置检查(t *testing.T) {
	svc := openai.NewOpenAI翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
