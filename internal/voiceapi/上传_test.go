package voiceapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
)

// TestForm 检查中文文件名、原始字节、表单用途及大小上限。
func TestForm(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "授权录音.wav")
	raw := []byte{0, 1, 2}
	testcheck.NoError(t, os.WriteFile(path, raw, 0600))
	var copyOfAudio bytes.Buffer
	b, h, err := Form(path, "voice_clone", 3, &copyOfAudio)
	testcheck.Requiref(t, bytes.Equal(copyOfAudio.Bytes(), raw), "收集到的文件内容不同")
	if _, _, e := Form(path, "voice_clone", 3, nil); !errors.Is(e, voice.ErrConfig) {
		t.Fatal(e)
	}
	testcheck.NoError(t, err)
	r, err := http.NewRequest(http.MethodPost, "https://example.org", b)
	testcheck.NoError(t, err)
	r.Header = h
	f, part, err := r.FormFile("file")
	testcheck.NoError(t, err)
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil || !bytes.Equal(raw, data) || part.Filename != "授权录音.wav" || r.FormValue("purpose") != "voice_clone" {
		t.Fatal(part, err)
	}
	for _, p := range []string{path, dir, path + "\n"} {
		if _, _, err := Form(p, "voice_clone", 2); !errors.Is(err, voice.ErrConfig) {
			t.Error(p, err)
		}
	}
	if _, _, err := Form(path+".missing", "voice_clone", 3); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

// 上传前在本地拒绝文件名中的换行。
func ExampleForm() {
	_, _, err := Form("name\r\n.wav", "voice_clone", 100)
	fmt.Println(errors.Is(err, voice.ErrConfig))
	// Output: true
}
