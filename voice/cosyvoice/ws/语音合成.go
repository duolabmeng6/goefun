// Package ws 使用百炼 WebSocket 协议合成 CosyVoice 语音，支持 MP3、WAV、PCM 和 Opus 音频。
package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/uuid"
	"github.com/duolabmeng6/goefun/v3/internal/voiceapi"
	"github.com/duolabmeng6/goefun/v3/voice"
	"github.com/duolabmeng6/goefun/v3/voice/cosyvoice"
	"golang.org/x/net/websocket"
)

// Endpoint 是百炼北京地域的 WebSocket 合成地址。
const Endpoint = "wss://dashscope.aliyuncs.com/api-ws/v1/inference"

// TTS 为每次合成建立独立连接和任务，支持并发调用。
type TTS struct {
	params  *cosyvoice.TTS
	config  websocket.Config
	timeout time.Duration
}

// New 创建 WebSocket 合成器。BaseURL 需为完整的 wss 地址，本机回环可用 ws。密钥为空时读取 DASHSCOPE_API_KEY。
// 默认整个任务超时为 60 秒。此传输方式独立拨号，不能传入 HTTPClient。
func New(cfg voice.Config) (*TTS, error) {
	if cfg.HTTPClient != nil {
		return nil, fmt.Errorf("%w，WebSocket 不接受 HTTPClient", voice.ErrConfig)
	}
	endpoint := cfg.BaseURL
	if endpoint == "" {
		endpoint = Endpoint
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("%w，WebSocket 地址无效", voice.ErrConfig)
	}
	origin := "https://" + u.Host
	if u.Scheme != "wss" {
		if u.Scheme != "ws" || u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback() {
			return nil, fmt.Errorf("%w，请使用 wss 地址", voice.ErrConfig)
		}
		origin = "http://" + u.Host
	}
	config, err := websocket.NewConfig(endpoint, origin)
	if err != nil {
		return nil, fmt.Errorf("%w，WebSocket 地址无效", voice.ErrConfig)
	}
	if cfg.APIKey == "" {
		cfg.APIKey = os.Getenv("DASHSCOPE_API_KEY")
	}
	cfg.BaseURL = ""
	params, err := cosyvoice.New(cfg)
	if err != nil {
		return nil, err
	}
	config.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	if cfg.Timeout == 0 {
		cfg.Timeout = time.Minute
	}
	return &TTS{params: params, config: *config, timeout: cfg.Timeout}, nil
}

// Speak 等待整个任务完成，最多保存 64 MiB 的音频。结果中的 request_id 为本次任务编号。
func (t *TTS) Speak(ctx context.Context, text string, overrides ...voice.Options) (*voice.Speech, error) {
	p, err := t.params.BuildPayload(text, overrides...)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	started := time.Now()
	id, err := t.run(ctx, p, &buf, 64<<20)
	if err != nil {
		return nil, err
	}
	c := voiceapi.Client{BaseURL: t.config.Location.String()}
	return c.Result("AliyunCosyVoiceTTS", text, buf.Bytes(), started, p, map[string]any{"voice": p["voice"], "request_id": id}), nil
}

// Stream 按接收顺序将二进制帧写入 dst，不缓存整个结果。只有服务确认任务完成且已写出音频时才成功。
func (t *TTS) Stream(ctx context.Context, text string, dst io.Writer, overrides ...voice.Options) error {
	if dst == nil {
		return fmt.Errorf("%w，缺少输出", voice.ErrConfig)
	}
	p, err := t.params.BuildPayload(text, overrides...)
	if err != nil {
		return err
	}
	_, err = t.run(ctx, p, dst, 0)
	return err
}

