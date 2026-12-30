package cosyvoice_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
)

// TestNew 核对环境变量、地区和默认的配置校验。
func TestNew(t *testing.T) {
	t.Setenv("DASHSCOPE_API_KEY", "")
	if _, err := cosyvoice.New(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	t.Setenv("DASHSCOPE_API_KEY", "local")
	if _, err := cosyvoice.New(voice.Config{BaseURL: cosyvoice.IntlBaseURL}); err != nil {
		t.Fatal(err)
	}
	for _, o := range []voice.Options{
		{"volume": 101}, {"volume": -1}, {"sample_rate": 11025}, {"sample_rate": 22050, "format": "opus"}, {"format": "aac"},
		{"speech_rate": 0.4}, {"pitch_rate": 2.01}, {"seed": -1}, {"seed": 65536}, {"additional_params": 42},
		{"additional_params": map[string]any{"text": "错误"}}, {"language_hints": 1}, {"language_hints": []any{nil}}, {"voice": " "}, {"model": ""}, {"speed": 1.2},
	} {
		if _, err := cosyvoice.New(voice.Config{Options: o}); !errors.Is(err, voice.ErrConfig) {
			t.Error(o, err)
		}
	}
}

// TestVoices 核对系统音色的唯一性、能力标记和副本隔离。
func TestVoices(t *testing.T) {
	all := cosyvoice.Voices()
	if len(all) != 87 || all[0].Name != "龙安洋" || !all[0].SupportsInstruction {
		t.Fatal(len(all))
	}
	seen := map[string]bool{}
	for _, s := range all {
		v, ok := cosyvoice.LookupVoice(s.ID)
		if !ok || v != s || v.Model != cosyvoice.Model || s.ID == "" || seen[s.ID] {
			t.Fatal(s)
		}
		seen[s.ID] = true
	}
	all[0].ID = "modified"
	testcheck.Requiref(t, cosyvoice.Voices()[0].ID == "longanyang", "音色列表被修改")
}

// TestLookupVoice 检查韩语音色、中文说明以及自定义音色的查找。
func TestLookupVoice(t *testing.T) {
	v, ok := cosyvoice.LookupVoice(cosyvoice.LoongkyongV3)
	if !ok || v.Language != "韩语" || v.SupportsSSML || v.SupportsTimestamp {
		t.Fatal(v, ok)
	}
	v, ok = cosyvoice.LookupVoice(cosyvoice.LonganranV3)
	if !ok || v.Note != "活泼质感女" {
		t.Fatal(v, ok)
	}
	if _, ok = cosyvoice.LookupVoice("custom"); ok {
		t.Fatal("误识别自定义音色")
	}
}

// TestTTS_BuildPayload 检查参数边界、继承与单次覆盖，确保可变子项不与默认值共享。
func TestTTS_BuildPayload(t *testing.T) {
	h := []string{"zh", "en"}
	tts, err := cosyvoice.New(voice.Config{APIKey: "local", Options: voice.Options{"language_hints": h}})
	testcheck.NoError(t, err)
	h[0] = "invalid"
	p, err := tts.BuildPayload("你好", voice.Options{"speech_rate": 1.2, "language_hints": "en", "format": "WAV", "sample_rate": 44100, "volume": 0, "seed": 65535})
	if err != nil || p["format"] != "wav" || p["volume"] != 0 || p["speech_rate"] != 1.2 || !reflect.DeepEqual(p["language_hints"], []string{"en"}) {
		t.Fatal(p, err)
	}
	p, err = tts.BuildPayload("你好", voice.Options{"voice": nil})
	want := map[string]any{"model": "cosyvoice-v3-flash", "voice": "longanyang", "text": "你好", "format": "mp3", "sample_rate": 24000, "volume": 50, "speech_rate": 1.0, "pitch_rate": 1.0, "seed": 0, "synthesis_type": 0, "language_hints": []string{"zh", "en"}}
	if err != nil || !reflect.DeepEqual(p, want) {
		t.Fatal(p, err)
	}
	if _, err = tts.BuildPayload(" "); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
}

// TestTTS_Speak 在本地验证合成请求、二次下载和两种协议之间的参数映射。
func TestTTS_Speak(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/audio" {
			testcheck.Checkf(t, r.Header.Get("Authorization") == "" && r.Method == "GET", "下载携带鉴权")
			fmt.Fprint(w, "audio")
			return
		}
		if r.Method != "POST" || r.URL.Path != "/api/v1/services/audio/tts/SpeechSynthesizer" || r.Header.Get("Authorization") != "Bearer local" {
			t.Error("请求路径或认证错误")
		}
		var p struct {
			Model string
			Input map[string]any
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		want := map[string]any{"voice": "longanyang", "text": "你好", "format": "mp3", "sample_rate": 24000.0, "volume": 50.0, "rate": 1.2, "pitch": 1.0, "seed": 0.0, "type": 0.0, "instruction": "自然", "language_hints": []any{"zh"}, "enable_ssml": true}
		if p.Model != cosyvoice.Model || !reflect.DeepEqual(p.Input, want) {
			t.Error(p)
		}
		fmt.Fprintf(w, `{"output":{"audio":{"url":"http://%s/audio"}},"request_id":"a1"}`, r.Host)
	}))
	defer s.Close()
	tts, err := cosyvoice.New(voice.Config{BaseURL: s.URL + "/api/v1/", APIKey: "local"})
	testcheck.NoError(t, err)
	ctx := context.Background()
	speech, err := tts.Speak(ctx, "你好", voice.Options{"speech_rate": 1.2, "instruction": "自然", "language_hints": "zh", "additional_params": map[string]any{"enable_ssml": true}})
	if err != nil || string(speech.Audio) != "audio" || speech.Text != "你好" || speech.Metadata["provider"] != "AliyunCosyVoiceTTS" || speech.Metadata["voice"] != "longanyang" || speech.Metadata["request_id"] != "a1" {
		t.Fatal(speech, err)
	}
	for _, o := range []voice.Options{{"format": "opus"}, {"sample_rate": 1}} {
		if _, err = tts.Speak(ctx, "文本", o); !errors.Is(err, voice.ErrConfig) {
			t.Error(err)
		}
	}
}

