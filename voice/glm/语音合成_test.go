package glm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/glm"
)

// TestTTS_Speak 核对智谱路径、鉴权、参数、字节和本次合成元数据。
func TestTTS_Speak(t *testing.T) {
	t.Setenv("ZHIPUAI_API_KEY", "local-test")
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.Method != "POST" || r.URL.Path != "/api/paas/v4/audio/speech" || r.Header.Get("Authorization") != "Bearer local-test" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("认证或路径错误")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		want := map[string]any{"model": "glm-tts", "input": "夜深了。", "voice": "female", "response_format": "wav", "speed": 1.2, "volume": 0.8}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("请求 %v", body)
		}
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write([]byte("audio-bytes"))
	}))
	defer server.Close()
	tts, err := glm.New(voice.Config{BaseURL: server.URL + "/api/paas/v4/audio/speech/", Options: voice.Options{"volume": 0.8}})
	testcheck.NoError(t, err)
	p, err := tts.BuildPayload("hello", voice.Options{"voice": "custom", "request_id": "req", "user_id": "user", "watermark_enabled": false, "sensitive_word_check": true, "encode_format": "pcm", "extra_body": map[string]any{"temperature": 0.1}})
	want := map[string]any{"model": "glm-tts", "input": "hello", "voice": "custom", "response_format": "wav", "speed": 1.0, "volume": 0.8, "watermark_enabled": false, "request_id": "req", "user_id": "user", "sensitive_word_check": true, "encode_format": "pcm", "extra_body": map[string]any{"temperature": 0.1}}
	if err != nil || !reflect.DeepEqual(p, want) || count.Load() != 0 {
		t.Fatal(p, err)
	}
	c := voice.New语音管理器()
	testcheck.NoError(t, c.E添加角色("旁白", tts))
	result, err := c.E合成(context.Background(), "夜深了。", voice.Options{"speed": 1.2})
	testcheck.NoError(t, err)
	m := result.Metadata
	if count.Load() != 1 || string(result.Audio) != "audio-bytes" || m["provider"] != "GLMTTS" || m["model"] != "glm-tts" || m["voice"] != "female" || m["response_format"] != "wav" || m["audio_bytes"] != 11 {
		t.Fatal(result)
	}
}

// TestNew 用无效配置与临时服务确认调用失败会传回错误。
func TestNew(t *testing.T) {
	t.Setenv("ZHIPUAI_API_KEY", "")
	if _, err := glm.New(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if _, err := glm.New(voice.Config{APIKey: "test", Options: voice.Options{"volume": 0}}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "不可用", http.StatusBadGateway)
	}))
	defer server.Close()
	tts, err := glm.New(voice.Config{APIKey: "test", BaseURL: server.URL})
	testcheck.NoError(t, err)
	for _, opts := range []voice.Options{{"pitch": 1}, {"speed": 0}, {"speed": 2.1}, {"volume": -1}, {"volume": 11}, {"response_format": "mp3"}, {"watermark_enabled": 1}, {"extra_body": "bad"}, {"voice": " "}} {
		if _, err := tts.BuildPayload("文本", opts); !errors.Is(err, voice.ErrConfig) {
			t.Errorf("参数 %v，错误 %v", opts, err)
		}
	}
	for _, speed := range []float64{0.5, 2} {
		if _, err := tts.BuildPayload("文本", voice.Options{"speed": speed, "volume": 10, "response_format": "pcm"}); err != nil {
			t.Error(err)
		}
	}
	if _, err := tts.Speak(context.Background(), "文本"); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
}

// TestVoices 检查系统音色 ID、中文名称与列表的独立性。
func TestVoices(t *testing.T) {
	v := glm.Voices()
	if len(v) != 9 || v[2].Name != "彤彤" || v[2].Note != "默认音色" {
		t.Fatal(v)
	}
	for i, id := range []string{"female", "male", "tongtong", "chuichui", "xiaochen", "jam", "kazi", "douji", "luodo"} {
		if v[i].ID != id {
			t.Errorf("音色 %d 得到 %s", i, v[i].ID)
		}
	}
	v[0].ID = ""
	testcheck.Requiref(t, glm.Voices()[0].ID == "female", "音色表不应共享")
}

// 默认系统音色也可以通过常量选择，此处只构造合成器。
func ExampleNew() {
	tts, err := glm.New(voice.Config{APIKey: "demo", Options: voice.Options{"voice": glm.Tongtong}})
	if err != nil {
		panic(err)
	}
	c := voice.New语音管理器()
	if err := c.E添加角色("旁白", tts); err != nil {
		panic(err)
	}
	fmt.Println(c.E取默认角色())
	// Output: 旁白
}

// 在本地检查单次语速和已有复刻音色的 ID。
func ExampleTTS_BuildPayload() {
	tts, err := glm.New(voice.Config{APIKey: "demo"})
	if err != nil {
		panic(err)
	}
	p, err := tts.BuildPayload("你好", voice.Options{"voice": "custom-id", "speed": 1.25})
	if err != nil {
		panic(err)
	}
	fmt.Println(p["voice"], p["speed"], p["response_format"])
	// Output: custom-id 1.25 wav
}

// 用本地服务演示读取 PCM 音频。
func ExampleTTS_Speak() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte{1, 0, 2, 0})
	}))
	defer server.Close()
	tts, err := glm.New(voice.Config{APIKey: "demo", BaseURL: server.URL})
	if err != nil {
		panic(err)
	}
	s, err := tts.Speak(context.Background(), "欢迎", voice.Options{"response_format": "pcm"})
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Text, s.Metadata["response_format"], len(s.Audio))
	// Output: 欢迎 pcm 4
}

// 查找彤彤的音色 ID。
func ExampleVoices() {
	for _, v := range glm.Voices() {
		if v.Name == "彤彤" {
			fmt.Println(v.ID)
		}
	}
	// Output: tongtong
}
