package aliyun

import (
	"errors"

	alimt20181012 "github.com/alibabacloud-go/alimt-20181012/v2/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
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

// E翻译 以通用场景提交纯文本并读取译文。缺少凭据或初始化失败时返回错误，部分服务异常可能导致空响应解引用。
func (b *E阿里云翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	client, _err := createClient(tea.String(b.AppID), tea.String(b.Key))
	if _err != nil {
		return "", _err
	}

	translateGeneralRequest := &alimt20181012.TranslateGeneralRequest{
		TargetLanguage: tea.String(to),
		SourceLanguage: tea.String(from),
		SourceText:     tea.String(text),
		Scene:          tea.String("general"),
		FormatType:     tea.String("text"),
	}
	var ret *alimt20181012.TranslateGeneralResponse
	runtime := &util.RuntimeOptions{}
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		// 复制代码运行请自行打印 API 的返回值
		ret, _err = client.TranslateGeneralWithOptions(translateGeneralRequest, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		var error = &tea.SDKError{}
		if _t, ok := tryErr.(*tea.SDKError); ok {
			error = _t
		} else {
			error.Message = tea.String(tryErr.Error())
		}
		// 如有需要，请打印 error
		_, _err = util.AssertAsString(error.Message)
		if _err != nil {
			return "", _err
		}
	}

	翻译结果 := jsondoc.Json解析文本(ret.Body.String(), "Data.Translated")

	return 翻译结果, nil
}

// createClient 用提供的凭据和固定的机器翻译服务地址初始化阿里云客户端，返回 SDK 配置错误。
func createClient(accessKeyId *string, accessKeySecret *string) (_result *alimt20181012.Client, _err error) {
	config := &openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: accessKeyId,
		// 必填，您的 AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("mt.cn-hangzhou.aliyuncs.com")
	_result = &alimt20181012.Client{}
	_result, _err = alimt20181012.NewClient(config)
	return _result, _err
}
