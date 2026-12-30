package volcengine_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/volcengine"
)

// TestNew火山翻译 验证火山翻译的语言映射和初始化参数约定。
func TestNew火山翻译(t *testing.T) {
	svc := volcengine.New火山翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"AccessKey", "SecretKey"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test火山翻译_配置检查 缺少凭据时火山翻译返回错误及空译文。
func Test火山翻译_配置检查(t *testing.T) {
	svc := volcengine.New火山翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
