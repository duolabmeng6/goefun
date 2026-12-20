// Package mimo 通过小米 MiMo 合成系统音色、文本设计音色与授权参考音色，支持流式输出。
package mimo

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
)

const (
	BaseURL     = "https://api.xiaomimimo.com/v1"
	Model       = "mimo-v2.5-tts"
	DesignModel = "mimo-v2.5-tts-voicedesign"
	CloneModel  = "mimo-v2.5-tts-voiceclone"
	path        = "/chat/completions"
)

// TTS 绑定 MiMo 配置和可选的参考音频。实例可用于多个并发请求。
type TTS struct {
	api                   *voiceapi.Client
	model, prompt, sample string
}

type params struct {
	Model  string   `json:"model"`
	Voice  string   `json:"voice"`
	Style  string   `json:"style"`
	Format string   `json:"format"`
	Prompt string   `json:"voice_design_prompt"`
	Speed  *float64 `json:"speed"`
}

// New 创建系统音色合成器。APIKey 为空时读取 MIMO_API_KEY，默认使用 mimo_default 和 WAV。
func New(cfg voice.Config) (*TTS, error) { return create(cfg, Model, "", "") }

// NewDesigned 以非空的音色描述创建合成器。描述与 style 和 speed 将组成用户指令。
func NewDesigned(cfg voice.Config, prompt string) (*TTS, error) {
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("%w，缺少音色描述", voice.ErrConfig)
	}
	return create(cfg, DesignModel, prompt, "")
}

// NewCloned 读取本地授权录音并保存在合成器中。每次合成都将录音发送给服务，不创建远程音色 ID。
func NewCloned(cfg voice.Config, sample voice.Sample) (*TTS, error) {
	data, err := sample.DataURI()
	if err != nil {
		return nil, err
	}
	return create(cfg, CloneModel, "", data)
}

// create 预检模式、密钥和配置。显式选择的设计或复刻模式不能被相互矛盾的默认参数覆盖。
func create(cfg voice.Config, model, prompt, sample string) (*TTS, error) {
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Path: path, Env: "MIMO_API_KEY", KeyHeader: "api-key"})
	if err != nil {
		return nil, err
	}
	t := &TTS{api: api, model: model, prompt: prompt, sample: sample}
	p, err := t.BuildPayload("检查", false)
	if err != nil {
		return nil, err
	}
	if model != Model && p["model"] != model {
		return nil, fmt.Errorf("%w，MiMo 模型与创建方式冲突", voice.ErrConfig)
	}
	return t, nil
}

// BuildPayload 在本地构造对话请求，stream 决定是否添加流式标记。
// 复刻模式的返回值包含完整录音。请勿记录请求体。Stream 方法另有默认的 pcm16 格式。
func (t *TTS) BuildPayload(text string, stream bool, overrides ...voice.Options) (map[string]any, error) {
	p := params{Model: t.model, Prompt: t.prompt, Voice: Default, Format: "wav"}
	if err := t.api.Apply(&p, overrides...); err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" || strings.TrimSpace(p.Format) == "" {
		return nil, fmt.Errorf("%w，文本和输出格式不能为空", voice.ErrConfig)
	}
	audio := map[string]string{"format": p.Format}
	switch p.Model {
	case Model:
		if strings.TrimSpace(p.Voice) == "" {
			return nil, fmt.Errorf("%w，缺少系统音色", voice.ErrConfig)
		}
		audio["voice"] = p.Voice
	case DesignModel:
		if strings.TrimSpace(p.Prompt) == "" {
			return nil, fmt.Errorf("%w，缺少音色描述", voice.ErrConfig)
		}
	case CloneModel:
		if t.sample == "" {
			return nil, fmt.Errorf("%w，请用 NewCloned 指定参考录音", voice.ErrConfig)
		}
		audio["voice"] = t.sample
	default:
		return nil, fmt.Errorf("%w，不支持的 MiMo 模型", voice.ErrConfig)
	}
	var blocks []string
	for _, v := range []string{p.Prompt, p.Style} {
		if part := strings.TrimSpace(v); part != "" {
			blocks = append(blocks, part)
		}
	}
	if p.Speed != nil {
		speed := *p.Speed
		if speed <= 0 {
			return nil, fmt.Errorf("%w，语速必须大于零", voice.ErrConfig)
		}
		line := "Use a natural default speaking speed."
		if speed > 1 {
			line = fmt.Sprintf("Speak at about %.6gx normal speed.", speed)
		} else if speed < 1 {
			line = fmt.Sprintf("Speak at about %.6gx normal speed, slower than usual.", speed)
		}
		blocks = append(blocks, line)
	}
	messages := make([]map[string]string, 0, 2)
	if len(blocks) > 0 || p.Model != Model {
		messages = append(messages, map[string]string{"role": "user", "content": strings.Join(blocks, "\n\n")})
	}
	messages = append(messages, map[string]string{"role": "assistant", "content": text})
	body := map[string]any{"model": p.Model, "messages": messages, "audio": audio}
	if stream {
		body["stream"] = true
	}
	return body, nil
}