// TestTTS_Stream 核对分片顺序、无效载荷及写入失败立即停止。
func TestTTS_Stream(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testcheck.Checkf(t, r.Header.Get("X-DashScope-SSE") == "enable" && r.Method == "POST", "未开启流式模式")
		fmt.Fprintln(w, `data: {"output":{"audio":{"data":"YQ=="}}}
data: {"output":{"audio":{"data":"YmM="}}}
data: {"output":{"audio":{"url":"https://example.invalid/test"}}}`)
	}))
	defer s.Close()
	tts, err := cosyvoice.New(voice.Config{BaseURL: s.URL, APIKey: "local"})
	testcheck.NoError(t, err)
	var buf bytes.Buffer
	ctx := context.Background()
	if err = tts.Stream(ctx, "字节", &buf); err != nil || buf.String() != "abc" {
		t.Fatal(buf.String(), err)
	}
	if err = tts.Stream(ctx, "字节", nil); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if err = tts.Stream(ctx, "字节", io.Discard, voice.Options{"format": "opus"}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if err = tts.Stream(ctx, " ", io.Discard); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	r, w := io.Pipe()
	_ = r.Close()
	defer w.Close()
	if err = tts.Stream(ctx, "字节", w); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = tts.Speak(ctx, "字节"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// 列出首个系统音色和支持的模型。
func ExampleVoices() {
	v := cosyvoice.Voices()[0]
	fmt.Println(v.Name, v.Model)
	// Output: 龙安洋 cosyvoice-v3-flash
}

// 根据音色 ID 检查指令能力。
func ExampleLookupVoice() {
	v, ok := cosyvoice.LookupVoice(cosyvoice.Longanyang)
	fmt.Println(ok, v.SupportsInstruction)
	// Output: true true
}

// 选择系统音色并创建合成器。示例只在本地检查配置。
func ExampleNew() {
	tts, err := cosyvoice.New(voice.Config{APIKey: "demo", Options: voice.Options{"voice": cosyvoice.Longanhuan}})
	fmt.Println(tts != nil, err)
	// Output: true <nil>
}

// 调整单次语速，查看即将使用的音色和参数。
func ExampleTTS_BuildPayload() {
	tts, _ := cosyvoice.New(voice.Config{APIKey: "demo"})
	p, err := tts.BuildPayload("早上好", voice.Options{"speech_rate": 1.2})
	fmt.Println(p["voice"], p["speech_rate"], err)
	// Output: longanyang 1.2 <nil>
}

// 用本地服务模拟合成和临时音频下载。
func ExampleTTS_Speak() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, "abc")
			return
		}
		fmt.Fprintf(w, `{"output":{"audio":{"url":"http://%s/bytes"}}}`, r.Host)
	}))
	defer s.Close()
	tts, _ := cosyvoice.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	result, err := tts.Speak(context.Background(), "早上好")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.Text, result.Metadata["voice"], len(result.Audio))
	// Output: 早上好 longanyang 3
}

// 从本地事件流读取一段原始音频。
func ExampleTTS_Stream() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `data: {"output":{"audio":{"data":"AQI="}}}`)
	}))
	defer s.Close()
	tts, _ := cosyvoice.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	var dst bytes.Buffer
	err := tts.Stream(context.Background(), "早上好", &dst, voice.Options{"format": "pcm"})
	fmt.Println(dst.Bytes(), err)
	// Output: [1 2] <nil>
}
