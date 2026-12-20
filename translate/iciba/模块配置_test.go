package iciba_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/translate/iciba"
)

// TestNew爱词霸免费翻译 验证爱词霸免费翻译的语言映射和初始化参数约定。
func TestNew爱词霸免费翻译(t *testing.T) {
	svc := iciba.New爱词霸免费翻译()
	if got, want := svc.E取初始化参数(), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if svc.E语言转转换键值["English"] != "en" {
		t.Error("英语映射不符")
	}
}
