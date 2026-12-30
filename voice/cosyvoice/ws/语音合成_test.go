package ws

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"golang.org/x/net/websocket"
)

type command struct {
	Header struct {
		Action    string
		ID        string `json:"task_id"`
		Streaming string
	}
	Payload struct {
		Model          string
		Group          string `json:"task_group"`
		Task, Function string
		Parameters     map[string]any
		Input          map[string]any
	}
}

// next 读取一次客户端指令。
func next(c *websocket.Conn) command {
	var cmd command
	_ = websocket.JSON.Receive(c, &cmd)
	return cmd
}

// event 模拟服务端的控制事件。
func event(c *websocket.Conn, id, kind string) {
	_ = websocket.JSON.Send(c, map[string]any{"header": map[string]string{"task_id": id, "event": kind, "error_code": "BadRequest", "error_message": "private"}})
}

// server 为每次握手创建一个本地模拟任务并读取启动指令。
func server(fn func(*websocket.Conn, command)) (voice.Config, func()) {
	s := httptest.NewServer(websocket.Handler(func(c *websocket.Conn) {
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		fn(c, next(c))
	}))
	return voice.Config{APIKey: "local", BaseURL: "ws" + strings.TrimPrefix(s.URL, "http") + "/api-ws/v1/inference", Timeout: 4 * time.Second}, s.Close
}

// TestNew 覆盖鉴权、环境变量、无效参数和连接失败。
func TestNew(t *testing.T) {
	t.Setenv("DASHSCOPE_API_KEY", "")
	if _, err := New(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	t.Setenv("DASHSCOPE_API_KEY", "local")
	s, err := New(voice.Config{})
	if err != nil || s.config.Location.String() != Endpoint || s.config.Header.Get("Authorization") != "Bearer local" || s.timeout != time.Minute {
		t.Fatal(err)
	}
	for _, cfg := range []voice.Config{
		{BaseURL: "http://demo"}, {BaseURL: "ws://example.com/ws"}, {BaseURL: "wss://key@host/ws"}, {BaseURL: "wss://host/ws?private"},
		{BaseURL: "wss:///"}, {BaseURL: "://"}, {HTTPClient: &http.Client{}}, {Options: voice.Options{"speed": 1.2}}, {Timeout: -1},
	} {
		if _, err = New(cfg); !errors.Is(err, voice.ErrConfig) {
			t.Fatal(cfg.BaseURL, err)
		}
	}
	cfg, closeDemo := server(func(*websocket.Conn, command) {})
	closeDemo()
	s, err = New(cfg)
	testcheck.NoError(t, err)
	if _, err = s.Speak(context.Background(), "文本"); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = s.Speak(ctx, "你好"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = s.Speak(ctx, " "); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
}

// TestTTS_Speak 并发核对任务编号、指令顺序、鉴权和 Opus 参数，二进制内容不按 JSON 解码。
func TestTTS_Speak(t *testing.T) {
	var seen sync.Map
	cfg, closeDemo := server(func(c *websocket.Conn, start command) {
		id := start.Header.ID
		_, err := hex.DecodeString(id)
		if _, loaded := seen.LoadOrStore(id, true); loaded || err != nil || len(id) != 32 || id[12] != '4' {
			t.Error("任务编号无效或重复", id)
		}
		if c.Request().Header.Get("Authorization") != "Bearer local" || c.Request().URL.Path != "/api-ws/v1/inference" || start.Header.Action != "run-task" || start.Header.Streaming != "duplex" {
			t.Error("启动错误", start)
		}
		p := start.Payload
		want := map[string]any{"text_type": "PlainText", "voice": "longanyang", "format": "opus", "sample_rate": 24000.0, "pitch": 1.0, "rate": 1.5, "volume": 50.0, "seed": 0.0, "type": 0.0, "bit_rate": 32.0, "language_hints": []any{"zh"}, "instruction": "平稳", "enable_ssml": true}
		if p.Model != "cosyvoice-v3-flash" || p.Group != "audio" || p.Task != "tts" || p.Function != "SpeechSynthesizer" || !reflect.DeepEqual(p.Parameters, want) || len(p.Input) != 0 {
			t.Error("参数不匹配", p)
		}
		event(c, id, "task-started")
		submit, finish := next(c), next(c)
		if submit.Header.ID != id || submit.Header.Action != "continue-task" || submit.Payload.Model != p.Model || submit.Payload.Input["text"] != "你好" || submit.Payload.Parameters != nil || finish.Header.Action != "finish-task" || finish.Header.ID != id || finish.Payload.Input == nil || finish.Payload.Model != "" {
			t.Error("提交或结束指令错误", submit, finish)
		}
		event(c, id, "result-generated")
		_ = websocket.Message.Send(c, []byte("{}"))
		_ = websocket.Message.Send(c, []byte{0, 1})
		event(c, id, "task-finished")
	})
	defer closeDemo()
	cfg.Options = voice.Options{"format": "opus", "instruction": "平稳", "language_hints": "zh", "additional_params": map[string]any{"enable_ssml": true}}
	s, err := New(cfg)
	testcheck.NoError(t, err)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := s.Speak(context.Background(), "你好", voice.Options{"speech_rate": 1.5})
			if err != nil {
				t.Error(err)
				return
			}
			if _, ok := seen.Load(out.Metadata["request_id"]); !ok || out.Text != "你好" || out.Metadata["voice"] != "longanyang" || out.Metadata["base_url"] != cfg.BaseURL || !bytes.Equal(out.Audio, []byte{'{', '}', 0, 1}) {
				t.Error(out)
			}
		}()
	}
	wg.Wait()
}

