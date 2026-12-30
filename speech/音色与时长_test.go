package speech_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/speech"
)

// TestNewETTS 检查输出目录的创建、末尾分隔符与默认音色。
func TestNewETTS(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "voice")
	voice := speech.NewETTS(dir)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("目录创建失败 %v", err)
	}
	if voice.TTS == nil || voice.E存放目录 != dir+"/" || voice.E当前音色 != "zh-CN-XiaoxiaoNeural" {
		t.Fatal("初始语音配置错误")
	}
}

// TestETTS_E创建 替换客户端并保留已选音色和目录。
func TestETTS_E创建(t *testing.T) {
	voice := speech.NewETTS(t.TempDir())
	source, dir, name := voice.TTS, voice.E存放目录, voice.E当前音色
	testcheck.NoError(t, voice.E创建())
	if source == voice.TTS || voice.TTS == nil || voice.E存放目录 != dir || voice.E当前音色 != name {
		t.Fatal("客户端重建错误")
	}
}

// TestETTS_E设置音色 按名称切换，未知名称会清空当前选择。
func TestETTS_E设置音色(t *testing.T) {
	voice := speech.NewETTS(t.TempDir())
	voice.E设置音色("晓伊(女)")
	testcheck.Requiref(t, voice.E当前音色 == "zh-CN-XiaoyiNeural", "选择音色失败")
	voice.E设置音色("unknown")
	testcheck.Checkf(t, voice.E当前音色 == "", "未清空未知音色")
}

// TestE取MP3时间 根据采样点计算时长，并验证无效和缺失文件。
func TestE取MP3时间(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.mp3")
	testcheck.Checkf(t, testcheck.ErrOf(speech.E取MP3时间(file)) != nil, "缺失文件应报错")
	testcheck.NoError(t, os.WriteFile(file, []byte("invalid"), 0600))
	testcheck.Checkf(t, testcheck.ErrOf(speech.E取MP3时间(file)) != nil, "无效文件应报错")
	testcheck.NoError(t, os.WriteFile(file, silentFrames(), 0600))
	if ms, err := speech.E取MP3时间(file); err != nil || ms != 4*1152*1000/44100 {
		t.Errorf("时长 %d 毫秒，错误 %v", ms, err)
	}
}
