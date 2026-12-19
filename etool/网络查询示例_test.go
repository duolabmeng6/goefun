package etool_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/etool"
)

// 测试中使用固定响应。实际调用会请求公网服务，地址随网络环境变化。
func ExampleE获取本机ip() {
	fmt.Println(etool.E获取本机ip())
	// Output:
	// 203.0.113.8
}

// 使用文档专用地址及本地测试响应演示字段顺序。实际调用会访问外部服务。
func ExampleE获取ip信息() {
	fmt.Println(etool.E获取ip信息("203.0.113.8"))
	// Output:
	// 示例国 示例省 示例市 示例网络
}
