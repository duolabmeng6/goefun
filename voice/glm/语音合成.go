// Package glm 通过智谱 GLM 的语音合成接口生成 WAV 或 PCM，支持系统和已有的复刻音色。
package glm

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v2/voice"
)

const (
	Model      = "glm-tts"
	BaseURL    = "https://open.bigmodel.cn/api/paas/v4"
	speechPath = "/audio/speech"
)

// TTS 使用独立的智谱服务配置，可直接合成或注册到 [voice.Client]。
type TTS struct{ api *voiceapi.Client }

type params struct {
	Model     string         `json:"model"`
	Voice     string         `json:"voice"`
	Format    string         `json:"response_format"`
	Speed     float64        `json:"speed"`
	Volume    float64        `json:"volume"`
	Encode    *string        `json:"encode_format"`
	Watermark *bool          `json:"watermark_enabled"`
	Check     any            `json:"sensitive_word_check"`
	RequestID *string        `json:"request_id"`
	UserID    *string        `json:"user_id"`
	Extra     map[string]any `json:"extra_body"`
}

// New 建立智谱合成器。APIKey 为空时读取 ZHIPUAI_API_KEY。默认模型为 glm-tts，音色为 female。
// BaseURL 可传服务根地址或完整的 /audio/speech 接口地址。此步骤不发送请求。
func New(cfg voice.Config) (*TTS, error) {
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Env: "ZHIPUAI_API_KEY", Path: speechPath})
	if err != nil {
		return nil, err
	}
	t := &TTS{api: api}
	if _, err = t.BuildPayload("检查"); err != nil {
		return nil, err
	}
	return t, nil
}

// BuildPayload 校验参数并返回独立请求体，无网络调用。speed 范围为 0.5 到 2，volume 大于 0 且不超过 10。
// response_format 允许 wav 和 pcm。可用 voice 指定已有的音色 ID。
func (t *TTS) BuildPayload(text string, overrides ...voice.Options) (map[string]any, error) {
	p := params{Model: Model, Voice: Female, Format: "wav", Speed: 1, Volume: 1}
	if err := t.api.Apply(&p, overrides...); err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" || strings.TrimSpace(p.Voice) == "" || strings.TrimSpace(p.Model) == "" {
		return nil, fmt.Errorf("%w，文本、音色和模型不能为空", voice.ErrConfig)
	}
	if p.Speed < 0.5 || p.Speed > 2 || p.Volume <= 0 || p.Volume > 10 || p.Format != "wav" && p.Format != "pcm" {
		return nil, fmt.Errorf("%w，请检查 GLM 的 speed、volume 和 response_format", voice.ErrConfig)
	}
	body := map[string]any{"model": p.Model, "input": text, "voice": p.Voice, "response_format": p.Format, "speed": p.Speed, "volume": p.Volume}
	for key, value := range map[string]*string{"encode_format": p.Encode, "request_id": p.RequestID, "user_id": p.UserID} {
		if value != nil {
			body[key] = *value
		}
	}
	if p.Watermark != nil {
		body["watermark_enabled"] = *p.Watermark
	}
	if p.Check != nil {
		body["sensitive_word_check"] = p.Check
	}
	if len(p.Extra) > 0 {
		body["extra_body"] = p.Extra
	}
	return body, nil
}

// Speak 用智谱合成完整音频。元数据包含本次请求体、音色、模型、格式和耗时。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	body, err := t.BuildPayload(text, overrides...)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	resp, err := t.api.Request(ctx, speechPath, body, nil)
	if err != nil {
		return nil, err
	}
	b, err := voiceapi.Audio(resp)
	if err != nil {
		return nil, err
	}
	return t.api.Result("GLMTTS", text, b, start, body, map[string]any{
		"voice": body["voice"], "response_format": body["response_format"], "request_id": body["request_id"],
	}), nil
}
