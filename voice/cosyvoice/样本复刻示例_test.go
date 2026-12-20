package cosyvoice_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
)

// 在本地模拟上传和文件信息查询。真实服务只应使用有授权的录音。
func ExampleCloner_Upload() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			fmt.Fprint(w, `{"data":{"uploaded_files":[{"file_id":"local","name":"sample.wav"}]}}`)
			return
		}
		fmt.Fprint(w, `{"data":{"url":"https://example.com/sample.wav"}}`)
	}))
	defer s.Close()
	dir, err := os.MkdirTemp("", "sample")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "sample.wav")
	if err = os.WriteFile(path, []byte("local"), 0600); err != nil {
		fmt.Println(err)
		return
	}
	c, _ := cosyvoice.NewCloner(voice.Config{BaseURL: s.URL, APIKey: "demo"})
	file, err := c.Upload(context.Background(), path, "")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(file.Name, file.FileID)
	// Output: sample.wav local
}

// 已知音色编号时直接绑定，在本地核对合成参数。
func ExampleCloner_TTS() {
	c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "demo"})
	engine, err := c.TTS(cosyvoice.CloneResult{VoiceID: "demo"})
	if err != nil {
		fmt.Println(err)
		return
	}
	p, err := engine.BuildPayload("你好")
	fmt.Println(p["voice"], p["model"], err)
	// Output: demo cosyvoice-v3.5-flash <nil>
}

// 按固定前缀找到本地模拟的同一份录音，复用已有音色。
func ExampleCloner_GetOrCreate() {
	c, stop := localCloner()
	defer stop()
	result, err := c.GetOrCreate(context.Background(), cosyvoice.CloneRequest{
		AudioURL: "https://example.com/sample.wav",
		Options:  cosyvoice.CloneOptions{Prefix: "demo"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.VoiceID, result.Reused)
	// Output: demo true
}

// 复用本地模拟服务中的音色，等待就绪后注册为默认角色。
func ExampleNewCloned() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"output":{"voice_id":"demo","status":"OK","voice_list":[{"voice_id":"demo","status":"OK"}]}}`)
	}))
	defer s.Close()
	cfg := voice.Config{BaseURL: s.URL, APIKey: "demo"}
	req := cosyvoice.CloneRequest{AudioURL: "https://example.com/sample.wav", Options: cosyvoice.CloneOptions{Prefix: "demo"}}
	tts, result, err := cosyvoice.NewCloned(context.Background(), cfg, req)
	if err != nil {
		fmt.Println(err)
		return
	}
	c := voice.New语音管理器()
	if err = c.E添加角色("旁白", tts); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(c.E取默认角色(), result.Status, result.Reused)
	// Output: 旁白 OK true
}
