package voiceapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/duolabmeng6/goefun/v2/voice"
)

type dashResponse struct {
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

// parseDash 同时检查同步和流式响应里的服务错误，避免错误正文进入日志。
func parseDash(b []byte) (dashResponse, error) {
	var r dashResponse
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("%w，百炼响应格式错误", voice.ErrProvider)
	}
	if r.Code != "" {
		return r, fmt.Errorf("%w，百炼返回错误码 %.80q", voice.ErrProvider, r.Code)
	}
	return r, nil
}

// DashSpeech 请求百炼合成并下载音频。临时下载地址仅放入返回的元数据，调用方应避免记录签名。
func (c *Client) DashSpeech(ctx context.Context, path string, p map[string]any) ([]byte, map[string]any, error) {
	resp, err := c.Request(ctx, path, p, nil)
	if err != nil {
		return nil, nil, err
	}
	b, err := Read(resp)
	if err != nil {
		return nil, nil, err
	}
	r, err := parseDash(b)
	if err != nil {
		return nil, nil, err
	}
	url := r.Output.Audio.URL
	audio, err := c.Download(ctx, url)
	if err != nil {
		return nil, nil, err
	}
	return audio, map[string]any{"request_id": r.ID, "usage": r.Usage, "audio_url": url}, nil
}

// DashStream 请求百炼分片输出，解码音频后直接写入 dst。结束事件中的临时地址不会触发下载。
func (c *Client) DashStream(ctx context.Context, path string, p map[string]any, dst io.Writer) error {
	if dst == nil {
		return fmt.Errorf("%w，缺少输出", voice.ErrConfig)
	}
	headers := make(http.Header)
	headers.Set("X-DashScope-SSE", "enable")
	resp, err := c.Request(ctx, path, p, headers)
	if err != nil {
		return err
	}
	return Stream(resp, dst, func(b []byte) ([]byte, error) {
		r, err := parseDash(b)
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

// CosyParameters 将已校验的 CosyVoice 扁平参数转换为百炼的音频设置，不包含模型和文本。
func CosyParameters(p map[string]any) map[string]any {
	out := map[string]any{"rate": p["speech_rate"], "pitch": p["pitch_rate"], "type": p["synthesis_type"]}
	for _, k := range []string{"voice", "format", "sample_rate", "volume", "seed", "instruction", "language_hints"} {
		if v, ok := p[k]; ok {
			out[k] = v
		}
	}
	if extra, ok := p["additional_params"].(map[string]any); ok {
		for k, v := range extra {
			out[k] = v
		}
	}
	return out
}
