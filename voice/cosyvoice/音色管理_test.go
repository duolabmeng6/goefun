package cosyvoice_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
)

const sampleURL = "https://example.com/sample.wav"

// manager 创建只接收百炼音色管理请求的本地服务。
func manager(t *testing.T, respond func(input map[string]any) string) *cosyvoice.Cloner {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/v1/services/audio/tts/customization" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("管理服务请求错误")
		}
		var body struct {
			Model string
			Input map[string]any
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "voice-enrollment" {
			t.Error(body, err)
		}
		_, _ = io.WriteString(w, respond(body.Input))
	}))
	t.Cleanup(s.Close)
	c, err := cosyvoice.NewCloner(voice.Config{BaseURL: s.URL + "/api/v1/services/audio/tts/customization", APIKey: "test"})
	testcheck.NoError(t, err)
	return c
}

// TestNewCloner 验证环境变量、目标模型及不兼容的预设。
func TestNewCloner(t *testing.T) {
	t.Setenv("DASHSCOPE_API_KEY", "")
	if _, err := cosyvoice.NewCloner(voice.Config{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	t.Setenv("DASHSCOPE_API_KEY", "test")
	for _, o := range []voice.Options{{"model": " "}, {"voice": "a"}, {"unknown": true}} {
		if _, err := cosyvoice.NewCloner(voice.Config{Options: o}); !errors.Is(err, voice.ErrConfig) {
			t.Fatal(o, err)
		}
	}
	c, err := cosyvoice.NewCloner(voice.Config{Options: voice.Options{"model": cosyvoice.Model}})
	testcheck.NoError(t, err)
	p, err := c.BuildPayload(sampleURL, cosyvoice.CloneOptions{})
	if err != nil || p["input"].(map[string]any)["target_model"] != cosyvoice.Model {
		t.Fatal(p, err)
	}
}

// TestCloner_BuildPayload 核对默认前缀、可选字段、拷贝语义和非法参数。
func TestCloner_BuildPayload(t *testing.T) {
	c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "test"})
	p, err := c.BuildPayload(sampleURL, cosyvoice.CloneOptions{})
	want := map[string]any{"model": "voice-enrollment", "input": map[string]any{"action": "create_voice", "target_model": "cosyvoice-v3.5-flash", "prefix": "vh9c4c3ddf", "url": sampleURL}}
	if err != nil || !reflect.DeepEqual(p, want) {
		t.Fatal(p, err)
	}
	h := []string{"zh", "en"}
	pre := false
	p, err = c.BuildPayload(sampleURL, cosyvoice.CloneOptions{Prefix: "demo", LanguageHints: h, MaxPromptAudioLength: 12.5, EnablePreprocess: &pre})
	h[0] = "invalid"
	pre = true
	in := p["input"].(map[string]any)
	if err != nil || in["enable_preprocess"] != false || in["max_prompt_audio_length"] != 12.5 || !reflect.DeepEqual(in["language_hints"], []string{"zh", "en"}) {
		t.Fatal(in, err)
	}
	for _, raw := range []string{"file:///private", ":///", "https://u:p@example.com/file", "ftp://demo/", "https://demo/a#b", ""} {
		if _, err := c.BuildPayload(raw, cosyvoice.CloneOptions{}); !errors.Is(err, voice.ErrConfig) {
			t.Error(raw, err)
		}
	}
	for _, o := range []cosyvoice.CloneOptions{{Prefix: "xx-"}, {Prefix: "XXXXXXXX"}, {Prefix: "12345678901"}, {MaxPromptAudioLength: -1}, {MaxPromptAudioLength: math.NaN()}, {LanguageHints: []string{" "}}} {
		if _, err := c.BuildPayload(sampleURL, o); !errors.Is(err, voice.ErrConfig) {
			t.Error(o, err)
		}
	}
}

