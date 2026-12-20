package voiceapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/voice"
)

// Audio 读取并关闭音频响应，避免把 HTTP 200 中的 JSON 错误或 HTML 页面写成音频。
func Audio(resp *http.Response) ([]byte, error) {
	b, err := Read(resp)
	if err != nil {
		return nil, err
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	trim := bytes.TrimSpace(b)
	if strings.Contains(ct, "json") || strings.Contains(ct, "text/html") ||
		len(trim) > 0 && (trim[0] == '{' || trim[0] == '[') && json.Valid(trim) {
		return nil, fmt.Errorf("%w，服务未返回音频", voice.ErrProvider)
	}
	return b, nil
}

// Result 填入通用的耗时、字节数和请求信息。payload 应预先移除音频样本等敏感字段，meta 必须是本次请求独有的映射。
func (c *Client) Result(provider, text string, audio []byte, start time.Time, payload, meta map[string]any) *voice.Speech {
	if meta == nil {
		meta = make(map[string]any)
	}
	meta["provider"] = provider
	meta["base_url"] = c.BaseURL
	meta["model"] = payload["model"]
	meta["payload"] = payload
	meta["audio_bytes"] = len(audio)
	meta["elapsed_ms"] = float64(time.Since(start).Microseconds()) / 1000
	return &voice.Speech{Text: text, Audio: audio, Metadata: meta}
}
