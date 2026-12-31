package baidu

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v2/random"
)

// E百度翻译 保存百度翻译所需的设置及语言映射。
type E百度翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New百度翻译 保存应用标识、密钥和百度语言标识映射，创建时不发请求。
func New百度翻译(appID, key string) *E百度翻译 {
	return &E百度翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.BaiduCodes(),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E百度翻译) E取初始化参数() []string {
	return []string{"appid", "secret"}
}

// E翻译 将区域标识转成百度接口编码，发起翻译并返回首个结果。任一凭据为空或只有空白字符、访问失败或译文缺失时返回错误。
func (b *E百度翻译) E翻译(text, from, to string) (string, error) {
	if strings.TrimSpace(b.AppID) == "" || strings.TrimSpace(b.Key) == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	from, to = langmap.Pair(from, to, b.E语言转转换键值)

	salt := strconv.Itoa(random.E取随机数(32768, 65536))
	hash := md5.Sum([]byte(b.AppID + text + salt + b.Key))
	params := url.Values{
		"appid": {b.AppID},
		"q":     {text},
		"from":  {from},
		"to":    {to},
		"salt":  {salt},
		"sign":  {hex.EncodeToString(hash[:])},
	}
	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Get("https://api.fanyi.baidu.com/api/trans/vip/translate?" + params.Encode())
	if err2 != nil {
		return "", errors.New("访问失败")
	}
	return translatehttp.Text(eh, 返回文本, nil, "trans_result", "0", "dst")
}
