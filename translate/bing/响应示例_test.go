package bing

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/internal/translatetest"
)

// 用包内的固定应答验证必应免费翻译的译文提取，未发送网络请求。
func ExampleE必应免费翻译_E翻译() {
	sample := &translatetest.Sample{Reply: `[{"translations":[{"text":"你好"}]}]`, Token: true}
	defer translatetest.Use(sample)()
	service := New必应免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}
