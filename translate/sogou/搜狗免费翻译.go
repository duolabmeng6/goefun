package sogou

import (
	"encoding/json/jsontext"
	"errors"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
)

// E搜狗免费翻译 保存搜狗免费翻译所需的设置及语言映射。
type E搜狗免费翻译 struct {
	E语言转转换键值 map[string]string
}

// New搜狗免费翻译 创建搜狗网页翻译实例并准备语言映射，构造时不发请求。
func New搜狗免费翻译() *E搜狗免费翻译 {
	return &E搜狗免费翻译{
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E搜狗免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// E翻译 对文本和语言代码进行 URL 转义并取响应中的 dit 字段。请求失败、译文缺失或格式错误时返回错误。
func (b *E搜狗免费翻译) E翻译(text, from, to string) (string, error) {
	from, to = langmap.Pair(from, to, b.E语言转转换键值)

	address := "https://fanyi.sogou.com/text?keyword=" + url.QueryEscape(text) +
		"&model=general&transfrom=" + url.QueryEscape(from) + "&transto=" + url.QueryEscape(to)
	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Get(address)
	page, err := translatehttp.Text(eh, 返回文本, err2)
	if err != nil {
		return "", err
	}
	return 读取网页译文(page)
}

// 读取网页译文 既识别 JSON 文档也识别网页内嵌的 dit 字符串，按 JSON 规则处理引号和换行。
func 读取网页译文(body string) (string, error) {
	body = strings.TrimSpace(body)
	isPage := strings.HasPrefix(body, "<")
	if !isPage && !jsontext.Value(body).IsValid(jsontext.AllowDuplicateNames(true)) {
		return "", errors.New("搜狗响应不完整")
	}
	for {
		_, tail, ok := strings.Cut(body, `"dit"`)
		if !ok {
			return "", errors.New("搜狗响应缺少译文")
		}
		body = tail
		rest, ok := strings.CutPrefix(strings.TrimSpace(tail), ":")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		if !isPage && len(rest) > 1 && rest[0] == '"' {
			if end := strings.IndexAny(rest[1:], "\\\""); end >= 0 && rest[end+1] == '"' {
				return strings.Clone(rest[1 : end+1]), nil
			}
		}
		token, err := jsontext.NewDecoder(strings.NewReader(rest)).ReadToken()
		if err != nil || token.Kind() != '"' {
			return "", errors.New("搜狗译文格式错误")
		}
		return token.String(), nil
	}
}
