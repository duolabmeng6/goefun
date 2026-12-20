// Package minimax 通过 MiniMax T2A 合成语音并按语言或 ID 查找系统音色。
package minimax

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	BaseURL = "https://api.minimaxi.com/v1"
	Model   = "speech-2.8-hd"
	path    = "/t2a_v2"
)

// TTS 使用 MiniMax 的同步或流式语音合成接口，配置在创建时固定。
type TTS struct{ api *voiceapi.Client }

// New 创建 MiniMax 合成器。默认从 MINIMAX_KEY 读取密钥，使用青涩青年音色，输出 32 kHz 单声道 MP3。
func New(cfg voice.Config) (*TTS, error) {
	api, err := voiceapi.New(cfg, voiceapi.Service{URL: BaseURL, Path: path, Env: "MINIMAX_KEY"})
	if err != nil {
		return nil, err
	}
	t := &TTS{api: api}
	if _, err = t.BuildPayload("检查", false); err != nil {
		return nil, err
	}
	return t, nil
}

type status struct {
	TraceID string `json:"trace_id"`
	Base    struct {
		Code int `json:"status_code"`
	} `json:"base_resp"`
}

// check 单独检查成功 HTTP 响应中的 MiniMax 业务错误码。
func (s status) check() error {
	if s.Base.Code != 0 {
		return fmt.Errorf("%w，MiniMax 错误码 %d，跟踪号 %.100q", voice.ErrProvider, s.Base.Code, s.TraceID)
	}
	return nil
}

type response struct {
	status
	Data struct {
		Audio  string
		Status int
	}
	Extra map[string]any `json:"extra_info"`
}

// decode 校验业务状态并还原十六进制音频。流式控制事件可以不含数据。
func decode(raw []byte, stream bool) (response, []byte, error) {
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return r, nil, fmt.Errorf("%w，MiniMax 响应格式错误", voice.ErrProvider)
	}
	if err := r.check(); err != nil {
		return r, nil, err
	}
	if stream && r.Data.Audio == "" {
		return r, nil, nil
	}
	data, err := hex.DecodeString(strings.TrimSpace(r.Data.Audio))
	if err != nil || len(data) == 0 {
		return r, nil, fmt.Errorf("%w，MiniMax 音频编码无效", voice.ErrProvider)
	}
	return r, data, nil
}

// Speak 合成完整音频。元数据中包含 trace_id、extra_info 和本次请求参数。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	p, err := t.BuildPayload(text, false, overrides...)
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
	r, audio, err := decode(b, false)
	if err != nil {
		return nil, err
	}
	return t.api.Result("MinimaxTTS", text, audio, start, p, map[string]any{
		"trace_id": r.TraceID, "extra_info": r.Extra, "voice": p["voice_setting"].(map[string]any)["voice_id"],
	}), nil
}

// Stream 逐片写出音频。如果最后事件回传完整音频，跳过与先前分片一致的前缀，避免重复播放。
// 长文本建议设置 stream_options 中的 exclude_aggregated_audio 为 true，降低末包大小。
func (t *TTS) Stream(ctx context.Context, text string, dst io.Writer, overrides ...voice.Options) error {
	if dst == nil {
		return fmt.Errorf("%w，缺少输出", voice.ErrConfig)
	}
	p, err := t.BuildPayload(text, true, overrides...)
	if err != nil {
		return err
	}
	resp, err := t.api.Request(ctx, path, p, http.Header{"Accept": {"text/event-stream"}})
	if err != nil {
		return err
	}
	// 默认末包可能含整段音频。仅保存已输出前缀的长度和摘要，无须缓存全部分片。
	digest := sha256.New()
	written := 0
	options, _ := p["stream_options"].(map[string]any)
	exclude, _ := options["exclude_aggregated_audio"].(bool)
	return voiceapi.Stream(resp, dst, func(raw []byte) ([]byte, error) {
		r, b, err := decode(raw, true)
		if err != nil || len(b) == 0 || exclude {
			return b, err
		}
		if r.Data.Status == 2 && written > 0 && len(b) >= written {
			first := sha256.Sum256(b[:written])
			if bytes.Equal(first[:], digest.Sum(nil)) {
				b = b[written:]
			}
		}
		_, _ = digest.Write(b)
		written += len(b)
		return b, nil
	})
}
