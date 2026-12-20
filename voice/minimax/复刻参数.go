package minimax

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v3/voice"
)

var (
	validVoiceID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{6,254}[A-Za-z0-9]$`)
	badPrefix    = regexp.MustCompile(`[^A-Za-z0-9_-]`)
)

// NewVoiceID 生成不超过 256 字符的随机复刻音色 ID。前缀为空时使用 VoiceHubClone。
// 过滤非法字符，并为随机后缀保留空间。随机源失败时返回错误。
func NewVoiceID(prefix string) (string, error) {
	if prefix == "" {
		prefix = "VoiceHubClone"
	}
	prefix = badPrefix.ReplaceAllString(prefix, "")
	if prefix == "" || !('A' <= prefix[0] && prefix[0] <= 'Z' || 'a' <= prefix[0] && prefix[0] <= 'z') {
		prefix = "VoiceHub" + prefix
	}
	if len(prefix) > 223 {
		prefix = prefix[:223]
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return strings.TrimRight(prefix, "-_") + "_" + hex.EncodeToString(id[:]), nil
}

// ClonePrompt 将已上传的提示录音 ID 与对应原文一起传给 clone_prompt。
type ClonePrompt struct {
	Audio any    `json:"prompt_audio"`
	Text  string `json:"prompt_text"`
}

type cloneParams struct {
	Model      string          `json:"model"`
	ID         string          `json:"voice_id"`
	Reduce     bool            `json:"need_noise_reduction"`
	Normalize  bool            `json:"need_volume_normalization"`
	Language   *string         `json:"language_boost"`
	Watermark  bool            `json:"aigc_watermark"`
	Continuous bool            `json:"continuous_sound"`
	Prompt     json.RawMessage `json:"clone_prompt"`
	PromptPath string          `json:"prompt_sample"`
	PromptText string          `json:"prompt_text"`
}

// validFileID 允许非空字符串或精确的正整数，避免用浮点数传递大文件 ID。
func validFileID(v any) bool {
	switch id := v.(type) {
	case string:
		return strings.TrimSpace(id) != ""
	case int:
		return id > 0
	case int64:
		return id > 0
	case uint64:
		return id > 0
	case json.Number:
		n, err := id.Int64()
		return err == nil && n > 0
	}
	return false
}

// params 检查静态配置和本次请求，保留已上传提示音频 ID 的精度。
func (c *Cloner) params(opts []voice.Options) (cloneParams, error) {
	p := cloneParams{Model: Model}
	if err := c.api.Apply(&p, opts...); err != nil {
		return p, err
	}
	if p.ID != "" && !validVoiceID.MatchString(p.ID) || strings.TrimSpace(p.Model) == "" {
		return p, fmt.Errorf("%w，复刻模型或 voice_id 无效", voice.ErrConfig)
	}
	if (p.PromptPath != "") != (strings.TrimSpace(p.PromptText) != "") || p.Prompt != nil && p.PromptPath != "" {
		return p, fmt.Errorf("%w，提示录音和文本需成对提供且不能与 clone_prompt 混用", voice.ErrConfig)
	}
	if p.Prompt != nil {
		d := json.NewDecoder(bytes.NewReader(p.Prompt))
		d.UseNumber()
		var prompt ClonePrompt
		if d.Decode(&prompt) != nil || !validFileID(prompt.Audio) || strings.TrimSpace(prompt.Text) == "" {
			return p, fmt.Errorf("%w，clone_prompt 缺少提示录音 ID 或文本", voice.ErrConfig)
		}
	}
	return p, nil
}

// payload 在发出任何上传请求之前校验试听文本并准备复刻请求。
func (p cloneParams) payload(fileID any, text string) (map[string]any, error) {
	if strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > 1000 {
		return nil, fmt.Errorf("%w，请检查试听文本，文本上限为 1000 个码点", voice.ErrConfig)
	}
	if p.ID == "" {
		id, err := NewVoiceID("")
		if err != nil {
			return nil, err
		}
		p.ID = id
	}
	body := map[string]any{"file_id": fileID, "model": p.Model, "text": text, "voice_id": p.ID, "need_noise_reduction": p.Reduce, "need_volume_normalization": p.Normalize}
	if p.Language != nil {
		body["language_boost"] = *p.Language
	}
	if p.Continuous {
		body["continuous_sound"] = true
	}
	if p.Watermark {
		body["aigc_watermark"] = true
	}
	if p.Prompt != nil {
		body["clone_prompt"] = p.Prompt
	}
	return body, nil
}
