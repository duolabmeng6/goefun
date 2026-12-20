package minimax_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v3/voice"
	"github.com/duolabmeng6/goefun/v3/voice/minimax"
)

// previewServer 用本地服务模拟上传、复刻与试听，避免产生实际费用。
func previewServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/files/upload":
			_, _ = io.WriteString(w, `{"file":{"file_id":123}}`)
		case "/voice_clone":
			_, _ = fmt.Fprintf(w, `{"demo_audio":"http://%s/demo.mp3"}`, r.Host)
		case "/demo.mp3":
			_, _ = w.Write([]byte{1, 2, 3})
		default:
			http.NotFound(w, r)
		}
	}))
}

// previewFile 写入临时示例字节并返回清理函数，测试服务不校验音频内容。
func previewFile() (string, func()) {
	dir, err := os.MkdirTemp("", "minimax-")
	if err != nil {
		panic(err)
	}
	path := filepath.Join(dir, "sample.wav")
	if err := os.WriteFile(path, []byte{1, 2}, 0600); err != nil {
		os.RemoveAll(dir)
		panic(err)
	}
	return path, func() { os.RemoveAll(dir) }
}

// 保留业务前缀，随机生成独立的复刻 ID。
func ExampleNewVoiceID() {
	id, err := minimax.NewVoiceID("Narrator")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.HasPrefix(id, "Narrator_"), len(id) <= 256)
	// Output: true true
}

// 在本地预检 ID，无需上传样本。
func ExampleNewCloner() {
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo", Options: voice.Options{"voice_id": "Narrator01"}})
	if err != nil {
		panic(err)
	}
	p, err := c.BuildPayload(123, "欢迎")
	if err != nil {
		panic(err)
	}
	fmt.Println(p["voice_id"])
	// Output: Narrator01
}

// 绑定本地文件路径。只注册角色不会读取或发送文件。
func ExampleNewCloned() {
	t, err := minimax.NewCloned(voice.Config{APIKey: "demo"}, voice.Sample{Path: "授权样本.mp3"})
	if err != nil {
		panic(err)
	}
	c := voice.New语音管理器()
	if err := c.E添加角色("试听", t); err != nil {
		panic(err)
	}
	fmt.Println(c.E取角色列表())
	// Output: [试听]
}

// 使用两份已上传录音的编号预览复刻参数。
func ExampleCloner_BuildPayload() {
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo"})
	if err != nil {
		panic(err)
	}
	p, err := c.BuildPayload(123, "欢迎", voice.Options{
		"voice_id":     "Narrator02",
		"clone_prompt": minimax.ClonePrompt{Audio: 456, Text: "示例原文"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(p["file_id"], p["voice_id"], p["model"])
	// Output: 123 Narrator02 speech-2.8-hd
}

// 使用本地服务取得一份提示录音的编号。
func ExampleCloner_Upload() {
	s := previewServer()
	defer s.Close()
	path, clean := previewFile()
	defer clean()
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	id, err := c.Upload(context.Background(), path, minimax.PromptAudio)
	if err != nil {
		panic(err)
	}
	fmt.Println(id)
	// Output: 123
}

// 用本地服务模拟根据已有文件 ID 复刻，调用者保留返回的音色 ID。
func ExampleCloner_Clone() {
	s := previewServer()
	defer s.Close()
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	r, err := c.Clone(context.Background(), 123, "你好", voice.Options{"voice_id": "Narrator03"})
	if err != nil {
		panic(err)
	}
	fmt.Println(r.VoiceID, r.DemoAudioURL != "")
	// Output: Narrator03 true
}

// 通过回环服务上传并创建音色，无须下载试听文件。
func ExampleCloner_CloneFromFile() {
	s := previewServer()
	defer s.Close()
	path, clean := previewFile()
	defer clean()
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo", BaseURL: s.URL})
	if err != nil {
		panic(err)
	}
	r, err := c.CloneFromFile(context.Background(), path, "你好", voice.Options{"voice_id": "Narrator04"})
	if err != nil {
		panic(err)
	}
	fmt.Println(r.VoiceID, r.FileID)
	// Output: Narrator04 123
}

// 通过本地服务依次上传、复刻并接收试听音频。
func ExampleCloner_Speak() {
	s := previewServer()
	defer s.Close()
	path, clean := previewFile()
	defer clean()
	c, err := minimax.NewCloned(voice.Config{APIKey: "demo", BaseURL: s.URL}, voice.Sample{Path: path})
	if err != nil {
		panic(err)
	}
	r, err := c.Speak(context.Background(), "你好")
	if err != nil {
		panic(err)
	}
	fmt.Println(r.Metadata["endpoint"], len(r.Audio))
	// Output: voice_clone 3
}
