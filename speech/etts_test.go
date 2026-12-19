package speech

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longbai/edgetts"
)

// localVoice 为合成调用提供内存音频，避免初始化网络连接。
type localVoice struct {
	edgetts.TTS
	input string
}

// GetAudio 记录传给服务端的合成文本，返回本地的 MP3 静音帧。
func (v *localVoice) GetAudio(ssml, format string) ([]byte, error) {
	v.input = ssml
	frame := make([]byte, 417)
	copy(frame, []byte{0xff, 0xfb, 0x90, 0x00})
	return bytes.Repeat(frame, 4), nil
}

// offlineVoice 仅替换 SDK 的取音频步骤，保留实际的文本组织和文件写入。
func offlineVoice(v *localVoice) func() {
	original := textToMP3
	textToMP3 = func(_ edgetts.TTS, text, lang, path string) error { return original(v, text, lang, path) }
	return func() { textToMP3 = original }
}

// 用包内的本地静音样本替代语音服务，核对输出路径和时长。
func ExampleETTS_E文本转语音() {
	dir, err := os.MkdirTemp("", "voice-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	restore := offlineVoice(&localVoice{})
	defer restore()
	voice := NewETTS(dir)
	file, err := voice.E文本转语音("你好")
	if err != nil {
		panic(err)
	}
	ms, err := E取MP3时间(file)
	if err != nil {
		panic(err)
	}
	fmt.Println(filepath.Ext(file), ms)
	// Output:
	// .mp3 104
}

// TestETTS_E文本转语音 核对文本、当前音色、文件目录和合成失败的错误传递。
func TestETTS_E文本转语音(t *testing.T) {
	local := &localVoice{}
	defer offlineVoice(local)()
	dir := t.TempDir()
	voice := NewETTS(dir)
	file, err := voice.E文本转语音("春天")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(file) != dir || filepath.Ext(file) != ".mp3" || !strings.Contains(local.input, "春天") || !strings.Contains(local.input, voice.E当前音色) {
		t.Fatal("音色、文本或输出路径与输入不一致")
	}
	if ms, err := E取MP3时间(file); err != nil || ms != 104 {
		t.Errorf("生成文件时长 %d，错误 %v", ms, err)
	}
	failed := errors.New("合成失败")
	textToMP3 = func(edgetts.TTS, string, string, string) error { return failed }
	if p, err := voice.E文本转语音("测试"); !errors.Is(err, failed) || p != "" {
		t.Errorf("失败返回 %q，错误 %v", p, err)
	}
}
