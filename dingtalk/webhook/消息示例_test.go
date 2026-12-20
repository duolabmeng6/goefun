package webhook_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/duolabmeng6/goefun/v2/dingtalk/webhook"
)

// 创建实例只保存配置，示例使用虚构地址。
func ExampleNew钉钉机器人() {
	address := "https://example.invalid/hook?access_token=demo"
	bot := webhook.New钉钉机器人(address, "example")
	fmt.Println(bot.WebHookUrl == address)
	// Output:
	// true
}

// 通过本地回调演示文本消息的成功应答。
func ExampleE钉钉机器人_E发送文本消息() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"errcode":0}`)
	}))
	defer server.Close()
	bot := webhook.New钉钉机器人(server.URL+"?access_token=demo", "example")
	err := bot.E发送文本消息("就绪", 0)
	fmt.Println(err == nil)
	// Output:
	// true
}

// 通过本地回调演示 Markdown 请求完成，真实发送还需核对服务端状态。
func ExampleE钉钉机器人_E发送markdown消息() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"errcode":0}`)
	}))
	defer server.Close()
	bot := webhook.New钉钉机器人(server.URL+"?access_token=demo", "example")
	err := bot.E发送markdown消息("通知", "**就绪**", 0)
	fmt.Println(err == nil)
	// Output:
	// true
}
