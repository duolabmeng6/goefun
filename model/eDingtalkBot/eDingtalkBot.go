package eDingtalkBot

import (
	"context"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/client"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/logger"
)

// EDingtalkBotI 描述流式机器人启动与聊天回调注册。
type EDingtalkBotI interface {

	// E创建机器人 注册消息处理函数并启动客户端。启动失败时返回错误，成功后持续等待消息。
	E创建机器人(clientId string, clientSecret string, onChatBotMessageReceived func(ctx context.Context, data *chatbot.BotCallbackDataModel) ([]byte, error)) error
}

// EDingtalkBot 持有启动流式客户端所用的应用配置。
type EDingtalkBot struct {
	clientId     string
	clientSecret string
	voiceMode    bool
}

// NewEDingtalkBot 创建未启动的钉钉流式机器人实例，构造时不会连接服务。
func NewEDingtalkBot() *EDingtalkBot {
	return &EDingtalkBot{}
}

// E创建机器人 保存应用凭据，注册聊天回调并启动流式客户端。配置或连接失败时返回错误。
//
// 此方法会更换 SDK 的全局日志器。启动成功后持续阻塞，没有提供取消接口，请勿在需要正常返回的调用链中同步启动。
func (a *EDingtalkBot) E创建机器人(clientId string, clientSecret string, onChatBotMessageReceived func(ctx context.Context, data *chatbot.BotCallbackDataModel) ([]byte, error)) error {
	a.clientId = clientId
	a.clientSecret = clientSecret

	logger.SetLogger(logger.NewStdTestLoggerWithDebug())
	cli := client.NewStreamClient(client.WithAppCredential(client.NewAppCredentialConfig(a.clientId, a.clientSecret)))
	cli.RegisterChatBotCallbackRouter(onChatBotMessageReceived)
	err := cli.Start(context.Background())
	if err != nil {
		return err
	}
	defer cli.Close()
	select {}
}
