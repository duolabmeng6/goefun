package openai

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// OpenAI翻译 保存OpenAI翻译所需的设置及语言映射。
type OpenAI翻译 struct {
	Key      string
	Prompt   string
	E语言转转换键值 map[string]string
}

// NewOpenAI翻译 保存提示词模板和服务密钥。prompt 为空时选择内置模板，构造时不发请求。
func NewOpenAI翻译(prompt, key string) *OpenAI翻译 {
	if prompt == "" {
		prompt = "Translate this into {目标语言}:\n\n{内容}\n\n"
	}
	return &OpenAI翻译{
		Prompt:   prompt,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *OpenAI翻译) E取初始化参数() []string {
	return []string{"prompt", "openai key"}
}

// E翻译 替换提示词中的 {目标语言} 和 {内容}，从补全接口读取首个结果，并移除开头的一个换行符。
//
// 缺少密钥或请求失败时返回错误。当前使用早期补全接口，未检查所有业务错误，服务可用性需单独核实。
func (b *OpenAI翻译) E翻译(text, from, to string) (string, error) {
	if b.Key == "" {
		return "", errors.New("openid Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	// 设置OpenAI API的访问密钥
	apiKey := b.Key
	client := &http.Client{}

	prompt := b.Prompt
	// 替换文本
	prompt = strings.Replace(prompt, "{目标语言}", to, -1)
	prompt = strings.Replace(prompt, "{内容}", text, -1)

	var data = make(map[string]any)
	data["model"] = "text-davinci-003"
	data["prompt"] = prompt
	data["temperature"] = 0.3
	data["max_tokens"] = 1000
	data["top_p"] = 1.0
	data["frequency_penalty"] = 0.0
	data["presence_penalty"] = 0.0
	jdata := new(bytes.Buffer)
	json.NewEncoder(jdata).Encode(data)

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/completions", jdata)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(req)
	if err != nil {
		return "", err

	}
	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	翻译结果 := jsondoc.Json解析文本(string(bodyText), "choices.0.text")
	// 如果翻译结果 第一个是换行符 则删除第一个换行符
	if strings.HasPrefix(翻译结果, "\n") {
		翻译结果 = strings.TrimPrefix(翻译结果, "\n")
	}

	return 翻译结果, nil
}
