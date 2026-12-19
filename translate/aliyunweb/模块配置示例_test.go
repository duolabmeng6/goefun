package aliyunweb_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/translate/aliyunweb"
)

// 检查阿里云免费翻译无需额外配置的约定。
func ExampleNew阿里云免费翻译() {
	svc := aliyunweb.New阿里云免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE阿里云免费翻译_E取初始化参数() {
	svc := aliyunweb.New阿里云免费翻译()
	fmt.Println(svc.E取初始化参数())
	// Output:
	// []
}
