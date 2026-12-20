package tencent_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/translate/tencent"
)

// TestNew腾讯翻译 验证腾讯翻译的语言映射和初始化参数约定。
func TestNew腾讯翻译(t *testing.T) {
	svc := tencent.New腾讯翻译("", "")
	if got, want := svc.E取初始化参数(), []string{"SecretId", "SecretKey"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test腾讯翻译_配置检查 缺少凭据时腾讯翻译返回错误及空译文。
func Test腾讯翻译_配置检查(t *testing.T) {
	svc := tencent.New腾讯翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
