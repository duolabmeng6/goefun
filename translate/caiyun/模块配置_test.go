package caiyun_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/translate/caiyun"
)

// TestNew彩云小译 验证彩云小译的语言映射和初始化参数约定。
func TestNew彩云小译(t *testing.T) {
	svc := caiyun.New彩云小译("")
	if got, want := svc.E取初始化参数(), []string{"Token"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}

// Test彩云小译_配置检查 缺少凭据时彩云小译返回错误及空译文。
func Test彩云小译_配置检查(t *testing.T) {
	svc := caiyun.New彩云小译("")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
