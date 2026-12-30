package stream_test

import (
	"context"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dingtalk/stream"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
)

// TestNewEDingtalkBot 多次构造得到独立的对象。
func TestNewEDingtalkBot(t *testing.T) {
	a, b := stream.NewEDingtalkBot(), stream.NewEDingtalkBot()
	testcheck.Requiref(t, a != nil && a != b, "期望独立实例")
}

// TestEDingtalkBot_E创建机器人 未提供应用参数时在客户端校验阶段返回错误。
func TestEDingtalkBot_E创建机器人(t *testing.T) {
	bot := stream.NewEDingtalkBot()
	handler := func(context.Context, *chatbot.BotCallbackDataModel) ([]byte, error) { return nil, nil }
	if err := bot.E创建机器人("", "", handler); err == nil || !strings.Contains(err.Error(), "AppCredentialConfigEmpty") {
		t.Fatalf("配置错误 %v", err)
	}
}
