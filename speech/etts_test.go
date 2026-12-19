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

// Test音色与客户端属性 切换音色和重建客户端后，合成仍应使用当前实例、地区与输出路径。
func Test音色与客户端属性(t *testing.T) {
	old := textToMP3
	defer func() { textToMP3 = old }()
	dir := t.TempDir()
	v := NewETTS(dir)
	for _, name := range []string{"晓晓(女)", "晓伊(女)", "云健(中年男人)", "云希(男孩)", "云夏(女孩)", "云扬(男青年)", "女粤语1", "女粤语2", "男粤语", "小北东北人", "未知"} {
		v.E设置音色(name)
		locale := "zh-CN-"
		if strings.Contains(name, "粤语") {
			locale = "zh-HK-"
		}
		selected := v.E当前音色
		if name == "未知" && selected != "" || name != "未知" && (!strings.HasPrefix(selected, locale) || !strings.HasSuffix(selected, "Neural")) {
			t.Fatalf("%s 得到 %q", name, selected)
		}
		previous := v.TTS
		if err := v.E创建(); err != nil || v.TTS == nil || v.TTS == previous {
			t.Fatalf("没有重建语音客户端，错误 %v", err)
		}
		current := v.TTS
		var file string
		textToMP3 = func(client edgetts.TTS, text, lang, path string) error {
			if client != current || lang != selected || text != name {
				t.Fatalf("当前客户端 %t，文本 %q，音色 %q", client == current, text, lang)
			}
			file = path
			return nil
		}
		path, err := v.E文本转语音(name)
		if err != nil || path != file || filepath.Dir(path) != dir || filepath.Ext(path) != ".mp3" {
			t.Fatalf("%s 输出 %q，错误 %v", name, path, err)
		}
	}
}
