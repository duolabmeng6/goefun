package ws_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"strings"

	"github.com/duolabmeng6/goefun/v3/voice"
	"github.com/duolabmeng6/goefun/v3/voice/cosyvoice/ws"
	"golang.org/x/net/websocket"
)

// demoConfig 模拟启动与结束确认，使用一个本地 PCM 采样点代替远程合成。
func demoConfig() (voice.Config, func()) {
	s := httptest.NewServer(websocket.Handler(func(c *websocket.Conn) {
		var start struct{ Header map[string]string }
		if websocket.JSON.Receive(c, &start) != nil {
			return
		}
		reply := func(kind string) {
			_ = websocket.JSON.Send(c, map[string]any{"header": map[string]string{
				"event": kind, "task_id": start.Header["task_id"],
			}})
		}
		reply("task-started")
		for i := 0; i < 2; i++ {
			var msg string
			if websocket.Message.Receive(c, &msg) != nil {
				return
			}
		}
		_ = websocket.Message.Send(c, []byte{1, 0})
		reply("task-finished")
	}))
	return voice.Config{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http"), APIKey: "demo", Options: voice.Options{"format": "pcm"}}, s.Close
}

// 选择 Opus 编码，构造时不会连接云端。
func ExampleNew() {
	tts, err := ws.New(voice.Config{APIKey: "demo", Options: voice.Options{"format": "opus"}})
	fmt.Println(tts != nil, err)
	// Output: true <nil>
}

// 从本地 WebSocket 服务获取一次合成的音频。
func ExampleTTS_Speak() {
	cfg, closeDemo := demoConfig()
	defer closeDemo()
	tts, _ := ws.New(cfg)
	speech, err := tts.Speak(context.Background(), "你好")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(speech.Text, speech.Audio)
	// Output: 你好 [1 0]
}

// 将本地模拟的二进制帧写到缓冲区。
func ExampleTTS_Stream() {
	cfg, closeDemo := demoConfig()
	defer closeDemo()
	tts, _ := ws.New(cfg)
	var dst bytes.Buffer
	err := tts.Stream(context.Background(), "你好", &dst)
	fmt.Println(dst.Bytes(), err)
	// Output: [1 0] <nil>
}
