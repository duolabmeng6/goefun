package baidu

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// 用包内的固定应答验证百度翻译的译文提取，未发送网络请求。
func ExampleE百度翻译_E翻译_response() {
	sample := &translatetest.Sample{Reply: `{"trans_result":[{"dst":"你好"}]}`}
	defer translatetest.Use(sample)()
	service := New百度翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}