// decode 解析同步消息或流式增量。仅无音频字段的流式控制消息可以跳过。
func decode(raw []byte, stream bool) ([]byte, error) {
	type message struct{ Audio *struct{ Data string } }
	var result struct {
		Error   json.RawMessage
		Choices []struct{ Message, Delta message }
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.Error != nil && string(result.Error) != "null" {
		return nil, fmt.Errorf("%w，MiMo 响应无效或返回错误", voice.ErrProvider)
	}
	var msg message
	if len(result.Choices) > 0 {
		msg = result.Choices[0].Message
		if stream {
			msg = result.Choices[0].Delta
		}
	}
	if msg.Audio == nil && stream {
		return nil, nil
	}
	if msg.Audio == nil || len(msg.Audio.Data) == 0 {
		return nil, fmt.Errorf("%w，MiMo 未返回有效音频", voice.ErrProvider)
	}
	data, err := base64.StdEncoding.DecodeString(msg.Audio.Data)
	if err != nil || len(data) == 0 || strings.ContainsAny(msg.Audio.Data, "\r\n") {
		return nil, fmt.Errorf("%w，MiMo 音频编码无效", voice.ErrProvider)
	}
	return data, nil
}

// Speak 合成完整音频并记录脱敏后的参数。元数据中保留文本和风格，移除参考录音。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	payload, err := t.BuildPayload(text, false, overrides...)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	resp, err := t.api.Request(ctx, path, payload, nil)
	if err != nil {
		return nil, err
	}
	b, err := voiceapi.Read(resp)
	if err != nil {
		return nil, err
	}
	audio, err := decode(b, false)
	if err != nil {
		return nil, err
	}
	settings := payload["audio"].(map[string]string)
	if strings.HasPrefix(strings.ToLower(settings["voice"]), "data:") {
		settings["voice"] = "<redacted voice sample data URI>"
	}
	return t.api.Result("MimoTTS", text, audio, start, payload, map[string]any{"format": settings["format"]}), nil
}

// Stream 以 pcm16 接收音频分片，单次传入 format 可以覆盖。输出失败时立即停止，不关闭 dst。
func (t *TTS) Stream(ctx context.Context, text string, dst io.Writer, overrides ...voice.Options) error {
	if dst == nil {
		return fmt.Errorf("%w，缺少输出", voice.ErrConfig)
	}
	opts := append([]voice.Options{{"format": "pcm16"}}, overrides...)
	body, err := t.BuildPayload(text, true, opts...)
	if err != nil {
		return err
	}
	resp, err := t.api.Request(ctx, path, body, http.Header{"Accept": {"text/event-stream"}})
	if err != nil {
		return err
	}
	return voiceapi.Stream(resp, dst, func(raw []byte) ([]byte, error) { return decode(raw, true) })
}
