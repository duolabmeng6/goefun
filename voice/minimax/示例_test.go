package minimax_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/duolabmeng6/goefun/v3/voice"
	"github.com/duolabmeng6/goefun/v3/voice/minimax"
)

// 用系统音色创建旁白角色，注册本身不发送请求。
func ExampleNew() {
	t, err := minimax.New(voice.Config{APIKey: "demo", Options: voice.Options{"voice": minimax.MaleQnQingse}})
	if err != nil {
		panic(err)
	}
	c := voice.New语音管理器()
	if err := c.E添加角色("旁白", t); err != nil {
		panic(err)
	}
	fmt.Println(c.E取角色列表())
	// Output: [旁白]
}

// 按语言选择全部粤语音色。
func ExampleVoices() {
	fmt.Println(len(minimax.Voices("中文 (粤语)")))
	// Output: 6
}

// 用 ID 查询音色的语言与说明。
func ExampleLookupVoice() {
	v, ok := minimax.LookupVoice("male-qn-qingse")
	fmt.Println(ok, v.Note)
	// Output: true 中文 (普通话) / 青涩青年音色
}

// 单次覆盖情绪和语速，查看发给 MiniMax 的参数。
func ExampleTTS_BuildPayload() {
	t, err := minimax.New(voice.Config{APIKey: "demo"})
	if err != nil {
		panic(err)
	}
	p, err := t.BuildPayload("欢迎回来。", false, voice.Options{"emotion": "happy", "speed": 1.2})
	if err != nil {
		panic(err)
	}
	v := p["voice_setting"].(map[string]any)
	fmt.Println(v["voice_id"], v["emotion"], v["speed"])
	// Output: male-qn-qingse happy 1.2
}

// 通过回环服务检查十六进制音频和追踪号。
func ExampleTTS_Speak() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"audio":"0102"},"trace_id":"demo"}`)
	}))
	defer s.Close()
	t, err := minimax.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	r, err := t.Speak(context.Background(), "你好")
	if err != nil {
		panic(err)
	}
	fmt.Println(r.Audio, r.Metadata["trace_id"])
	// Output: [1 2] demo
}

// 本地服务在末包中回传完整音频，已输出的内容只保留一次。
func ExampleTTS_Stream() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `data: {"data":{"status":1,"audio":"0102"}}

data: {"data":{"status":2,"audio":"010203"}}

`)
	}))
	defer s.Close()
	t, err := minimax.New(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	var dst bytes.Buffer
	if err = t.Stream(context.Background(), "欢迎", &dst); err != nil {
		panic(err)
	}
	fmt.Println(dst.Bytes())
	// Output: [1 2 3]
}
