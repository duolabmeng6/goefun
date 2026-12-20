package openai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/translate"
)

// OpenAI翻译 保存 OpenAI 翻译所需的设置及语言映射。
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

// prompt 将目标语言编码和原文填入模板，保留原文中的占位符。
func (b *OpenAI翻译) prompt(text, to string) string {
	to = translate.New语言列表().E从区域标识取接口标识(to, b.E语言转转换键值)
	template := strings.ReplaceAll(b.Prompt, "{目标语言}", to)
	return strings.ReplaceAll(template, "{内容}", text)
}

// E翻译 调用旧版补全接口，取首条译文并移除开头的一个换行符。缺少密钥、请求失败或补全被截断时返回错误。
//
// Deprecated: OpenAI 已停用 text-davinci-003。请用 [OpenAI翻译.E使用模型] 显式选择支持 Responses 接口的模型。
func (b *OpenAI翻译) E翻译(text, from, to string) (string, error) {
	var result struct {
		Choices []struct {
			Text   string
			Finish string `json:"finish_reason"`
		}
		Error *struct{}
	}
	err := b.post("completions", map[string]any{
		"model": "text-davinci-003", "prompt": b.prompt(text, to),
		"temperature": 0.3, "max_tokens": 1000, "top_p": 1.0,
		"frequency_penalty": 0.0, "presence_penalty": 0.0,
	}, &result)
	if err != nil {
		return "", err
	}
	if result.Error != nil || len(result.Choices) == 0 {
		return "", errors.New("OpenAI 未返回补全结果")
	}
	first := result.Choices[0]
	if first.Finish != "" && first.Finish != "stop" {
		return "", errors.New("OpenAI 补全未正常结束")
	}
	return translation(first.Text)
}

type modelTranslator struct {
	config OpenAI翻译
	model  string
}

// E使用模型 复制当前密钥、提示词模板和语言映射，返回使用指定模型的独立翻译模块。
//
// 调用模块的 E翻译 时才会向 OpenAI Responses 接口发送提示词，可能产生费用。
// 模型名或密钥为空白时，E翻译 直接返回错误。每次调用最多等待 30 秒，响应上限为 1 MiB。
func (b *OpenAI翻译) E使用模型(model string) translate.E翻译模块 {
	config := *b
	config.E语言转转换键值 = make(map[string]string, len(b.E语言转转换键值))
	for name, code := range b.E语言转转换键值 {
		config.E语言转转换键值[name] = code
	}
	return &modelTranslator{config: config, model: strings.TrimSpace(model)}
}

// E取初始化参数 返回原翻译模块的参数名称。
func (m *modelTranslator) E取初始化参数() []string {
	return m.config.E取初始化参数()
}

// E翻译 按顺序拼接助手消息中的文本，拒答或未完成时返回错误。
func (m *modelTranslator) E翻译(text, from, to string) (string, error) {
	if m.model == "" {
		return "", errors.New("OpenAI 模型名为空")
	}
	var result struct {
		Status            string
		Error             *struct{}
		IncompleteDetails *struct{} `json:"incomplete_details"`
		Output            []struct {
			Type, Role, Status string
			Content            json.RawMessage
		}
	}
	err := m.config.post("responses", map[string]any{
		"model": m.model, "input": m.config.prompt(text, to),
		"store": false, "max_output_tokens": 1000,
	}, &result)
	if err != nil {
		return "", err
	}
	if result.Status != "completed" || result.Error != nil || result.IncompleteDetails != nil {
		return "", errors.New("OpenAI 未完成翻译")
	}
	var out strings.Builder
	for _, item := range result.Output {
		if item.Type != "message" {
			continue
		}
		if item.Role != "assistant" || (item.Status != "" && item.Status != "completed") {
			return "", errors.New("OpenAI 未返回完整的助手消息")
		}
		var parts []struct{ Type, Text string }
		if json.Unmarshal(item.Content, &parts) != nil || len(parts) == 0 {
			return "", errors.New("OpenAI 消息内容无效")
		}
		for _, part := range parts {
			if part.Type != "output_text" || part.Text == "" {
				return "", errors.New("OpenAI 拒绝翻译或未返回文本")
			}
			out.WriteString(part.Text)
		}
	}
	return translation(out.String())
}

// translation 检查译文是否为空白，只移除开头的一个换行符。
func translation(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("OpenAI 未返回译文")
	}
	return strings.TrimPrefix(text, "\n"), nil
}

// post 向指定的 OpenAI 接口提交请求，不跟随重定向，错误信息不含请求或响应正文。
func (b *OpenAI翻译) post(path string, data map[string]any, result any) error {
	if strings.TrimSpace(b.Key) == "" {
		return errors.New("OpenAI 密钥为空")
	}
	body, err := json.Marshal(data)
	if err != nil {
		return errors.New("OpenAI 请求编码失败")
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.openai.com/v1/"+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("OpenAI 请求创建失败")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+b.Key)
	client := http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("OpenAI 请求失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("OpenAI 请求失败，HTTP %d", resp.StatusCode)
	}
	const maxBytes = 1 << 20
	reply, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(reply) > maxBytes || !utf8.Valid(reply) || json.Unmarshal(reply, result) != nil {
		return errors.New("OpenAI 响应无效或超过 1 MiB")
	}
	return nil
}