// TestCloner_Create 验证 URL 创建、请求编号和服务端错误。
func TestCloner_Create(t *testing.T) {
	c := manager(t, func(in map[string]any) string {
		if in["action"] != "create_voice" || in["url"] != sampleURL || in["prefix"] != "myvoice" {
			t.Error(in)
		}
		return `{"output":{"voice_id":"new"},"request_id":"req"}`
	})
	result, err := c.Create(context.Background(), sampleURL, cosyvoice.CloneOptions{Prefix: "myvoice"})
	if err != nil || result.VoiceID != "new" || result.Reused || result.RequestID != "req" || result.TargetModel != cosyvoice.CloneModel || result.AudioURL != sampleURL || result.Prefix != "myvoice" {
		t.Fatal(result, err)
	}
	if _, err = c.Create(context.Background(), "", cosyvoice.CloneOptions{}); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"code":"BadFile","message":"private"}`, `{"output":{}}`, `{"output":{"voice_id":1}}`, "invalid"} {
		raw := raw
		bad := manager(t, func(map[string]any) string { return raw })
		if _, err := bad.Create(context.Background(), sampleURL, cosyvoice.CloneOptions{}); !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "private") {
			t.Error(err)
		}
	}
}

// TestCloner_List 核对列表、空清单和错误响应的区别，避免误创建远程音色。
func TestCloner_List(t *testing.T) {
	c := manager(t, func(in map[string]any) string {
		if in["action"] != "list_voice" {
			t.Error(in)
		}
		switch in["prefix"] {
		case nil:
			if in["page_index"] != 0.0 || in["page_size"] != 10.0 {
				t.Error(in)
			}
			return `{"output":{"voice_list":[]}}`
		case "empty":
			return `{}`
		case "mine":
			if in["page_index"] != 1.0 || in["page_size"] != 1000.0 {
				t.Error(in)
			}
			return `{"output":{"voice_list":[{"voice_id":"1","status":"DEPLOYING","target_model":"a","resource_link":"https://example.com/s"}]}}`
		}
		t.Error(in)
		return ""
	})
	ctx := context.Background()
	a, err := c.List(ctx, "", 0, 0)
	if err != nil || len(a) != 0 {
		t.Fatal(a, err)
	}
	a, err = c.List(ctx, "mine", 1, 1000)
	if err != nil || len(a) != 1 || a[0].Status != "DEPLOYING" || a[0].VoiceID != "1" || a[0].TargetModel != "a" || a[0].ResourceLink != "https://example.com/s" {
		t.Fatal(a, err)
	}
	if _, err = c.List(ctx, "empty", 0, 10); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
	for _, x := range [][2]int{{1, 1001}, {-1, 1}, {0, -1}} {
		if _, err = c.List(ctx, "", x[0], x[1]); !errors.Is(err, voice.ErrConfig) {
			t.Error(err)
		}
	}
}

// TestCloner_Query 检查查询结果省略编号的情况并拒绝其他任务的响应。
func TestCloner_Query(t *testing.T) {
	c := manager(t, func(in map[string]any) string {
		if in["action"] != "query_voice" {
			t.Error(in)
		}
		if in["voice_id"] == "mine" {
			return `{"request_id":"query","output":{"status":"OK","gmt_create":"today"}}`
		}
		return `{"output":{"voice_id":"other","status":"OK"}}`
	})
	ctx := context.Background()
	a, err := c.Query(ctx, "mine")
	if err != nil || a.RequestID != "query" || a.VoiceID != "mine" || a.Created != "today" {
		t.Fatal(a, err)
	}
	if _, err = c.Query(ctx, "invalid"); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
	if _, err = c.Query(ctx, " "); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
}

// TestCloner_Delete 检查只请求一次删除，拒绝缺失编号或确认的情况。
func TestCloner_Delete(t *testing.T) {
	c := manager(t, func(in map[string]any) string {
		if in["action"] != "delete_voice" {
			t.Error(in)
		}
		if in["voice_id"] == "demo" {
			return `{"request_id":"deleted"}`
		}
		return `{}`
	})
	ctx := context.Background()
	id, err := c.Delete(ctx, "demo")
	if err != nil || id != "deleted" {
		t.Fatal(id, err)
	}
	if _, err = c.Delete(ctx, ""); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	if _, err = c.Delete(ctx, "no"); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
}

// TestCloner_Wait 通过状态序列检查立即成功、部署中、失败、重试上限以及取消。
func TestCloner_Wait(t *testing.T) {
	var n atomic.Int32
	c := manager(t, func(in map[string]any) string {
		s := in["voice_id"].(string)
		if s == "ready" {
			if n.Add(1) == 1 {
				s = "DEPLOYING"
			} else {
				s = "OK"
			}
		}
		return fmt.Sprintf(`{"output":{"status":%q}}`, s)
	})
	ctx := context.Background()
	info, err := c.Wait(ctx, "ready", 2, time.Millisecond)
	if err != nil || info.Status != "OK" || n.Load() != 2 {
		t.Fatal(info, err)
	}
	for _, status := range []string{"UNDEPLOYED", "FAILED", "DEPLOYING"} {
		info, err = c.Wait(ctx, status, 1, time.Hour)
		if !errors.Is(err, voice.ErrProvider) || info.Status != status {
			t.Error(info, err)
		}
	}
	if _, err = c.Wait(ctx, "demo", -1, 0); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if _, err = c.Wait(short, "DEPLOYING", 0, 0); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	before, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = c.Wait(before, "demo", 1, 0); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
