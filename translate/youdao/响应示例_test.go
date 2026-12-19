package youdao

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/internal/translatetest"
)

// 用包内的固定应答验证有道翻译的译文提取，未发送网络请求。
func ExampleE有道翻译_E翻译_response() {
	sample := &translatetest.Sample{Reply: `{"translation":"你好"}`}
	defer translatetest.Use(sample)()
	service := New有道翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	// Output:
	// 你好
}

// 查看签名文本的字节截取规则。
func ExampleE有道翻译_Truncate() {
	svc := New有道翻译("", "")
	fmt.Println(svc.Truncate("1234567890abc1234567890"))
	// Output:
	// 1234567890231234567890
}

// 用本地样本核对摘要的十六进制长度。
func ExampleE有道翻译_Encrypt() {
	svc := New有道翻译("", "")
	fmt.Println(len(svc.Encrypt("sample")))
	// Output:
	// 64
}
