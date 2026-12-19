package caiyun

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/internal/translatetest"
)

// 用包内的固定应答验证彩云小译的译文提取，未发送网络请求。
func ExampleE彩云小译_E翻译_response() {
	sample := &translatetest.Sample{Reply: `{"target":"你好"}`}
	defer translatetest.Use(sample)()
	service := New彩云小译("sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}
