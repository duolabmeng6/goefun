// Package stream 提供钉钉流式机器人、令牌缓存和文件上传操作。
//
// 令牌缓存仍包含会话数据，请限制缓存目录访问并避免记录请求参数。
package stream

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"strings"

	filecache "github.com/duolabmeng6/goefun/v3/cache/file"
	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/httpclient"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
)

// dingtalkAPI 保存令牌和媒体接口共用的服务地址，包内测试可使用回环服务。
var dingtalkAPI = "https://oapi.dingtalk.com"

// E钉钉取Token 优先从工作目录下的 cache 读取访问令牌，未命中时请求服务并尝试缓存 7100 秒。请求失败返回空串。
//
// 缓存文件名使用请求参数的 SHA-256 摘要。文件内容包含明文令牌，必须使用受控目录。
func E钉钉取Token(appkey string, appsecret string) string {
	ec := filecache.NewFile缓存器("./cache/")
	query := url.Values{"appkey": {appkey}, "appsecret": {appsecret}}.Encode()
	key := fmt.Sprintf("dingtalk-%x", sha256.Sum256([]byte(query)))
	get, err := ec.Get(key)
	if err == nil {
		return convert.E到文本(get)
	}
	h := httpclient.NewHttp()
	ret, err := h.SetTimeOut(15).Get(dingtalkAPI + "/gettoken?" + query)
	if err != nil || h.E取状态码() != 200 {
		return ""
	}
	access_token := jsondoc.Json解析文本(ret, "access_token")
	if access_token != "" {
		_ = ec.Set(key, access_token, 7100)
	}

	return access_token
}

// E钉钉上传文件 将可信的本地文件作为 multipart 表单上传，返回媒体标识。请求失败或响应缺少 media_id 时返回错误。
//
// 请求参数按 URL 编码。上传路径沿用文件表单语法，不能包含 & 分隔符。
func E钉钉上传文件(token string, path string) (string, error) {
	h := httpclient.NewHttp()

	if strings.Contains(path, "&") {
		return "", errors.New("上传路径不能包含 &")
	}
	ret, err := h.SetTimeOut(60).E访问(dingtalkAPI+"/media/upload?access_token="+url.QueryEscape(token), "POST", "type=file&media="+"@file:"+path, "")
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			return "", fmt.Errorf("钉钉上传失败，%w", requestErr.Err)
		}
		return "", err
	}
	media_id := jsondoc.Json解析文本(string(ret), "media_id")
	if media_id == "" || h.E取状态码() != 200 {
		message := jsondoc.Json解析文本(string(ret), "errmsg")
		if message == "" {
			message = "未收到有效媒体标识"
		}
		return "", errors.New(message)
	}

	return media_id, nil
}
