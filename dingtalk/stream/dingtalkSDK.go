// Package stream 提供钉钉流式机器人、令牌缓存和文件上传操作。
//
// 令牌与媒体请求使用 httpclient，请留意证书校验、凭据落盘与日志风险。
package stream

import (
	"errors"

	filecache "github.com/duolabmeng6/goefun/v3/cache/file"
	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/httpclient"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
)

// dingtalkAPI 保存令牌和媒体接口共用的服务地址，包内测试可使用回环服务。
var dingtalkAPI = "https://oapi.dingtalk.com"

// E钉钉取Token 优先从工作目录下的 cache 读取访问令牌，未命中时请求服务并尝试缓存 7100 秒。请求失败返回空串。
//
// 缓存文件名由两个参数拼接，文件内容和请求日志可能暴露敏感信息。请使用受控目录并限制日志访问。
func E钉钉取Token(appkey string, appsecret string) string {
	ec := filecache.NewFile缓存器("./cache/")
	get, err := ec.Get(appkey + appsecret)
	if err == nil {
		return convert.E到文本(get)
	}
	h := httpclient.NewHttp()
	ret, err := h.Get(dingtalkAPI + "/gettoken?appkey=" + appkey + "&appsecret=" + appsecret)
	if err != nil {
		return ""
	}
	access_token := jsondoc.Json解析文本(ret, "access_token")
	ec.Set(appkey+appsecret, access_token, 7100)

	return access_token
}

// E钉钉上传文件 将可信的本地文件作为 multipart 表单上传，返回媒体标识。请求失败或响应缺少 media_id 时返回错误。
//
// 底层 HTTP 客户端会输出请求地址并跳过服务端证书校验，地址中可能含有令牌。
func E钉钉上传文件(token string, path string) (string, error) {
	h := httpclient.NewHttp()

	ret, err := h.E访问(dingtalkAPI+"/media/upload?access_token="+token, "POST", "type=file&media="+"@file:"+path, "")
	if err != nil {
		return "", err
	}
	media_id := jsondoc.Json解析文本(string(ret), "media_id")
	if media_id == "" {

		return "", errors.New(jsondoc.Json解析文本(string(ret), "errmsg"))
	}

	return media_id, nil
}
