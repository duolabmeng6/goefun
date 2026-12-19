package eDingtalkBot_test

import (
	"context"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/eDingtalkBot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/logger"
)

// TestNewEDingtalkBot 多次构造得到独立的对象。
func TestNewEDingtalkBot(t *testing.T) {
	a, b := eDingtalkBot.NewEDingtalkBot(), eDingtalkBot.NewEDingtalkBot()
	if a == nil || a == b {
		t.Fatal("期望独立实例")
	}
}

// TestEDingtalkBot_E创建机器人 未提供应用参数时在客户端校验阶段返回错误。
func TestEDingtalkBot_E创建机器人(t *testing.T) {
	defer logger.SetLogger(logger.GetLogger())
	bot := eDingtalkBot.NewEDingtalkBot()
	handler := func(context.Context, *chatbot.BotCallbackDataModel) ([]byte, error) { return nil, nil }
	if err := bot.E创建机器人("", "", handler); err == nil || !strings.Contains(err.Error(), "AppCredentialConfigEmpty") {
		t.Fatalf("配置错误 %v", err)
	}
}
