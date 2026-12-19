package eDingtalkBot_test

import (
	"context"
	"fmt"

	"github.com/duolabmeng6/goefun/v2/model/eDingtalkBot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/logger"
)

// 只创建实例，暂不启动连接。
func ExampleNewEDingtalkBot() {
	bot := eDingtalkBot.NewEDingtalkBot()
	fmt.Printf("%T\n", bot)
	// Output:
	// *eDingtalkBot.EDingtalkBot
}

// 空配置在启动前由 SDK 拒绝，不建立长连接。
func ExampleEDingtalkBot_E创建机器人() {
	defer logger.SetLogger(logger.GetLogger())
	bot := eDingtalkBot.NewEDingtalkBot()
	handler := func(context.Context, *chatbot.BotCallbackDataModel) ([]byte, error) { return nil, nil }
	err := bot.E创建机器人("", "", handler)
	fmt.Println(err != nil)
	// Output:
	// true
}
