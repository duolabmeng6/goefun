package iciba

import (
	"crypto/md5"
	"encoding/hex"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E爱词霸免费翻译 保存爱词霸免费翻译所需的设置及语言映射。
type E爱词霸免费翻译 struct {
	E语言转转换键值 map[string]string
}

// New爱词霸免费翻译 创建爱词霸网页翻译实例并准备区域映射，无需初始化参数。
func New爱词霸免费翻译() *E爱词霸免费翻译 {
	return &E爱词霸免费翻译{
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E爱词霸免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// E翻译 向网页服务提交文本和语言对，返回 content.out 字段。请求失败时返回错误。
func (b *E爱词霸免费翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	eh := translatehttp.NewClient()
	key := "6key_web_fanyiifanyiweb8hc9s98e" + strings.TrimSpace(text)
	hash := md5.New()
	hash.Write([]byte(key))
	md5Hash := hash.Sum(nil)
	sign := hex.EncodeToString(md5Hash)[:16]

	params := url.Values{}
	params.Set("c", "trans")
	params.Set("m", "fy")
	params.Set("client", "6")
	params.Set("auth_user", "key_web_fanyi")
	params.Set("sign", sign)

	返回文本, err2 := eh.Post("http://ifanyi.iciba.com/index.php?"+params.Encode(), map[string]string{
		"q":    text,
		"from": from,
		"to":   to,
	}, map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})
	if err2 != nil {
		return "", err2
	}

	翻译结果 := jsondoc.Json解析文本(返回文本, "content.out")

	return 翻译结果, nil
}
