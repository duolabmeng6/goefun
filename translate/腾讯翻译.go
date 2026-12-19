package translate

import (
	"errors"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/jsondoc"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	errors2 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tmt "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tmt/v20180321"
)

// 腾讯翻译 保存腾讯翻译所需的设置及语言映射。
type 腾讯翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New腾讯翻译 保存腾讯云访问凭据和语言映射，创建时不发请求。
func New腾讯翻译(appID, key string) *腾讯翻译 {
	return &腾讯翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *腾讯翻译) E取初始化参数() []string {
	return []string{"SecretId", "SecretKey"}
}

// E翻译 调用腾讯云文本翻译服务并读取目标文本。凭据为空或 SDK 调用失败时返回错误。
func (b *腾讯翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	语言列表 := New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	credential := common.NewCredential(
		b.AppID,
		b.Key,
	)
	// 实例化一个client选项，可选的，没有特殊需求可以跳过
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "tmt.tencentcloudapi.com"
	// 实例化要请求产品的client对象,clientProfile是可选的
	client, _ := tmt.NewClient(credential, "ap-beijing", cpf)

	// 实例化一个请求对象,每个接口都会对应一个request对象
	request := tmt.NewTextTranslateRequest()

	request.SourceText = common.StringPtr(text)
	request.Source = common.StringPtr(from)
	request.Target = common.StringPtr(to)
	request.ProjectId = common.Int64Ptr(0)

	// 返回的resp是一个TextTranslateResponse的实例，与请求对象对应
	response, err := client.TextTranslate(request)
	if _, ok := err.(*errors2.TencentCloudSDKError); ok {
		//fmt.Printf("An API error has returned: %s", err)
		return "", err

	}
	if err != nil {
		return "", err
	}
	// 输出json格式的字符串回包
	//fmt.Printf("%s", response.ToJsonString())

	翻译结果 := jsondoc.Json解析文本(response.ToJsonString(), "Response.TargetText")

	return 翻译结果, nil
}
