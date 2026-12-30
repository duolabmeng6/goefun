package system_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/system"
)

// TestNew系统翻译 验证系统翻译的语言映射和初始化参数约定。
func TestNew系统翻译(t *testing.T) {
	svc := system.New系统翻译()
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en_US", "英语映射不符")
}
