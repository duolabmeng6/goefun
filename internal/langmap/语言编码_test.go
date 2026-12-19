package langmap_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
)

// Test独立语言映射 验证自动检测值可选，修改一份映射不会污染其他服务。
func Test独立语言映射(t *testing.T) {
	a, b := langmap.Codes(""), langmap.Codes("auto")
	if len(a) != 216 || len(a) != len(b) || a["Auto"] != "" || b["Auto"] != "auto" {
		t.Fatal("语言数量或自动检测值不匹配")
	}
	for k, v := range a {
		if k != "Auto" && b[k] != v {
			t.Fatalf("语言映射不匹配 %s", k)
		}
		delete(a, k)
	}
	if len(b) != 216 || langmap.Codes("")["English"] != "en" {
		t.Fatal("修改影响了其他实例")
	}
}

// 两个实例可为自动检测语言设置不同的代码。
func ExampleCodes() {
	fmt.Println(langmap.Codes("")["English"], langmap.Codes("auto")["Auto"])
	// Output:
	// en auto
}
