package tencent

import (
	"errors"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tmt "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tmt/v20180321"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E腾讯翻译 保存腾讯翻译所需的设置及语言映射。
type E腾讯翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New腾讯翻译 保存腾讯云访问凭据和语言映射，创建时不发请求。
func New腾讯翻译(appID, key string) *E腾讯翻译 {
	return &E腾讯翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E腾讯翻译) E取初始化参数() []string {
	return []string{"SecretId", "SecretKey"}
}

// E翻译 调用腾讯云文本翻译服务并读取目标文本。凭据为空、SDK 调用失败或响应缺少译文时返回错误。
func (b *E腾讯翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	cfg := profile.NewClientProfile()
	cfg.HttpProfile.Endpoint = "tmt.tencentcloudapi.com"
	client, err := tmt.NewClient(common.NewCredential(b.AppID, b.Key), "ap-beijing", cfg)
	if err != nil {
		return "", err
	}
	request := tmt.NewTextTranslateRequest()
	request.SourceText = common.StringPtr(text)
	request.Source = common.StringPtr(from)
	request.Target = common.StringPtr(to)
	request.ProjectId = common.Int64Ptr(0)
	response, err := client.TextTranslate(request)
	if err != nil {
		return "", err
	}
	if response == nil || response.Response == nil || response.Response.TargetText == nil {
		return "", errors.New("腾讯翻译响应缺少译文")
	}
	return *response.Response.TargetText, nil
}
