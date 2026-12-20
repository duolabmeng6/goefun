package sogou

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// 用包内的固定应答验证搜狗免费翻译的译文提取，未发送网络请求。
func ExampleE搜狗免费翻译_E翻译() {
	sample := &translatetest.Sample{Reply: `{"dit":"你好"}`}
	defer translatetest.Use(sample)()
	service := New搜狗免费翻译()
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}
