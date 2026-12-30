package voice_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
)

// TestSample_DataURI 覆盖扩展名、MIME 覆盖、缺失和空文件。
func TestSample_DataURI(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ name, mime, want string }{
		{"录音.MP3", "", "audio/mpeg"}, {"录音.WAV", "", "audio/wav"},
		{"文件.bin", "audio/x-wav", "audio/wav"}, {"样本", "audio/mp3", "audio/mp3"},
	} {
		p := filepath.Join(dir, tc.name)
		testcheck.NoError(t, os.WriteFile(p, []byte("sample"), 0600))
		got, err := (voice.Sample{Path: p, MIMEType: tc.mime}).DataURI()
		if err != nil || got != "data:"+tc.want+";base64,c2FtcGxl" {
			t.Errorf("%v %v", got, err)
		}
	}
	if _, err := (voice.Sample{Path: "x.flac"}).DataURI(); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	bad := voice.Sample{Path: filepath.Join(dir, "empty.wav")}
	if _, err := bad.DataURI(); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	testcheck.NoError(t, os.WriteFile(bad.Path, nil, 0600))
	if _, err := bad.DataURI(); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
}

// 用临时字节验证 WAV 的标记和编码，不上传样本。
func ExampleSample_DataURI() {
	dir, err := os.MkdirTemp("", "sample-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "test.wav")
	if err := os.WriteFile(path, []byte{1, 2}, 0600); err != nil {
		panic(err)
	}
	uri, err := (voice.Sample{Path: path}).DataURI()
	if err != nil {
		panic(err)
	}
	fmt.Println(uri)
	// Output: data:audio/wav;base64,AQI=
}
