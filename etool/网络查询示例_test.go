package etool

import "fmt"

// 使用包内测试辅助函数固定出口地址。实际调用会请求公网服务，地址随网络环境变化。
func ExampleE获取本机ip() {
	restore := useLocalIPResponses()
	defer restore()
	fmt.Println(E获取本机ip())
	// Output:
	// 203.0.113.8
}

// 使用文档专用地址和包内测试样本演示字段顺序。实际调用会访问外部服务。
func ExampleE获取ip信息() {
	restore := useLocalIPResponses()
	defer restore()
	fmt.Println(E获取ip信息("203.0.113.8"))
	// Output:
	// 示例国 示例省 示例市 示例网络
}
