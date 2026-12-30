package baidu_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/baidu"
)

// TestNew百度翻译 验证百度翻译的语言映射和初始化参数约定。
func TestNew百度翻译(t *testing.T) {
	svc := baidu.New百度翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"appid", "secret"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test百度翻译_配置检查 缺少凭据时百度翻译返回错误及空译文。
func Test百度翻译_配置检查(t *testing.T) {
	svc := baidu.New百度翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
