package cosyvoice_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
)

// fixture 写入仅用于本地请求测试的字节。
func fixture(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "录音.wav")
	testcheck.NoError(t, os.WriteFile(p, []byte("demo wave"), 0600))
	return p
}

// TestNewCloned 按原始文件查找、上传、创建、等待、合成和保存。远程文件名只用于元数据。
func TestNewCloned(t *testing.T) {
	path := fixture(t)
	var requests atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step := requests.Add(1)
		testcheck.Checkf(t, r.URL.Path == "/audio" || r.Header.Get("Authorization") == "Bearer test", "缺少鉴权")
		switch r.URL.Path {
		case "/files":
			if step != 2 || r.Method != "POST" {
				t.Error(step, r.Method)
			}
			f, h, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			data, err := io.ReadAll(f)
			if err != nil || string(data) != "demo wave" || h.Filename != "录音.wav" || r.FormValue("purpose") != "fine-tune" {
				t.Error(h, err)
			}
			fmt.Fprint(w, `{"data":{"uploaded_files":[{"file_id":"file-1","name":"录音.wav"}],"failed_uploads":[]}}`)
		case "/files/file-1":
			if step != 3 || r.Method != "GET" {
				t.Error(step, r.Method)
			}
			fmt.Fprint(w, `{"data":{"file_id":"file-1","url":"https://example.com/sample.wav"}}`)
		case "/services/audio/tts/customization":
			var p struct{ Input map[string]any }
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				t.Error(err)
			}
			in := p.Input
			switch in["action"] {
			case "list_voice":
				if step != 1 || in["prefix"] != "vhd1b07a2e" || in["page_size"] != 1000.0 {
					t.Error(step, in)
				}
				// 该时刻本地录音已读取，改动源文件不应改变本次上传。
				if err := os.WriteFile(path, []byte("different"), 0600); err != nil {
					t.Error(err)
				}
				fmt.Fprint(w, `{"output":{"voice_list":[]}}`)
			case "create_voice":
				if step != 4 || in["prefix"] != "vhd1b07a2e" || in["url"] != sampleURL || in["enable_preprocess"] != false || in["max_prompt_audio_length"] != 10.0 {
					t.Error(step, in)
				}
				fmt.Fprint(w, `{"request_id":"new","output":{"voice_id":"mine"}}`)
			case "query_voice":
				if step != 5 || in["voice_id"] != "mine" {
					t.Error(step, in)
				}
				fmt.Fprint(w, `{"output":{"status":"OK"}}`)
			default:
				t.Error(in)
			}
		case "/services/audio/tts/SpeechSynthesizer":
			var p struct {
				Model string
				Input map[string]any
			}
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				t.Error(err)
			}
			if step != 6 || p.Model != cosyvoice.CloneModel || p.Input["voice"] != "mine" || p.Input["rate"] != 1.25 || p.Input["text"] != "你好" {
				t.Error(step, p)
			}
			fmt.Fprintf(w, `{"output":{"audio":{"url":"http://%s/audio"}}}`, r.Host)
		case "/audio":
			if step != 7 || r.Header.Get("Authorization") != "" {
				t.Error(step)
			}
			fmt.Fprint(w, "audio")
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer s.Close()
	ctx := context.Background()
	skip := false
	cfg := voice.Config{BaseURL: s.URL, APIKey: "test", Options: voice.Options{"speech_rate": 1.25}}
	req := cosyvoice.CloneRequest{FilePath: path, Options: cosyvoice.CloneOptions{EnablePreprocess: &skip, MaxPromptAudioLength: 10}}
	engine, res, err := cosyvoice.NewCloned(ctx, cfg, req)
	if err != nil || res.VoiceID != "mine" || res.RequestID != "new" || res.Status != "OK" || res.Reused || res.Prefix != "vhd1b07a2e" || res.AudioURL != sampleURL {
		t.Fatal(res, err)
	}
	res.VoiceID = "changed"
	cfg.Options["speech_rate"] = 1.5
	c := voice.New语音管理器()
	if err = c.E添加角色("旁白", engine); err != nil {
		t.Fatal(err)
	}
	audio, err := c.E合成(ctx, "你好")
	if err != nil || string(audio.Audio) != "audio" || requests.Load() != 7 {
		t.Fatal(audio, err)
	}
	result, ok := audio.Metadata["voice_result"].(cosyvoice.CloneResult)
	if !ok || result.VoiceID != "mine" || result.Status != "OK" {
		t.Fatal(result)
	}
	out := filepath.Join(t.TempDir(), "结果.mp3")
	if err = audio.E保存(out); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != "audio" {
		t.Fatal(err)
	}
}

