package deepl

import (
	"encoding/json"
	"math/rand"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// DeepL免费翻译 保存DeepL免费翻译所需的设置及语言映射。
type DeepL免费翻译 struct {
	E语言转转换键值 map[string]string
}

// NewDeepL免费翻译 创建无需提供初始化参数的 DeepL 网页翻译实例。
func NewDeepL免费翻译() *DeepL免费翻译 {
	return &DeepL免费翻译{
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *DeepL免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// E翻译 根据区域标识构造网页翻译请求并读取首段译文。编码或请求失败时返回错误。
//
// 接口依赖网页服务及现有 HTTP 封装的正文格式，返回空串时需额外核实。
func (b *DeepL免费翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	eh := translatehttp.NewClient()

	headers := map[string]string{
		"accept":          "*/*",
		"content-type":    "application/json",
		"user-agent":      "Mozilla/5.0 (Macintosh; Intel Mac OS X 11_0_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/87.0.4280.88 Safari/537.36",
		"accept-language": "zh-Hans-CN;q=1, en-CN;q=0.9",
	}
	rand.Seed(time.Now().Unix())
	num := rand.Intn(99999) + 8300000*1000

	data := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "LMT_handle_texts",
		"params": map[string]interface{}{
			"splitting": "newlines",
			"lang": map[string]interface{}{
				"source_lang_user_selected": strings.ToUpper(from),
				"target_lang":               strings.ToUpper(to),
			},
			"texts": []map[string]interface{}{
				{
					"text":                text,
					"requestAlternatives": 3,
				},
			},
			"timestamp": int(time.Now().UnixNano() / int64(time.Millisecond)),
		},
		"id": num,
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	返回文本, err2 := eh.Post("https://www2.deepl.com/jsonrpc", dataBytes, headers)
	if err2 != nil {
		return "", err2
	}

	翻译结果 := jsondoc.Json解析文本(返回文本, "result.texts.0.text")
	return 翻译结果, nil
}
