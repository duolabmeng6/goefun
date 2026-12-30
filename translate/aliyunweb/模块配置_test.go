package aliyunweb_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/aliyunweb"
)

// TestNew阿里云免费翻译 验证阿里云免费翻译的语言映射和初始化参数约定。
func TestNew阿里云免费翻译(t *testing.T) {
	svc := aliyunweb.New阿里云免费翻译()
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}