// TestCloner_Upload 检查文件信息、错误回显防护以及损坏响应。
func TestCloner_Upload(t *testing.T) {
	path := fixture(t)
	const uploaded = `{"request_id":"posted","data":{"uploaded_files":[{"file_id":"file-1","name":"录音.wav"}]}}`
	const file = `{"request_id":"read","data":{"file_id":"file-1","name":"name","size":9,"md5":"abc","url":"https://example.com/sample.wav"}}`
	for _, tc := range []struct {
		post, get string
		ok        bool
	}{
		{uploaded, file, true}, {`{}`, file, false}, {`{"data":{"uploaded_files":[{"file_id":"..","name":"x"}]}}`, file, false},
		{uploaded, `{"data":{"url":"secret"}}`, false}, {uploaded, `{"data":{"file_id":"other","url":"https://example.com"}}`, false},
		{uploaded, `{"code":"BadFile","message":"secret"}`, false}, {`{"code":"BadFile","message":"secret"}`, file, false},
		{strings.Replace(uploaded, "posted", "", 1), file, true},
	} {
		tc := tc
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/files":
				testcheck.Checkf(t, r.FormValue("purpose") == "custom", "用途丢失")
				fmt.Fprint(w, tc.post)
			case "/files/file-1":
				fmt.Fprint(w, tc.get)
			default:
				t.Error("无效地址")
			}
		}))
		c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "test", BaseURL: s.URL})
		f, err := c.Upload(context.Background(), path, "custom")
		s.Close()
		if tc.ok {
			if err != nil || f.Name != "录音.wav" || f.FileID != "file-1" || f.URL != sampleURL || f.Size != 9 || f.MD5 != "abc" || f.RequestID == "" {
				t.Fatal(f, err)
			}
		} else if !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
	c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "test", BaseURL: "http://localhost:0"})
	if _, err := c.Upload(context.Background(), path, " "); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if _, err := c.Upload(context.Background(), path+"x", ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	testcheck.NoError(t, os.Truncate(path, (32<<20)+1))
	if _, err := c.Upload(context.Background(), path, ""); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
}

// TestCloner_GetOrCreate 先查匹配条件，跳过其他模型、其他音频和失败记录，命中不重复提交。
func TestCloner_GetOrCreate(t *testing.T) {
	c := manager(t, func(in map[string]any) string {
		if in["action"] != "list_voice" {
			t.Error(in)
		}
		return `{"output":{"voice_list":[
   {"voice_id":"wrong","target_model":"another","status":"OK"},
   {"voice_id":"failed","status":"UNDEPLOYED"},
   {"voice_id":"file","status":"OK","resource_link":"https://example.com/old"},
   {"voice_id":"url","status":"DEPLOYING","request_id":"match"}
  ]}}`
	})
	ctx := context.Background()
	res, err := c.GetOrCreate(ctx, cosyvoice.CloneRequest{AudioURL: sampleURL})
	if err != nil || !res.Reused || res.VoiceID != "url" || res.Status != "DEPLOYING" || res.RequestID != "match" || res.AudioURL != sampleURL {
		t.Fatal(res, err)
	}
	res, err = c.GetOrCreate(ctx, cosyvoice.CloneRequest{FilePath: "missing", Options: cosyvoice.CloneOptions{Prefix: "mine"}})
	if err != nil || !res.Reused || res.VoiceID != "file" || res.AudioURL != "https://example.com/old" {
		t.Fatal(res, err)
	}
	for _, invalid := range []cosyvoice.CloneRequest{{}, {FilePath: "file", AudioURL: sampleURL}, {AudioURL: "bad"}, {FilePath: "file", Options: cosyvoice.CloneOptions{Prefix: "X"}}} {
		if _, err = c.GetOrCreate(ctx, invalid); !errors.Is(err, voice.ErrConfig) {
			t.Error(err)
		}
	}
	if _, err = c.GetOrCreate(ctx, cosyvoice.CloneRequest{FilePath: filepath.Join(t.TempDir(), "missing")}); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

// TestReusePages 检查跨页匹配、分页重复和缺失状态时的处理。
func TestReusePages(t *testing.T) {
	first := `{"output":{"voice_list":[` + strings.Repeat(`{"voice_id":"old","status":"FAILED"},`, 999) + `{"voice_id":"last","status":"FAILED"}]}}`
	for _, kind := range []string{"match", "repeat", "broken", "missing"} {
		kind := kind
		c := manager(t, func(in map[string]any) string {
			if in["action"] != "list_voice" {
				t.Error(in)
				return ""
			}
			if kind == "missing" {
				return `{}`
			}
			if kind == "broken" {
				return `{"output":{"voice_list":[{"voice_id":"x"}]}}`
			}
			if in["page_index"] == 0.0 || kind == "repeat" {
				return first
			}
			return `{"output":{"voice_list":[{"voice_id":"right","status":"OK"}]}}`
		})
		r, err := c.GetOrCreate(context.Background(), cosyvoice.CloneRequest{AudioURL: sampleURL})
		if kind == "match" {
			if err != nil || !r.Reused || r.VoiceID != "right" {
				t.Fatal(r, err)
			}
		} else if !errors.Is(err, voice.ErrProvider) {
			t.Fatal(r, err)
		}
	}
}

// TestCloner_TTS 校验已部署音色与模型绑定，返回的合成器保留独立快照。
func TestCloner_TTS(t *testing.T) {
	c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "test", Options: voice.Options{"model": cosyvoice.Model}})
	for _, bad := range []cosyvoice.CloneResult{{}, {VoiceID: "demo", TargetModel: "another"}} {
		if _, err := c.TTS(bad); !errors.Is(err, voice.ErrConfig) {
			t.Fatal(err)
		}
	}
	engine, err := c.TTS(cosyvoice.CloneResult{VoiceID: "mine"})
	testcheck.NoError(t, err)
	p, err := engine.BuildPayload("测试")
	if err != nil || p["voice"] != "mine" || p["model"] != cosyvoice.Model {
		t.Fatal(p, err)
	}
}

