package speech_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/speech"
)

// silentFrames 构造四帧静音样本，每帧 1152 个采样点，采样率 44100 Hz。
func silentFrames() []byte {
	frame := make([]byte, 417)
	copy(frame, []byte{0xff, 0xfb, 0x90, 0x00})
	return bytes.Repeat(frame, 4)
}

// 创建实例并检查默认音色。
func ExampleNewETTS() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	voice := speech.NewETTS(dir)
	fmt.Println(voice.E当前音色)
	// Output:
	// zh-CN-XiaoxiaoNeural
}

// 重新初始化客户端时保留输出目录和已选音色。
func ExampleETTS_E创建() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	voice := speech.NewETTS(dir)
	previous := voice.TTS
	if err = voice.E创建(); err != nil {
		panic(err)
	}
	fmt.Println(voice.TTS != previous)
	// Output:
	// true
}

// 按显示名称选择音色。
func ExampleETTS_E设置音色() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	voice := speech.NewETTS(dir)
	voice.E设置音色("晓伊(女)")
	fmt.Println(voice.E当前音色)
	// Output:
	// zh-CN-XiaoyiNeural
}

// 读取四帧本地静音样本，单位为毫秒。
func ExampleE取MP3时间() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "sample.mp3")
	if err = os.WriteFile(file, silentFrames(), 0600); err != nil {
		panic(err)
	}
	ms, err := speech.E取MP3时间(file)
	if err != nil {
		panic(err)
	}
	fmt.Println(ms)
	// Output:
	// 104
}