// TestTTS_Stream 服务端等待消费第一段后才发送第二段，验证没有缓存整个任务。
func TestTTS_Stream(t *testing.T) {
	consumed := make(chan struct{})
	cfg, closeDemo := server(func(c *websocket.Conn, start command) {
		id := start.Header.ID
		event(c, id, "task-started")
		next(c)
		next(c)
		_ = websocket.Message.Send(c, []byte("one"))
		select {
		case <-consumed:
		case <-time.After(4 * time.Second):
			return
		}
		_ = websocket.Message.Send(c, []byte("two"))
		event(c, id, "task-finished")
	})
	defer closeDemo()
	s, err := New(cfg)
	testcheck.NoError(t, err)
	ctx := context.Background()
	if err = s.Stream(ctx, "你好", nil); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if err = s.Stream(ctx, " ", io.Discard); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	r, w := io.Pipe()
	defer r.Close()
	go func() { _ = w.CloseWithError(s.Stream(ctx, "你好", w)) }()
	first := make([]byte, 3)
	_, err = io.ReadFull(r, first)
	close(consumed)
	if err != nil || string(first) != "one" {
		t.Fatal(first, err)
	}
	rest, err := io.ReadAll(r)
	if err != nil || string(rest) != "two" {
		t.Fatal(rest, err)
	}
}

type shortWriter struct{}

// Write 模拟目标设备短写。
func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

// TestExchange 检查协议异常、服务错误、提前断开以及写入失败。
func TestExchange(t *testing.T) {
	for _, name := range []string{"task-failed", "mismatch", "invalid", "unknown", "early", "task-started", "empty", "truncated", "short", "limit", "writer"} {
		name := name
		t.Run(name, func(t *testing.T) {
			cfg, closeDemo := server(func(c *websocket.Conn, start command) {
				id := start.Header.ID
				switch name {
				case "mismatch":
					event(c, "another", "task-started")
					return
				case "invalid":
					_ = websocket.Message.Send(c, "bad")
					return
				case "early":
					_ = websocket.Message.Send(c, []byte("early"))
					return
				case "task-failed", "unknown":
					event(c, id, name)
					return
				}
				event(c, id, "task-started")
				next(c)
				next(c)
				if name == "task-started" {
					event(c, id, name)
					return
				}
				if name != "empty" {
					_ = websocket.Message.Send(c, []byte("part"))
				}
				if name != "truncated" {
					event(c, id, "task-finished")
				}
			})
			defer closeDemo()
			s, err := New(cfg)
			testcheck.NoError(t, err)
			var dst io.Writer = io.Discard
			expected := voice.ErrProvider
			if name == "short" {
				dst = shortWriter{}
				expected = io.ErrShortWrite
			}
			if name == "writer" {
				r, w := io.Pipe()
				_ = r.Close()
				defer w.Close()
				dst = w
				expected = io.ErrClosedPipe
			}
			if name == "limit" {
				p, _ := s.params.BuildPayload("普通")
				_, err = s.run(context.Background(), p, dst, 2)
			} else {
				err = s.Stream(context.Background(), "普通", dst)
			}
			if !errors.Is(err, expected) || strings.Contains(err.Error(), "private") {
				t.Fatal(err)
			}
		})
	}
}

// TestCancel 验证在服务没有返回首包时仍能取消和超时。
func TestCancel(t *testing.T) {
	for _, explicit := range []bool{true, false} {
		explicit := explicit
		ctx, cancel := context.WithCancel(context.Background())
		cfg, closeDemo := server(func(c *websocket.Conn, _ command) {
			if explicit {
				cancel()
			}
			next(c)
		})
		want := context.Canceled
		if !explicit {
			cfg.Timeout = 100 * time.Millisecond
			want = context.DeadlineExceeded
		}
		s, err := New(cfg)
		testcheck.NoError(t, err)
		_, err = s.Speak(ctx, "你好")
		cancel()
		closeDemo()
		if !errors.Is(err, want) {
			t.Fatal(err)
		}
	}
}
