package system_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/translate/system"
)

// 检查系统翻译无需额外配置的约定。
func ExampleNew系统翻译() {
	svc := system.New系统翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE系统翻译_E取初始化参数() {
	svc := system.New系统翻译()
	fmt.Println(svc.E取初始化参数())
	// Output:
	// []
}
