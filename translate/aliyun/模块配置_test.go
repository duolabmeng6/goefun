package aliyun_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/aliyun"
)

// TestNew阿里云翻译 验证阿里云翻译的语言映射和初始化参数约定。
func TestNew阿里云翻译(t *testing.T) {
	svc := aliyun.New阿里云翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"Access Key ID", "Access Key Secret"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test阿里云翻译_配置检查 缺少凭据时阿里云翻译返回错误及空译文。
func Test阿里云翻译_配置检查(t *testing.T) {
	svc := aliyun.New阿里云翻译("", "")
	if v, err := svc.E翻译("hello", "en_US", "zh_CN"); err == nil || v != "" {
		t.Errorf("缺少配置时得到 %q，错误 %v", v, err)
	}
}
