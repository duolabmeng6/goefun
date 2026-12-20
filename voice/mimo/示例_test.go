package mimo_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/mimo"
)

// 选择冰糖作为默认音色并检查请求配置。
func ExampleNew() {
	t, err := mimo.New(voice.Config{APIKey: "demo", Options: voice.Options{"voice": mimo.Bingtang}})
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎", false)
	if err != nil {
		panic(err)
	}
	fmt.Println(p["audio"])
	// Output: map[format:wav voice:冰糖]
}

// 设计音色使用文字描述，无需指定预置音色 ID。
func ExampleNewDesigned() {
	t, err := mimo.NewDesigned(voice.Config{APIKey: "demo"}, "清晰明亮的中音")
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎", false)
	if err != nil {
		panic(err)
	}
	fmt.Println(p["model"], p["audio"])
	// Output: mimo-v2.5-tts-voicedesign map[format:wav]
}

// 读取临时测试字节模拟本地授权样本，只检查模式，不输出录音或发起请求。
func ExampleNewCloned() {
	dir, err := os.MkdirTemp("", "sample-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "sample.wav")
	if err := os.WriteFile(p, []byte{1, 2}, 0600); err != nil {
		panic(err)
	}
	t, err := mimo.NewCloned(voice.Config{APIKey: "demo"}, voice.Sample{Path: p})
	if err != nil {
		panic(err)
	}
	body, err := t.BuildPayload("欢迎", false)
	if err != nil {
		panic(err)
	}
	fmt.Println(body["model"])
	// Output: mimo-v2.5-tts-voiceclone
}

// 只为这一句设置风格与语速。
func ExampleTTS_BuildPayload() {
	t, err := mimo.New(voice.Config{APIKey: "demo"})
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎", false, voice.Options{"style": "活泼", "speed": 1.2})
	if err != nil {
		panic(err)
	}
	fmt.Println(p["messages"].([]map[string]string)[0]["content"])
	// Output:
	// 活泼
	//
	// Speak at about 1.2x normal speed.
}

// 用回环服务演示将 MiMo 的 Base64 音频解码成字节。
func ExampleTTS_Speak() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"choices":[{"message":{"audio":{"data":"AAEC"}}}]}`)
	}))
	defer s.Close()
	t, err := mimo.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	result, err := t.Speak(context.Background(), "欢迎")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Audio)
	// Output: [0 1 2]
}

// 用本地服务发送一个音频分片，接收到内存中。
func ExampleTTS_Stream() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"audio":{"data":"AQA="}}}]}

data: [DONE]

`)
	}))
	defer s.Close()
	t, err := mimo.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	var b bytes.Buffer
	if err := t.Stream(context.Background(), "欢迎", &b); err != nil {
		panic(err)
	}
	fmt.Println(b.Bytes())
	// Output: [1 0]
}

// 筛选中文系统音色。
func ExampleVoices() {
	var names []string
	for _, v := range mimo.Voices() {
		if v.Language == "Chinese" {
			names = append(names, v.Name)
		}
	}
	fmt.Println(names)
	// Output: [冰糖 茉莉 苏打 白桦]
}
