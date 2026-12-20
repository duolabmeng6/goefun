package minimax_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v3/voice"
	"github.com/duolabmeng6/goefun/v3/voice/minimax"
)

// TestNewVoiceID 确保非法字符和超长前缀不会挤掉随机后缀。
func TestNewVoiceID(t *testing.T) {
	ids := map[string]bool{}
	pattern := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{6,254}[A-Za-z0-9]$`)
	for _, prefix := range []string{"", "9_test", "中文", "Voice_--", strings.Repeat("A", 300)} {
		for i := 0; i < 50; i++ {
			id, err := minimax.NewVoiceID(prefix)
			if err != nil || ids[id] || !pattern.MatchString(id) || prefix == "" && !strings.HasPrefix(id, "VoiceHubClone_") {
				t.Fatalf("ID %q，错误 %v", id, err)
			}
			ids[id] = true
		}
	}
}

// TestCloner_BuildPayload 检查精确的长数字文件编号、边界、开关和提示。
func TestCloner_BuildPayload(t *testing.T) {
	c, err := minimax.NewCloner(voice.Config{APIKey: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	const id int64 = 9012345678901234567
	p, err := c.BuildPayload(id, strings.Repeat("汉", 1000), voice.Options{"voice_id": "VoiceHubClone001", "clone_prompt": minimax.ClonePrompt{Audio: id, Text: "示例"}, "need_volume_normalization": true, "continuous_sound": true, "aigc_watermark": true})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(p)
	if err != nil || bytes.Count(b, []byte("9012345678901234567")) != 2 || p["continuous_sound"] != true || p["aigc_watermark"] != true || p["need_volume_normalization"] != true || p["need_noise_reduction"] != false {
		t.Fatal(string(b), err)
	}
	for _, bad := range []any{nil, " ", 0, 3.3, int64(-1), uint64(0), json.Number("3e2")} {
		if _, err := c.BuildPayload(bad, "文本"); !errors.Is(err, voice.ErrConfig) {
			t.Error(bad, err)
		}
	}
	if _, err := c.BuildPayload(uint64(1), "你好", voice.Options{"clone_prompt": map[string]any{"prompt_audio": "ok", "prompt_text": "文本"}}); err != nil {
		t.Fatal(err)
	}
	for _, v := range []voice.Options{{"voice_id": "bad_"}, {"voice_id": "8badnumber"}, {"voice_id": strings.Repeat("z", 257)}, {"model": " "}, {"prompt_sample": "local.mp3"}, {"clone_prompt": map[string]any{"prompt_text": "空"}}, {"unknown": 1}} {
		if _, err := c.BuildPayload(1, "测试", v); !errors.Is(err, voice.ErrConfig) {
			t.Error(v, err)
		}
	}
}

// TestCloner_试听 复现双音频上传、创建试听、下载和已上传文件再次使用，拒绝额外合成请求。
func TestCloner_试听(t *testing.T) {
	t.Setenv("MINIMAX_KEY", "synthesis-only")
	t.Setenv("MINIMAX_KEY2", "clone-only")
	ctx := context.Background()
	dir := t.TempDir()
	files := map[string]string{"voice_clone": "授权样本.wav", "prompt_audio": "提示.m4a"}
	for purpose, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(purpose), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var uploads, clones, downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/试听.mp3" {
			if r.Header.Get("Authorization") != "" || r.Method != "GET" {
				t.Error("试听下载泄漏认证")
			}
			downloads.Add(1)
			_, _ = w.Write([]byte("demo-audio"))
			return
		}
		if r.Header.Get("Authorization") != "Bearer clone-only" || r.Method != "POST" {
			t.Error("未使用复刻密钥")
		}
		switch r.URL.Path {
		case "/v1/files/upload":
			f, h, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			content, err := io.ReadAll(f)
			purpose := r.FormValue("purpose")
			if err != nil || h.Filename != files[purpose] || string(content) != purpose {
				t.Error("表单不符", err)
			}
			uploads.Add(1)
			if purpose == minimax.CloneAudio {
				_, _ = io.WriteString(w, `{"file":{"file_id":9012345678901234567},"base_resp":{"status_code":0}}`)
			} else {
				_, _ = io.WriteString(w, `{"file":{"file_id":"prompt-1"}}`)
			}
		case "/v1/voice_clone":
			clones.Add(1)
			d := json.NewDecoder(r.Body)
			d.UseNumber()
			var p map[string]any
			if err := d.Decode(&p); err != nil {
				t.Error(err)
				return
			}
			if p["text"] != "测试" || p["file_id"] != json.Number("9012345678901234567") {
				t.Error("文件 ID 精度或文本不符", p)
			}
			if p["voice_id"] == "VoiceHubClone01" {
				prompt, ok := p["clone_prompt"].(map[string]any)
				if !ok || prompt["prompt_audio"] != "prompt-1" || prompt["prompt_text"] != "提示" || p["need_noise_reduction"] != true || p["language_boost"] != "Chinese" {
					t.Error(p)
				}
			}
			_, _ = fmt.Fprintf(w, `{"data":{"preview_audio":"http://%s/试听.mp3"},"base_resp":{"status_code":0}}`, r.Host)
		default:
			t.Errorf("不应请求 %s", r.URL.Path)
		}
	}))
	defer server.Close()
	path := filepath.Join(dir, "授权样本.wav")
	cfg := voice.Config{BaseURL: server.URL + "/v1"}
	c, err := minimax.NewCloner(cfg)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.CloneFromFile(ctx, path, "测试", voice.Options{"voice_id": "VoiceHubClone01", "prompt_sample": filepath.Join(dir, "提示.m4a"), "prompt_text": "提示", "need_noise_reduction": true, "language_boost": "Chinese"})
	if err != nil || res.VoiceID != "VoiceHubClone01" || res.DemoAudioURL != server.URL+"/试听.mp3" || res.FileID != json.Number("9012345678901234567") || downloads.Load() != 0 {
		t.Fatal(res, err)
	}
	id, err := c.Upload(ctx, path, minimax.CloneAudio)
	if err != nil {
		t.Fatal(err)
	}
	res, err = c.Clone(ctx, id, "测试")
	if err != nil || !strings.HasPrefix(res.VoiceID, "VoiceHubClone_") {
		t.Fatal(res, err)
	}
	tts, err := minimax.NewCloned(cfg, voice.Sample{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	s, err := tts.Speak(ctx, "测试")
	if err != nil || string(s.Audio) != "demo-audio" || s.Metadata["endpoint"] != "voice_clone" || s.Metadata["file_id"] != id {
		t.Fatal(s, err)
	}
	if uploads.Load() != 4 || clones.Load() != 3 || downloads.Load() != 1 {
		t.Fatal(uploads.Load(), clones.Load(), downloads.Load())
	}
}

// TestCloner_拒绝无效上传 所有本地参数验证必须在任何上传之前完成。
func TestCloner_拒绝无效上传(t *testing.T) {
	t.Setenv("MINIMAX_KEY2", "")
	if _, err := minimax.NewCloner(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	var called atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called.Store(true) }))
	defer s.Close()
	c, err := minimax.NewCloner(voice.Config{APIKey: "test", BaseURL: s.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "x.wav")
	if err := os.WriteFile(file, []byte{1}, 0600); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{" ", strings.Repeat("字", 1001)} {
		if _, err := c.CloneFromFile(ctx, file, text); !errors.Is(err, voice.ErrConfig) {
			t.Error(err)
		}
	}
	for _, opts := range []voice.Options{{"prompt_sample": file}, {"voice_id": "bad_"}, {"prompt_sample": file + ".missing.mp3", "prompt_text": "有效文本"}} {
		if _, err := c.CloneFromFile(ctx, file, "试听", opts); err == nil {
			t.Error(opts)
		}
	}
	if _, err := c.Upload(ctx, file, "invalid"); !errors.Is(err, voice.ErrConfig) {
		t.Error(err)
	}
	if _, err := c.Speak(ctx, "测试"); !errors.Is(err, voice.ErrConfig) {
		t.Error(err)
	}
	if err := os.Truncate(file, (20<<20)+1); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Upload(ctx, file, minimax.CloneAudio); !errors.Is(err, voice.ErrConfig) {
		t.Error(err)
	}
	if called.Load() {
		t.Fatal("无效参数不应上传")
	}
}

// TestCloner_解析错误 验证业务错误、缺少 ID、非法 JSON 和缺少试听链接。
func TestCloner_解析错误(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.mp3")
	if err := os.WriteFile(path, []byte{1}, 0600); err != nil {
		t.Fatal(err)
	}
	for _, response := range []string{`{"base_resp":{"status_code":2013}}`, "null", "not-json", `{}`, `{"file":{"file_id":12}}`, `{"file":{"file_id":1},"demo_audio":"file:///dev/null"}`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, response) }))
		c, err := minimax.NewCloned(voice.Config{APIKey: "demo", BaseURL: s.URL}, voice.Sample{Path: path})
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Speak(context.Background(), "测试")
		s.Close()
		if !errors.Is(err, voice.ErrProvider) {
			t.Errorf("%s %v", response, err)
		}
	}
}
