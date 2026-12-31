package speech_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/speech"
)

// Benchmark归档语音 在同一台机器重复打开静音文件，分别记录短句、短通知和长录音。
func Benchmark归档语音(b *testing.B) {
	dir := b.TempDir()
	b.Run("选音色", func(b *testing.B) {
		for b.Loop() {
			client := speech.NewETTS(dir)
			client.E设置音色("晓伊(女)")
			if client.E当前音色 != "zh-CN-XiaoyiNeural" {
				b.Fatal("音色不匹配")
			}
		}
	})
	for _, tc := range []struct {
		name   string
		frames int
	}{{"四帧", 4}, {"叫号", 48}, {"通知", 384}, {"长文", 6144}, {"录音", 24576}} {
		b.Run(tc.name, func(b *testing.B) {
			path := filepath.Join(dir, tc.name+".mp3")
			raw := bytes.Repeat(silentFrames(), tc.frames/4)
			if e := os.WriteFile(path, raw, 0600); e != nil {
				b.Fatal(e)
			}
			want := int(int64(tc.frames) * 1152 * 1000 / 44100)
			for b.Loop() {
				if got, e := speech.E取MP3时间(path); e != nil || got != want {
					b.Fatalf("%d 帧得到 %d ms，错误 %v", tc.frames, got, e)
				}
			}
		})
	}
}