// run 使用独立的超时控制拨号、指令发送和读帧，取消时唤醒阻塞中的网络操作。
func (t *TTS) run(ctx context.Context, p map[string]any, dst io.Writer, limit int64) (id string, err error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	defer func() {
		if err != nil && ctx.Err() != nil {
			err = ctx.Err()
		}
	}()
	cfg := t.config
	conn, err := cfg.DialContext(ctx)
	if err != nil {
		return "", fmt.Errorf("%w，建立 WebSocket 连接失败", voice.ErrProvider)
	}
	done := make(chan struct{})
	defer close(done)
	defer conn.Close()
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.SetDeadline(time.Now())
		case <-done:
		}
	}()
	id = strings.ReplaceAll(uuid.New(), "-", "")
	return id, exchange(conn, id, p, dst, limit)
}

// send 发送启动、提交文本和结束输入三种指令，复用同一个任务编号。
func send(conn *websocket.Conn, id, action string, p map[string]any) error {
	input := map[string]any{}
	payload := map[string]any{"input": input}
	if action != "finish-task" {
		payload["task_group"] = "audio"
		payload["task"] = "tts"
		payload["function"] = "SpeechSynthesizer"
		payload["model"] = p["model"]
	}
	switch action {
	case "run-task":
		params := voiceapi.CosyParameters(p)
		if _, ok := params["text_type"]; !ok {
			params["text_type"] = "PlainText"
		}
		if _, ok := params["bit_rate"]; !ok && params["format"] == "opus" {
			params["bit_rate"] = 32
		}
		payload["parameters"] = params
	case "continue-task":
		input["text"] = p["text"]
	}
	header := map[string]string{"action": action, "task_id": id, "streaming": "duplex"}
	if err := websocket.JSON.Send(conn, map[string]any{"header": header, "payload": payload}); err != nil {
		return fmt.Errorf("%w，发送 WebSocket 指令失败", voice.ErrProvider)
	}
	return nil
}

type frame struct {
	Header struct {
		Event string
		ID    string `json:"task_id"`
		Code  string `json:"error_code"`
	}
	audio []byte
}

var codec = websocket.Codec{Unmarshal: func(data []byte, kind byte, v any) error {
	f := v.(*frame)
	switch kind {
	case websocket.BinaryFrame:
		f.audio = data
		return nil
	case websocket.TextFrame:
		return json.Unmarshal(data, f)
	default:
		return websocket.ErrNotSupported
	}
}}

// exchange 等待启动确认再发送文本，只接收当前任务的控制事件。短写和服务中断均作为失败处理。
func exchange(conn *websocket.Conn, id string, p map[string]any, dst io.Writer, limit int64) error {
	if err := send(conn, id, "run-task", p); err != nil {
		return err
	}
	started := false
	var count int64
	for {
		var f frame
		if err := codec.Receive(conn, &f); err != nil {
			return fmt.Errorf("%w，WebSocket 响应无效或提前中断", voice.ErrProvider)
		}
		if f.audio != nil {
			if !started {
				return fmt.Errorf("%w，任务启动前收到音频", voice.ErrProvider)
			}
			count += int64(len(f.audio))
			if limit > 0 && count > limit {
				return fmt.Errorf("%w，音频超过大小上限", voice.ErrProvider)
			}
			n, err := dst.Write(f.audio)
			if err != nil {
				return err
			}
			if n != len(f.audio) {
				return io.ErrShortWrite
			}
			continue
		}
		if f.Header.ID != id {
			return fmt.Errorf("%w，WebSocket 任务编号不匹配", voice.ErrProvider)
		}
		switch f.Header.Event {
		case "task-started":
			if started {
				return fmt.Errorf("%w，任务重复启动", voice.ErrProvider)
			}
			started = true
			if err := send(conn, id, "continue-task", p); err != nil {
				return err
			}
			if err := send(conn, id, "finish-task", p); err != nil {
				return err
			}
		case "task-finished":
			if count == 0 {
				return fmt.Errorf("%w，任务没有返回音频", voice.ErrProvider)
			}
			return nil
		case "task-failed":
			return fmt.Errorf("%w，合成失败，服务错误码 %.80q", voice.ErrProvider, f.Header.Code)
		case "result-generated":
			// 只输出音频，跳过单词时间戳等事件。
		default:
			return fmt.Errorf("%w，无法识别 WebSocket 事件", voice.ErrProvider)
		}
	}
}
