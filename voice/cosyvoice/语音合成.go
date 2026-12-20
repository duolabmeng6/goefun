// Package cosyvoice 通过百炼 HTTP 和 SSE 合成语音，支持系统音色、复刻音色和按次调整语速、音调等参数。
package cosyvoice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
)

const (
	BaseURL     = "https://dashscope.aliyuncs.com/api/v1"
	IntlBaseURL = "https://dashscope-intl.aliyuncs.com/api/v1"
	Model       = "cosyvoice-v3-flash"
	path        = "/services/audio/tts/SpeechSynthesizer"
)

// TTS 保存百炼地域、密钥和默认参数。多次合成可共享同一实例。
type TTS struct {
	api   *voiceapi.Client
	clone *CloneResult
}

type params struct {
	Model         string          `json:"model"`
	Voice         string          `json:"voice"`
	Format        string          `json:"format"`
	SampleRate    int             `json:"sample_rate"`
	Volume        int             `json:"volume"`
	SpeechRate    float64         `json:"speech_rate"`
	PitchRate     float64         `json:"pitch_rate"`
	Seed          int             `json:"seed"`
	SynthesisType int             `json:"synthesis_type"`
	Instruction   *string         `json:"instruction"`
	Hints         json.RawMessage `json:"language_hints"`
	Extra         map[string]any  `json:"additional_params"`
}

// New 创建 CosyVoice 合成器。APIKey 为空时读取 DASHSCOPE_API_KEY，默认使用北京地域的龙安洋音色。
// 默认输出 24000 Hz 的 MP3 音频。构造时仅检查配置，不发起请求。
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

// supportedRate 按 DashScope 的单声道编码表检查采样率，Opus 的可选采样率较少。
func supportedRate(format string, rate int) bool {
	switch format {
	case "mp3", "pcm", "wav":
		if rate == 22050 || rate == 44100 {
			return true
		}
	case "opus":
	default:
		return false
	}
	return rate == 8000 || rate == 16000 || rate == 24000 || rate == 48000
}

// BuildPayload 返回与 voice_hub 相同的扁平合成参数，不发送请求。language_hints 接受字符串或字符串列表。
// 音量范围为 0 到 100，speech_rate 和 pitch_rate 范围均为 0.5 到 2。另可传入 instruction 和 additional_params。
func (t *TTS) BuildPayload(text string, overrides ...voice.Options) (map[string]any, error) {
	p := params{Model: Model, Voice: Longanyang, Format: "mp3", SampleRate: 24000, Volume: 50, SpeechRate: 1, PitchRate: 1}
	if t.clone != nil {
		p.Voice = t.clone.VoiceID
		p.Model = t.clone.TargetModel
	}
	if err := t.api.Apply(&p, overrides...); err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" || strings.TrimSpace(p.Voice) == "" || strings.TrimSpace(p.Model) == "" {
		return nil, fmt.Errorf("%w，文本、模型和音色不能为空", voice.ErrConfig)
	}
	p.Format = strings.ToLower(p.Format)
	if !supportedRate(p.Format, p.SampleRate) || p.Volume < 0 || p.Volume > 100 || p.SpeechRate < 0.5 || p.SpeechRate > 2 || p.PitchRate < 0.5 || p.PitchRate > 2 || p.Seed < 0 || p.Seed > 65535 {
		return nil, fmt.Errorf("%w，请检查格式、采样率、音量、语速、音调和随机种子", voice.ErrConfig)
	}
	result := map[string]any{
		"model": p.Model, "text": text, "voice": p.Voice, "format": p.Format, "sample_rate": p.SampleRate,
		"volume": p.Volume, "speech_rate": p.SpeechRate, "pitch_rate": p.PitchRate, "seed": p.Seed, "synthesis_type": p.SynthesisType,
	}
	if p.Instruction != nil {
		result["instruction"] = *p.Instruction
	}
	if len(p.Hints) > 0 {
		var list []string
		if err := json.Unmarshal(p.Hints, &list); err != nil {
			var s string
			if err = json.Unmarshal(p.Hints, &s); err != nil {
				return nil, fmt.Errorf("%w，语言提示需要字符串或字符串列表", voice.ErrConfig)
			}
			list = []string{s}
		}
		for _, v := range list {
			if strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("%w，语言提示不能包含空值", voice.ErrConfig)
			}
		}
		result["language_hints"] = list
	}
	if p.Extra != nil {
		for k := range p.Extra {
			switch k {
			case "model", "voice", "text", "format", "sample_rate", "volume", "rate", "pitch", "type", "seed", "instruction", "language_hints":
				return nil, fmt.Errorf("%w，扩展参数不能覆盖 %q", voice.ErrConfig, k)
			}
		}
		result["additional_params"] = p.Extra
	}
	return result, nil
}

// httpBody 转换为百炼 HTTP 的请求结构。Opus 仅通过 WebSocket 使用。
func httpBody(p map[string]any) (map[string]any, error) {
	if p["format"] == "opus" {
		return nil, fmt.Errorf("%w，Opus 请使用 WebSocket 合成", voice.ErrConfig)
	}
	input := voiceapi.CosyParameters(p)
	input["text"] = p["text"]
	return map[string]any{"model": p["model"], "input": input}, nil
}

// Speak 合成并下载 MP3、WAV 或 PCM 数据。元数据可能含带签名的临时地址和原文，请勿直接写入日志。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	p, err := t.BuildPayload(text, overrides...)
	if err != nil {
		return nil, err
	}
	body, err := httpBody(p)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	audio, meta, err := t.api.DashSpeech(ctx, path, body)
	if err != nil {
		return nil, err
	}
	meta["voice"] = p["voice"]
	if t.clone != nil && t.clone.VoiceID == p["voice"] && t.clone.TargetModel == p["model"] {
		meta["voice_result"] = *t.clone
	}
	return t.api.Result("AliyunCosyVoiceTTS", text, audio, start, p, meta), nil
}

// Stream 以 SSE 方式将解码后的音频分片写入 dst。写入失败或上下文取消时停止，已写入的内容由调用方处理。
func (t *TTS) Stream(ctx context.Context, text string, dst io.Writer, overrides ...voice.Options) error {
	p, err := t.BuildPayload(text, overrides...)
	if err != nil {
		return err
	}
	body, err := httpBody(p)
	if err != nil {
		return err
	}
	return t.api.DashStream(ctx, path, body, dst)
}
