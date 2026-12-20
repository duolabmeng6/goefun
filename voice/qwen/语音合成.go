// Package qwen 通过阿里云百炼 Qwen TTS 合成语音，支持指令、临时音频下载和流式输出。
package qwen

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
	BaseURL     = "https://dashscope.aliyuncs.com/api/v1"
	IntlBaseURL = "https://dashscope-intl.aliyuncs.com/api/v1"
	Model       = "qwen3-tts-instruct-flash"
	FlashModel  = "qwen3-tts-flash"
	path        = "/services/aigc/multimodal-generation/generation"
)

// TTS 保存单个百炼地域和一组默认的合成参数。
type TTS struct{ api *voiceapi.Client }

type params struct {
	Model        string `json:"model"`
	Voice        string `json:"voice"`
	Language     string `json:"language_type"`
	Instructions string `json:"instructions"`
	Optimize     bool   `json:"optimize_instructions"`
}

// New 创建百炼合成器。默认使用北京地域和 Cherry 音色，APIKey 为空时读取 DASHSCOPE_API_KEY。
// 新加坡地域请指定 [IntlBaseURL] 和对应的密钥。构造时只在本地检查参数。
func New(cfg voice.Config) (*TTS, error) {
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Path: path, Env: "DASHSCOPE_API_KEY"})
	if err != nil {
		return nil, err
	}
	t := &TTS{api: api}
	if _, err = t.BuildPayload("检查"); err != nil {
		return nil, err
	}
	return t, nil
}

// BuildPayload 构造本次请求体，不发送请求。默认 language_type 为 Chinese。
// 指令和自动优化需要指令模型，普通 Flash 模型不能传入这些设置。
func (t *TTS) BuildPayload(text string, overrides ...voice.Options) (map[string]any, error) {
	p := params{Model: Model, Voice: Cherry, Language: "Chinese"}
	if err := t.api.Apply(&p, overrides...); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Model) == "" || strings.TrimSpace(text) == "" || strings.TrimSpace(p.Voice) == "" || strings.TrimSpace(p.Language) == "" {
		return nil, fmt.Errorf("%w，文本、模型、音色和语言不能为空", voice.ErrConfig)
	}
	input := map[string]any{"text": text, "voice": p.Voice, "language_type": p.Language}
	if p.Instructions != "" {
		if !strings.Contains(p.Model, "instruct") {
			return nil, fmt.Errorf("%w，当前模型不支持合成指令", voice.ErrConfig)
		}
		input["instructions"] = p.Instructions
	} else if p.Optimize && p.Model != Model {
		return nil, fmt.Errorf("%w，当前模型不支持优化指令", voice.ErrConfig)
	}
	if p.Optimize {
		input["optimize_instructions"] = true
	}
	return map[string]any{"model": p.Model, "input": input}, nil
}

type response struct {
	Code   string
	ID     string `json:"request_id"`
	Usage  map[string]any
	Output struct {
		Audio struct {
			URL  string
			Data *string
		}
	}
}

// parse 同时检查同步和流式响应里的服务错误，避免错误正文进入日志。
func parse(b []byte) (response, error) {
	var r response
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("%w，百炼响应格式错误", voice.ErrProvider)
	}
	if r.Code != "" {
		return r, fmt.Errorf("%w，百炼返回错误码 %.80q", voice.ErrProvider, r.Code)
	}
	return r, nil
}

// Speak 合成并下载音频，使用同一上下文控制两次请求。元数据中的 audio_url 可能含临时签名，请妥善保管。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	p, err := t.BuildPayload(text, overrides...)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	resp, err := t.api.Request(ctx, path, p, nil)
	if err != nil {
		return nil, err
	}
	b, err := voiceapi.Read(resp)
	if err != nil {
		return nil, err
	}
	r, err := parse(b)
	if err != nil {
		return nil, err
	}
	url := r.Output.Audio.URL
	audio, err := t.api.Download(ctx, url)
	if err != nil {
		return nil, err
	}
	return t.api.Result("AliyunTTS", text, audio, start, p, map[string]any{
		"request_id": r.ID, "usage": r.Usage, "audio_url": url, "voice": p["input"].(map[string]any)["voice"],
	}), nil
}

// Stream 以百炼 SSE 模式合成，将每个 Base64 音频分片解码后依次写入 dst，不另行下载结束事件中的地址。
func (t *TTS) Stream(ctx context.Context, text string, dst io.Writer, overrides ...voice.Options) error {
	if dst == nil {
		return fmt.Errorf("%w，缺少输出", voice.ErrConfig)
	}
	p, err := t.BuildPayload(text, overrides...)
	if err != nil {
		return err
	}
	headers := make(http.Header)
	headers.Set("X-DashScope-SSE", "enable")
	resp, err := t.api.Request(ctx, path, p, headers)
	if err != nil {
		return err
	}
	return voiceapi.Stream(resp, dst, func(b []byte) ([]byte, error) {
		r, err := parse(b)
		if err != nil {
			return nil, err
		}
		data := r.Output.Audio.Data
		if data == nil {
			return nil, nil
		}
		chunk, err := base64.StdEncoding.DecodeString(*data)
		if err != nil || strings.ContainsAny(*data, "\r\n") {
			return nil, fmt.Errorf("%w，百炼流式音频编码无效", voice.ErrProvider)
		}
		return chunk, nil
	})
}
