package aliyun

import (
	"errors"
	"fmt"

	alimt20181012 "github.com/alibabacloud-go/alimt-20181012/v2/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/tea"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
)

// E阿里云翻译 保存阿里云翻译所需的设置及语言映射。
type E阿里云翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New阿里云翻译 保存阿里云访问配置和服务语言映射，构造时不连接服务。
func New阿里云翻译(appID, key string) *E阿里云翻译 {
	return &E阿里云翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E阿里云翻译) E取初始化参数() []string {
	return []string{"Access Key ID", "Access Key Secret"}
}

// E翻译 向阿里云提交纯文本并返回通用场景的译文。缺少凭据、初始化或请求失败、响应缺少译文时返回空字符串和错误。
func (b *E阿里云翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	client, err := createClient(tea.String(b.AppID), tea.String(b.Key))
	if err != nil {
		return "", err
	}

	return b.translateGeneral(client, text, from, to)
}

// createClient 用提供的凭据和固定的机器翻译服务地址初始化阿里云客户端，返回 SDK 配置错误。
func createClient(accessKeyId, accessKeySecret *string) (*alimt20181012.Client, error) {
	return alimt20181012.NewClient(&openapi.Config{
		AccessKeyId:     accessKeyId,
		AccessKeySecret: accessKeySecret,
		Endpoint:        tea.String("mt.cn-hangzhou.aliyuncs.com"),
	})
}

// translateGeneral 转换源语言和目标语言的编码，调用通用翻译接口。保留 SDK 错误，区分缺失的译文字段和空译文。
func (b *E阿里云翻译) translateGeneral(client *alimt20181012.Client, text, from, to string) (string, error) {
	from, to = langmap.Pair(from, to, b.E语言转转换键值)
	resp, err := client.TranslateGeneral(&alimt20181012.TranslateGeneralRequest{
		TargetLanguage: tea.String(to),
		SourceLanguage: tea.String(from),
		SourceText:     tea.String(text),
		Scene:          tea.String("general"),
		FormatType:     tea.String("text"),
	})
	if err != nil {
		return "", err
	}
	if resp == nil || resp.Body == nil {
		return "", errors.New("阿里云翻译响应缺少正文")
	}
	body := resp.Body
	if body.Code != nil && *body.Code != 200 {
		return "", fmt.Errorf("阿里云翻译失败，错误码 %d", *body.Code)
	}
	if body.Data == nil || body.Data.Translated == nil {
		return "", errors.New("阿里云翻译响应缺少译文")
	}
	return *body.Data.Translated, nil
}
