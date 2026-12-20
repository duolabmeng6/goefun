// Package stream 提供钉钉流式机器人、令牌缓存和文件上传操作。
//
// 令牌缓存仍包含会话数据，请限制缓存目录访问并避免记录请求参数。
package stream

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	filecache "github.com/duolabmeng6/goefun/v2/cache/file"
	"github.com/duolabmeng6/goefun/v2/internal/dingapi"
)

// dingtalkAPI 保存令牌和媒体接口共用的服务地址，包内测试可使用回环服务。
var dingtalkAPI = "https://oapi.dingtalk.com"

var tokenCache = filecache.NewFile缓存器("./cache/")

// E钉钉取Token 优先读取工作目录的 cache。成功令牌最多缓存 7100 秒，已知有效期时预留 100 秒，失败返回空串。
//
// 缓存文件名使用请求参数的 SHA-256 摘要。文件内容包含明文令牌，必须使用受控目录。
func E钉钉取Token(appkey string, appsecret string) string {
	query := url.Values{"appkey": {appkey}, "appsecret": {appsecret}}.Encode()
	key := fmt.Sprintf("dingtalk-%x", sha256.Sum256([]byte(query)))
	if v, err := tokenCache.Get(key); err == nil {
		if token, ok := v.(string); ok && token != "" {
			return token
		}
	}
	req, err := http.NewRequest(http.MethodGet, dingtalkAPI+"/gettoken?"+query, nil)
	if err != nil {
		return ""
	}
	var r dingapi.Response
	if dingapi.Do(req, 15*time.Second, &r) != nil || r.Token == "" {
		return ""
	}
	var ttl int64 = 7100
	if r.Seconds != "" {
		seconds, err := r.Seconds.Int64()
		if err != nil || seconds <= 0 {
			return ""
		}
		if seconds < 7200 {
			ttl = seconds - 100
		}
	}
	if ttl > 0 {
		_ = tokenCache.Set(key, r.Token, ttl)
	}
	return r.Token
}

// E钉钉上传文件 将本地普通文件作为 multipart 表单上传，返回媒体标识。请求或业务失败、缺少标识时返回错误。
//
// 文件内容从打开的文件流式读取。路径可以含有 & 和 =，文件名不能含回车或换行。
func E钉钉上传文件(token string, path string) (string, error) {
	name := filepath.Base(path)
	if strings.ContainsAny(name, "\r\n") {
		return "", errors.New("文件名不能包含换行符")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("仅支持上传普通文件")
	}

	// 只缓存两段表单边界，文件内容夹在中间。bytes.Buffer 的写操作不会返回错误。
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	_ = w.WriteField("type", "file")
	_, _ = w.CreateFormFile("media", name)
	split := form.Len()
	_ = w.Close()
	data := form.Bytes()
	body := io.MultiReader(bytes.NewReader(data[:split]), io.LimitReader(f, info.Size()), bytes.NewReader(data[split:]))
	req, err := http.NewRequest(http.MethodPost, dingtalkAPI+"/media/upload?access_token="+url.QueryEscape(token), body)
	if err != nil {
		return "", errors.New("钉钉上传地址无效")
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.ContentLength = int64(len(data)) + info.Size()
	var r dingapi.Response
	err = dingapi.Do(req, 60*time.Second, &r)
	if err != nil || r.Media == "" {
		msg := r.Message
		if token != "" {
			msg = strings.ReplaceAll(strings.ReplaceAll(msg, url.QueryEscape(token), "***"), token, "***")
		}
		if msg != "" {
			return "", errors.New(msg)
		}
		if err == nil {
			err = errors.New("未收到有效媒体标识")
		}
		return "", err
	}
	return r.Media, nil
}