// TestCloneRecovery 核对等待失败时保留远程编号，预检失败时不消耗配额，显式跳过等待时不查询。
func TestCloneRecovery(t *testing.T) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		var p struct{ Input map[string]any }
		_ = json.NewDecoder(r.Body).Decode(&p)
		switch p.Input["action"] {
		case "list_voice":
			fmt.Fprint(w, `{"output":{"voice_list":[]}}`)
		case "create_voice":
			fmt.Fprint(w, `{"output":{"voice_id":"new"}}`)
		case "query_voice":
			fmt.Fprint(w, `{"output":{"status":"DEPLOYING"}}`)
		default:
			t.Error(p)
		}
	}))
	defer s.Close()
	ctx := context.Background()
	cfg := voice.Config{BaseURL: s.URL, APIKey: "test"}
	req := cosyvoice.CloneRequest{AudioURL: sampleURL, MaxAttempts: 1, PollInterval: -time.Second}
	if _, _, err := cosyvoice.NewCloned(ctx, cfg, req); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	req.PollInterval = 0
	for _, opt := range []voice.Options{{"format": "opus"}, {"volume": -1}, {"voice": "existing"}} {
		cfg.Options = opt
		if _, _, err := cosyvoice.NewCloned(ctx, cfg, req); !errors.Is(err, voice.ErrConfig) {
			t.Fatal(err)
		}
	}
	testcheck.Requiref(t, n.Load() == 0, "参数错误时发送了请求")
	cfg.Options = nil
	engine, result, err := cosyvoice.NewCloned(ctx, cfg, req)
	if engine != nil || !errors.Is(err, voice.ErrProvider) || result == nil || result.VoiceID != "new" || result.Status != "DEPLOYING" || n.Load() != 3 {
		t.Fatal(engine, result, err)
	}
	req.SkipWait = true
	engine, result, err = cosyvoice.NewCloned(ctx, cfg, req)
	if err != nil || engine == nil || result.VoiceID != "new" || n.Load() != 5 {
		t.Fatal(result, err)
	}
}

// TestCloneFailures 显式前缀未命中才读取本地文件，上传失败、模型错配和空响应不能继续合成。
func TestCloneFailures(t *testing.T) {
	ctx := context.Background()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/files" {
			http.Error(w, "secret", http.StatusForbidden)
			return
		}
		var p struct{ Input map[string]any }
		_ = json.NewDecoder(r.Body).Decode(&p)
		switch p.Input["action"] {
		case "list_voice":
			fmt.Fprint(w, `{"output":{"voice_list":[]}}`)
		case "create_voice":
			fmt.Fprint(w, `{"output":{"voice_id":"created"}}`)
		case "query_voice":
			fmt.Fprint(w, `{"output":{"status":"OK","target_model":"wrong"}}`)
		case "delete_voice":
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer s.Close()
	cfg := voice.Config{BaseURL: s.URL, APIKey: "test"}
	c, _ := cosyvoice.NewCloner(cfg)
	req := cosyvoice.CloneRequest{FilePath: fixture(t), Options: cosyvoice.CloneOptions{Prefix: "sample"}}
	if _, _, err := cosyvoice.NewCloned(ctx, cfg, req); !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "secret") {
		t.Fatal(err)
	}
	req.FilePath += "missing"
	if _, err := c.GetOrCreate(ctx, req); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if _, result, err := cosyvoice.NewCloned(ctx, cfg, cosyvoice.CloneRequest{AudioURL: sampleURL}); !errors.Is(err, voice.ErrProvider) || result.VoiceID != "created" {
		t.Fatal(result, err)
	}
	if _, err := c.Delete(ctx, "demo"); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.List(canceled, "", 0, 0); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
