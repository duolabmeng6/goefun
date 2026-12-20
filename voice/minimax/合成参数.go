package minimax

import (
	"fmt"
	"strings"

	"github.com/duolabmeng6/goefun/v3/voice"
)

type params struct {
	Model         string           `json:"model"`
	Voice         string           `json:"voice"`
	Speed         float64          `json:"speed"`
	Volume        float64          `json:"vol"`
	Pitch         int              `json:"pitch"`
	Emotion       *string          `json:"emotion"`
	Normalize     bool             `json:"text_normalization"`
	Latex         bool             `json:"latex_read"`
	Rate          int              `json:"sample_rate"`
	Bitrate       int              `json:"bitrate"`
	Format        string           `json:"format"`
	Channel       int              `json:"channel"`
	CBR           bool             `json:"force_cbr"`
	Pronunciation map[string]any   `json:"pronunciation_dict"`
	Weights       []map[string]any `json:"timbre_weights"`
	Language      *string          `json:"language_boost"`
	Modify        map[string]any   `json:"voice_modify"`
	Subtitle      bool             `json:"subtitle_enable"`
	Output        string           `json:"output_format"`
	Watermark     bool             `json:"aigc_watermark"`
	StreamOptions map[string]any   `json:"stream_options"`
}

// validate 在调用计费接口前检查语速、音高和音频配置。
func (p params) validate(stream bool) error {
	if strings.TrimSpace(p.Voice) == "" || strings.TrimSpace(p.Model) == "" {
		return fmt.Errorf("%w，音色和模型不能为空", voice.ErrConfig)
	}
	if p.Speed < 0.5 || p.Speed > 2 || p.Volume <= 0 || p.Volume > 10 || p.Pitch < -12 || p.Pitch > 12 {
		return fmt.Errorf("%w，请检查 MiniMax 的 speed、vol 和 pitch", voice.ErrConfig)
	}
	switch p.Format {
	case "pcm", "flac", "mp3":
	case "wav":
		if stream {
			return fmt.Errorf("%w，流式合成不支持 WAV", voice.ErrConfig)
		}
	default:
		return fmt.Errorf("%w，不支持的 MiniMax 音频格式", voice.ErrConfig)
	}
	switch p.Rate {
	case 8000, 16000, 22050, 24000, 32000, 44100:
	default:
		return fmt.Errorf("%w，不支持的采样率", voice.ErrConfig)
	}
	switch p.Bitrate {
	case 32000, 64000, 128000, 256000:
	default:
		return fmt.Errorf("%w，不支持的码率", voice.ErrConfig)
	}
	if p.Channel != 1 && p.Channel != 2 || p.Output != "hex" {
		return fmt.Errorf("%w，channel 应为 1 或 2，output_format 应为 hex", voice.ErrConfig)
	}
	for _, m := range p.Weights {
		if m == nil {
			return fmt.Errorf("%w，音色权重项不能为空", voice.ErrConfig)
		}
	}
	return nil
}

// BuildPayload 校验并构造合成请求，无网络调用。speed 范围为 0.5 到 2，vol 大于 0 且不超过 10，pitch 为 -12 到 12 的整数。
// 输出支持 mp3、pcm、flac，非流式还支持 wav。output_format 仅支持 hex。
func (t *TTS) BuildPayload(text string, stream bool, overrides ...voice.Options) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("%w，文本不能为空", voice.ErrConfig)
	}
	p := params{Model: Model, Voice: MaleQnQingse, Speed: 1, Volume: 1, Rate: 32000, Bitrate: 128000, Format: "mp3", Channel: 1, Output: "hex"}
	if err := t.api.Apply(&p, overrides...); err != nil {
		return nil, err
	}
	if err := p.validate(stream); err != nil {
		return nil, err
	}
	speaker := map[string]any{
		"voice_id": p.Voice, "speed": p.Speed, "vol": p.Volume, "pitch": p.Pitch,
		"text_normalization": p.Normalize, "latex_read": p.Latex,
	}
	if p.Emotion != nil {
		speaker["emotion"] = *p.Emotion
	}
	body := map[string]any{
		"model": p.Model, "text": text, "stream": stream, "voice_setting": speaker,
		"audio_setting":   map[string]any{"sample_rate": p.Rate, "bitrate": p.Bitrate, "format": p.Format, "channel": p.Channel, "force_cbr": p.CBR},
		"subtitle_enable": p.Subtitle,
	}
	if !stream {
		body["output_format"] = p.Output
		body["aigc_watermark"] = p.Watermark
	}
	if p.Weights != nil {
		body["timbre_weights"] = p.Weights
	}
	if p.Language != nil {
		body["language_boost"] = *p.Language
	}
	if p.Modify != nil {
		body["voice_modify"] = p.Modify
	}
	if p.Pronunciation != nil {
		body["pronunciation_dict"] = p.Pronunciation
	}
	if p.StreamOptions != nil {
		body["stream_options"] = p.StreamOptions
	}
	return body, nil
}
