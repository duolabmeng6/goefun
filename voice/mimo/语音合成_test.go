package mimo_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/mimo"
)

// TestNew 检查系统音色清单、并列指令、覆盖参数和错误。
func TestNew(t *testing.T) {
	v := mimo.Voices()
	if len(v) != 9 || v[1].Gender != "Female" {
		t.Fatal(v)
	}
	for i, id := range []string{"mimo_default", "冰糖", "茉莉", "苏打", "白桦", "Mia", "Chloe", "Milo", "Dean"} {
		if v[i].ID != id {
			t.Fatal(v[i])
		}
	}
	t.Setenv("MIMO_API_KEY", "")
	if _, err := mimo.New(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	cfg := voice.Config{APIKey: "test", Options: voice.Options{"voice": mimo.Bingtang}}
	tts, err := mimo.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Options["voice"] = "变更"
	p, err := tts.BuildPayload("夜深了", false)
	want := map[string]any{"model": "mimo-v2.5-tts", "messages": []map[string]string{{"role": "assistant", "content": "夜深了"}}, "audio": map[string]string{"format": "wav", "voice": "冰糖"}}
	if err != nil || !reflect.DeepEqual(p, want) {
		t.Fatal(p, err)
	}
	for speed, line := range map[float64]string{1: "Use a natural default speaking speed.", 1.2: "Speak at about 1.2x normal speed.", 0.5: "Speak at about 0.5x normal speed, slower than usual."} {
		p, err := tts.BuildPayload("你好", false, voice.Options{"voice": mimo.Moli, "style": "轻快", "speed": speed})
		if err != nil || p["audio"].(map[string]string)["voice"] != "茉莉" || p["messages"].([]map[string]string)[0]["content"] != "轻快\n\n"+line {
			t.Fatal(p, err)
		}
	}
	for _, opts := range []voice.Options{{"speed": 0}, {"pitch": 1}, {"model": mimo.CloneModel}, {"model": mimo.DesignModel}, {"model": "bad"}, {"format": ""}, {"voice": ""}} {
		if _, err := tts.BuildPayload("文本", false, opts); !errors.Is(err, voice.ErrConfig) {
			t.Errorf("参数 %v 得到 %v", opts, err)
		}
	}
}

// TestNewDesigned 检查设计模式不带系统音色，语音描述排在风格之前。
func TestNewDesigned(t *testing.T) {
	cfg := voice.Config{APIKey: "demo", Options: voice.Options{"style": "自然"}}
	if _, err := mimo.NewDesigned(cfg, "  "); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	tts, err := mimo.NewDesigned(cfg, " 清晰 ")
	if err != nil {
		t.Fatal(err)
	}
	p, err := tts.BuildPayload("你好", false)
	if err != nil || p["model"] != mimo.DesignModel || len(p["audio"].(map[string]string)) != 1 || p["messages"].([]map[string]string)[0]["content"] != "清晰\n\n自然" {
		t.Fatal(p, err)
	}
}

// TestNewCloned 核对发送的参考录音、认证、返回音频和元数据脱敏。
func TestNewCloned(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "test-key")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("api-key") != "test-key" || r.Header.Get("Authorization") != "" {
			t.Error("MiMo 路径或请求头错误")
		}
		var p struct {
			Model    string
			Audio    map[string]string
			Messages []map[string]string
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		if p.Model != mimo.CloneModel || p.Audio["voice"] != "data:audio/mpeg;base64,c2FtcGxl" || len(p.Messages) != 2 || p.Messages[0]["content"] != "" {
			t.Error("样本或空提示消息缺失")
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"audio":{"data":"AAEC"}}}]}`)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "sample.mp3")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	tts, err := mimo.NewCloned(voice.Config{BaseURL: server.URL + "/v1"}, voice.Sample{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s, err := tts.Speak(context.Background(), "你好")
	if err != nil || !bytes.Equal(s.Audio, []byte{0, 1, 2}) || s.Metadata["provider"] != "MimoTTS" {
		t.Fatal(err)
	}
	meta, err := json.Marshal(s.Metadata)
	if err != nil || strings.Contains(string(meta), "c2FtcGxl") || !strings.Contains(string(meta), "redacted") {
		t.Fatal("元数据未移除样本")
	}
}

type sink struct {
	bytes.Buffer
	first chan struct{}
}

// Write 第一片写入后才允许测试服务发出第二片。
func (w *sink) Write(p []byte) (int, error) {
	if w.Len() == 0 {
		close(w.first)
	}
	return w.Buffer.Write(p)
}

// TestTTS_Stream 确认管理器在网络流结束前输出第一段，且默认使用 pcm16。
func TestTTS_Stream(t *testing.T) {
	wr := &sink{first: make(chan struct{})}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Stream bool
			Audio  map[string]string
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || !p.Stream || p.Audio["format"] != "pcm16" {
			t.Error(p, err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"audio\":{\"data\":\"YQ==\"}}}]}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-wr.first:
		case <-r.Context().Done():
			return
		}
		_, _ = io.WriteString(w, "data: {\"choices\":[]}\n\ndata: {\"choices\":[{\"delta\":{\"audio\":{\"data\":\"Yg==\"}}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	tts, err := mimo.New(voice.Config{BaseURL: server.URL, APIKey: "test"})
	if err != nil {
		t.Fatal(err)
	}
	c := voice.New语音管理器()
	if err := c.E添加角色("语音", tts); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.E流式合成(ctx, "你好", wr); err != nil || wr.String() != "ab" {
		t.Fatal(err, wr.String())
	}
}

// TestTTS_错误 保证无效音频、厂商错误和错误事件都无法冒充成功。
func TestTTS_错误(t *testing.T) {
	for _, body := range []string{`{"choices":[]}`, `{"error":{"code":400}}`, `{"choices":[{"message":{"audio":{"data":"!"}}}]}`, `{"choices":[{"message":{"audio":{"data":[1]}}}]}`, `{bad`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Accept") == "text/event-stream" {
				_, _ = io.WriteString(w, "data: ")
			}
			_, _ = io.WriteString(w, body)
		}))
		tts, err := mimo.New(voice.Config{APIKey: "test", BaseURL: server.URL})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tts.Speak(context.Background(), "文本"); !errors.Is(err, voice.ErrProvider) {
			t.Error(err)
		}
		if err := tts.Stream(context.Background(), "文本", io.Discard); !errors.Is(err, voice.ErrProvider) {
			t.Error(err)
		}
		server.Close()
	}
}
