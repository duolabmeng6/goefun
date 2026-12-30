package qwen_test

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
	"strings"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/qwen"
)

// TestNew 核对不同地域、音色列表、默认参数和无效的指令组合。
func TestNew(t *testing.T) {
	t.Setenv("DASHSCOPE_API_KEY", "")
	if _, err := qwen.New(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, v := range qwen.Voices() {
		ids[v.ID] = true
	}
	if len(ids) != 49 || !ids["Eldric Sage"] || qwen.Voices()[0].Name != "芊悦" {
		t.Fatal(ids)
	}
	tts, err := qwen.New(voice.Config{APIKey: "test", BaseURL: qwen.IntlBaseURL})
	testcheck.NoError(t, err)
	p, err := tts.BuildPayload("你好", voice.Options{"model": qwen.FlashModel})
	want := map[string]any{"model": "qwen3-tts-flash", "input": map[string]any{"text": "你好", "voice": "Cherry", "language_type": "Chinese"}}
	if err != nil || !reflect.DeepEqual(p, want) {
		t.Fatal(p, err)
	}
	for _, opt := range []voice.Options{{"model": qwen.FlashModel, "instructions": "快速"}, {"model": qwen.FlashModel, "optimize_instructions": true}, {"voice": ""}, {"speed": 1.2}, {"language_type": 0}} {
		if _, err := tts.BuildPayload("文本", opt); !errors.Is(err, voice.ErrConfig) {
			t.Error(opt, err)
		}
	}
}

// TestTTS_Speak 通过两个独立服务验证合成与下载请求隔离、签名保留和元数据。
func TestTTS_Speak(t *testing.T) {
	t.Setenv("DASHSCOPE_API_KEY", "local")
	var downloads atomic.Int32
	audio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.URL.RequestURI() != "/audio.wav?sig=local" {
			t.Error("下载请求错误")
		}
		_, _ = w.Write([]byte{0, 1, 2})
	}))
	defer audio.Close()
	link := audio.URL + "/audio.wav?sig=local"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/v1/services/aigc/multimodal-generation/generation" || r.Header.Get("Authorization") != "Bearer local" {
			t.Error("合成请求错误")
		}
		var p map[string]any
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		want := map[string]any{"model": "qwen3-tts-instruct-flash", "input": map[string]any{"text": "欢迎", "voice": "Ethan", "language_type": "Chinese", "instructions": "轻快", "optimize_instructions": true}}
		if !reflect.DeepEqual(p, want) {
			t.Error(p)
		}
		_, _ = fmt.Fprintf(w, `{"output":{"audio":{"url":%q}},"usage":{"input_tokens":16},"request_id":"req-1"}`, link)
	}))
	defer api.Close()
	tts, err := qwen.New(voice.Config{BaseURL: api.URL + "/api/v1/services/aigc/multimodal-generation/generation", Options: voice.Options{"voice": qwen.Ethan}})
	testcheck.NoError(t, err)
	s, err := tts.Speak(context.Background(), "欢迎", voice.Options{"instructions": "轻快", "optimize_instructions": true})
	if err != nil || downloads.Load() != 1 || !bytes.Equal(s.Audio, []byte{0, 1, 2}) || s.Metadata["request_id"] != "req-1" || s.Metadata["provider"] != "AliyunTTS" || s.Metadata["audio_url"] != link || s.Metadata["usage"].(map[string]any)["input_tokens"] != float64(16) {
		t.Fatal(s, err)
	}
}

// TestTTS_Stream 验证数据分片、无音频的尾包和流式错误。
func TestTTS_Stream(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		ok          bool
	}{
		{`{"output":{"audio":{"data":"YQ=="}}}` + "\n\ndata:" + `{"output":{"audio":{"data":"Yg=="}}}` + "\n\ndata:" + `{"output":{"audio":{"url":"ignored"}}}`, "ab", true},
		{`{"code":"BadRequest","message":"private"}`, "", false},
		{`{"output":{"audio":{"data":"!"}}}`, "", false},
		{`{"output":{"audio":{"data":7}}}`, "", false},
		{`{"output":{}}`, "", false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.Header.Get("X-DashScope-SSE") != "enable" {
				t.Error("请求没有开启流模式")
			}
			_, _ = io.WriteString(w, "data: "+tc.input+"\n\n")
		}))
		tts, err := qwen.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
		testcheck.NoError(t, err)
		var out bytes.Buffer
		err = tts.Stream(context.Background(), "你好", &out)
		s.Close()
		if out.String() != tc.want || tc.ok && err != nil || !tc.ok && (!errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "private")) {
			t.Error(tc, out.String(), err)
		}
	}
}

// TestTTS_失败响应 验证合成错误、下载地址缺失和无效 JSON。
func TestTTS_失败响应(t *testing.T) {
	for _, body := range []string{`{"code":"Denied"}`, `{"output":{"audio":{}}}`, "invalid"} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
		tts, err := qwen.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
		testcheck.NoError(t, err)
		_, err = tts.Speak(context.Background(), "你好")
		s.Close()
		if !errors.Is(err, voice.ErrProvider) {
			t.Error(err)
		}
	}
}

// 为新加坡地域选择普通 Flash 模型，只做本地参数检查。
func ExampleNew() {
	t, err := qwen.New(voice.Config{APIKey: "demo", BaseURL: qwen.IntlBaseURL, Options: voice.Options{"model": qwen.FlashModel}})
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎")
	if err != nil {
		panic(err)
	}
	fmt.Println(p["model"])
	// Output: qwen3-tts-flash
}

// 查看合成指令和音色。
func ExampleTTS_BuildPayload() {
	t, err := qwen.New(voice.Config{APIKey: "demo"})
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎", voice.Options{"instructions": "自然、轻快"})
	if err != nil {
		panic(err)
	}
	input := p["input"].(map[string]any)
	fmt.Println(input["voice"], input["instructions"])
	// Output: Cherry 自然、轻快
}

// 用本地服务分别提供合成响应和音频文件。
func ExampleTTS_Speak() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			_, _ = w.Write([]byte{1, 2})
			return
		}
		_, _ = fmt.Fprintf(w, `{"output":{"audio":{"url":"http://%s/a.wav"}}}`, r.Host)
	}))
	defer s.Close()
	t, err := qwen.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	result, err := t.Speak(context.Background(), "欢迎")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Audio)
	// Output: [1 2]
}

// 用回环服务返回一个流式事件，直接写出解码后的音频。
func ExampleTTS_Stream() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `data: {"output":{"audio":{"data":"AQI="}}}

`)
	}))
	defer s.Close()
	t, err := qwen.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	var out bytes.Buffer
	if err := t.Stream(context.Background(), "欢迎", &out); err != nil {
		panic(err)
	}
	fmt.Println(out.Bytes())
	// Output: [1 2]
}

// 用中文名查找音色。
func ExampleVoices() {
	for _, v := range qwen.Voices() {
		if v.Name == "芊悦" {
			fmt.Println(v.ID)
		}
	}
	// Output: Cherry
}
