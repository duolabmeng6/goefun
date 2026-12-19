package system_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v3/translate/system"
)

// TestNew系统翻译 验证系统翻译的语言映射和初始化参数约定。
func TestNew系统翻译(t *testing.T) {
	svc := system.New系统翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en_US" {
		t.Error("英语映射不符")
	}
}
