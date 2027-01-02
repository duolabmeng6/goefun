package speech

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longbai/edgetts"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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

// Test逐日录音 变更和移除归档目录后再合成。目录被同名文件占用时不调用服务。
func Test逐日录音(t *testing.T) {
	local := &localVoice{}
	defer offlineVoice(local)()
	base := t.TempDir()
	day := filepath.Join(base, "分店", "十二月", "31")
	v := NewETTS(day)
	testcheck.NoError(t, os.Remove(day))
	for _, path := range []string{day + "/", filepath.Join(base, "元月", "1")} {
		v.E存放目录 = path
		f, err := v.E文本转语音("取货")
		testcheck.Requiref(t, err == nil && filepath.Dir(f) == filepath.Clean(path), "文件 %q，错误 %v", f, err)
		if _, err = os.Stat(f); err != nil {
			t.Fatal(err)
		}
		v.E存放目录 = f
		local.input = ""
		if actual, e := v.E文本转语音("重复"); e == nil || actual != "" || local.input != "" {
			t.Fatal("未阻止无效请求")
		}
	}
}

// Test录音帧数 使用不同版本的静音帧验证采样率、声道、填充字节和头尾标签。匹配的索引不计入时长。
func Test录音帧数(t *testing.T) {
	path := filepath.Join(t.TempDir(), "取货.mp3")
	for _, tc := range []struct {
		header                     [4]byte
		width, hz, samples, offset int
	}{
		{[4]byte{0xff, 0xfb, 0x90, 0}, 417, 44100, 1152, 36},
		{[4]byte{0xff, 0xfb, 0x94, 0xc0}, 384, 48000, 1152, 21},
		{[4]byte{0xff, 0xf3, 0x48, 0}, 144, 16000, 576, 21},
		{[4]byte{0xff, 0xf3, 0x40, 0xc0}, 104, 22050, 576, 13},
		{[4]byte{0xff, 0xe3, 0x48, 0xc0}, 288, 8000, 576, 13},
		{[4]byte{0xff, 0xe3, 0x40, 0}, 208, 11025, 576, 21},
		{[4]byte{0xff, 0xe3, 0x44, 0}, 192, 12000, 576, 21},
	} {
		for _, index := range []string{"", "Info", "Xing"} {
			for _, n := range []int{3, 19, 193} {
				frame := make([]byte, tc.width)
				copy(frame, tc.header[:])
				data := []byte("ID3\x04\x00\x00\x00\x00\x00\x03abc")
				if index != "" {
					pos := len(data) + tc.offset
					data = append(data, frame...)
					copy(data[pos:], index)
					data[pos+7] = 1
					binary.BigEndian.PutUint32(data[pos+8:], uint32(n))
				}
				for i := range n {
					if i%2 == 0 {
						data = append(data, frame...)
						continue
					}
					frame[2] |= 2
					data = append(append(data, frame...), 0)
					frame[2] &^= 2
				}
				trailer := make([]byte, 128)
				copy(trailer, "TAG")
				testcheck.NoError(t, os.WriteFile(path, append(data, trailer...), 0600))
				want := n * tc.samples * 1000 / tc.hz
				if ms, e := E取MP3时间(path); e != nil || ms != want {
					t.Fatalf("%d Hz %s %d 帧得到 %d 毫秒，期望 %d，错误 %v", tc.hz, index, n, ms, want, e)
				}
			}
		}
	}
}

// Test索引与实帧不符 拒绝采纳过期的索引、残缺帧或中途切换采样率的估算。
func Test索引与实帧不符(t *testing.T) {
	frame := make([]byte, 144)
	copy(frame, []byte{0xff, 0xf3, 0x48, 0})
	raw := bytes.Repeat(frame, 4)
	copy(raw[21:], "Info")
	raw[28], raw[32] = 1, 3
	check := func(data []byte, want bool) {
		t.Helper()
		if ms, ok := frameTime(bufio.NewReader(bytes.NewReader(data))); ok != want || ok && ms != 108 {
			t.Fatalf("输入 %d 字节，得到 %d 毫秒，是否采用 %t", len(data), ms, ok)
		}
	}
	check(raw, true)
	check(raw[:len(raw)-1], false)
	check(raw[:len(raw)-len(frame)], false)
	raw[32] = 4
	check(raw, false)
	raw[32] = 3
	raw[len(frame)+2] = 0x44
	check(raw, false)
}
