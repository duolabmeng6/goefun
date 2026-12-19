package iciba

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/internal/translatetest"
)

// 用包内的固定应答验证爱词霸免费翻译的译文提取，未发送网络请求。
func ExampleE爱词霸免费翻译_E翻译() {
	sample := &translatetest.Sample{Reply: `{"content":{"out":"你好"}}`}
	defer translatetest.Use(sample)()
	service := New爱词霸免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}
