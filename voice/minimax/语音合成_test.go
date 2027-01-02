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
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/minimax"
)

// TestVoices 检查全部 ID 的唯一性、顺序、备注、查找和语言筛选。
func TestVoices(t *testing.T) {
	// 在完整清单之前筛选，再用同一组参数复查，结果始终按目录排序。
	filter := []string{"中文 (粤语)", "中文 (普通话)", "中文 (粤语)"}
	mixed := minimax.Voices(filter...)
	all := minimax.Voices()
	if len(all) != 327 || all[0].ID != "male-qn-qingse" || all[0].Note != "中文 (普通话) / 青涩青年音色" || all[326].ID != "hindi_female_1_v2" || all[326].Name != "News Anchor" {
		t.Fatal("音色表不完整")
	}
	testcheck.Requiref(t, slices.Equal(mixed, all[:64]), "混合语种未按原序去重")
	mixed[0].Note = "已试听"
	testcheck.Requiref(t, slices.Equal(minimax.Voices(filter...), all[:64]), "筛选结果污染目录")
	testcheck.Requiref(t, minimax.Voices("中文") == nil, "没有精确匹配时应返回 nil")
	ids := map[string]bool{}
	for _, s := range all {
		v, ok := minimax.LookupVoice(s.ID)
		if !ok || v != s || ids[s.ID] || v.Name == "" {
			t.Error(s, ok)
		}
		ids[s.ID] = true
	}
	if _, ok := minimax.LookupVoice("unknown"); ok {
		t.Error("未知音色不应匹配")
	}
	if len(minimax.Voices("中文 (普通话)")) != 58 || len(minimax.Voices("中文 (粤语)", "中文 (粤语)")) != 6 {
		t.Error("音色分组错误")
	}
	all[0].Name = ""
	if v, ok := minimax.LookupVoice(minimax.MaleQnQingse); !ok || v.Name == "" {
		t.Fatal("返回列表不应改变音色表")
	}
}

// TestTTS_Speak 用真实形状的 HTTP 响应核对系统音色、情绪、MP3 参数、追踪信息和二进制输出。
func TestTTS_Speak(t *testing.T) {
	t.Setenv("MINIMAX_KEY", "local")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/t2a_v2" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer local" {
			t.Error("请求地址或鉴权错误")
		}
		var p, want map[string]any
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		const expected = `{"model":"speech-2.8-hd","text":"你好","stream":false,"voice_setting":{"voice_id":"male-qn-qingse","emotion":"happy","pitch":0,"vol":1,"speed":1,"latex_read":false,"text_normalization":false},"audio_setting":{"sample_rate":32000,"bitrate":128000,"format":"mp3","channel":1,"force_cbr":false},"subtitle_enable":false,"aigc_watermark":false,"output_format":"hex"}`
		if err := json.Unmarshal([]byte(expected), &want); err != nil || !reflect.DeepEqual(p, want) {
			t.Error(p, err)
		}
		_, _ = io.WriteString(w, `{"data":{"audio":"0041Ff","status":2},"extra_info":{"audio_length":100},"trace_id":"trace-1","base_resp":{"status_code":0}}`)
	}))
	defer server.Close()
	tts, err := minimax.New(voice.Config{BaseURL: server.URL + "/v1", Options: voice.Options{"emotion": "happy"}})
	testcheck.NoError(t, err)
	s, err := tts.Speak(context.Background(), "你好")
	if err != nil || !bytes.Equal(s.Audio, []byte{0, 65, 255}) || s.Metadata["provider"] != "MinimaxTTS" || s.Metadata["trace_id"] != "trace-1" || s.Metadata["extra_info"].(map[string]any)["audio_length"] != float64(100) {
		t.Fatal(s, err)
	}
}

// TestTTS_BuildPayload 复查单次覆盖互不影响，显式的零、复杂参数和非流式字段按约定传递。
func TestTTS_BuildPayload(t *testing.T) {
	cfg := voice.Config{APIKey: "test", Options: voice.Options{"pitch": 2, "latex_read": true, "voice_modify": map[string]any{"pitch": 1}}}
	tts, err := minimax.New(cfg)
	testcheck.NoError(t, err)
	p, err := tts.BuildPayload("hello", true, voice.Options{
		"voice": minimax.EnglishGracefulLady, "language_boost": "English", "speed": 1.2, "pitch": 0, "latex_read": false,
		"sample_rate": 16000, "format": "flac", "stream_options": map[string]any{"exclude_aggregated_audio": true},
		"pronunciation_dict": map[string]any{"tone": []string{"a"}}, "timbre_weights": []map[string]any{{"voice_id": "id", "weight": 1}},
	})
	testcheck.NoError(t, err)
	vs := p["voice_setting"].(map[string]any)
	if vs["pitch"] != 0 || vs["speed"] != 1.2 || vs["latex_read"] != false || vs["voice_id"] != "English_Graceful_Lady" || p["output_format"] != nil || p["aigc_watermark"] != nil || p["language_boost"] != "English" || p["timbre_weights"] == nil || p["pronunciation_dict"] == nil || p["stream_options"] == nil {
		t.Fatal(p)
	}
	p["voice_modify"].(map[string]any)["pitch"] = 9
	body, err := tts.BuildPayload("hello", false)
	if err != nil || body["voice_modify"].(map[string]any)["pitch"] != 1.0 || body["voice_setting"].(map[string]any)["pitch"] != 2 {
		t.Fatal(body, err)
	}
}

// TestNew 逐项核对音频参数约束和缺失配置。
func TestNew(t *testing.T) {
	t.Setenv("MINIMAX_KEY", "")
	testcheck.RequireErrorIs(t, testcheck.ErrOf(minimax.New(voice.Config{})), voice.ErrConfig)
	for _, cfg := range []voice.Options{{"temperature": 1}, {"speed": 0.49}, {"speed": 2.1}, {"vol": 0}, {"vol": 11}, {"pitch": -13}, {"pitch": 13}, {"format": "mp4"}, {"sample_rate": 10}, {"bitrate": 1}, {"channel": 0}, {"output_format": "url"}, {"voice": ""}, {"timbre_weights": []any{nil}}, {"timbre_weights": []any{1}}} {
		if _, err := minimax.New(voice.Config{APIKey: "test", Options: cfg}); !errors.Is(err, voice.ErrConfig) {
			t.Error(cfg, err)
		}
	}
	tts, err := minimax.New(voice.Config{APIKey: "test", Options: voice.Options{"format": "wav", "pitch": -12, "vol": 10, "speed": 0.5}})
	testcheck.NoError(t, err)
	testcheck.RequireErrorIs(t, testcheck.ErrOf(tts.BuildPayload("", false)), voice.ErrConfig)
	testcheck.RequireErrorIs(t, tts.Stream(context.Background(), "文本", io.Discard), voice.ErrConfig)
}

// TestTTS_Stream 同时支持独立末片、完整回传和仅有前缀重合的末片。禁用整段回传后重复片也应照常写入。
func TestTTS_Stream(t *testing.T) {
	for _, tc := range []struct {
		last, want string
		exclude    bool
	}{
		{"63", "abc", false}, {"6162", "ab", false}, {"616263", "abc", false}, {"6162", "abab", true}, {"", "ab", false},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var p map[string]any
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p["stream"] != true || p["output_format"] != nil {
				t.Error(p, err)
			}
			_, _ = fmt.Fprintf(w, "data: {\"data\":{\"status\":1,\"audio\":\"61\"}}\n\ndata: {\"data\":{\"status\":1,\"audio\":\"62\"}}\n\ndata: {\"data\":{\"status\":2,\"audio\":%q}}\n\n", tc.last)
		}))
		tts, err := minimax.New(voice.Config{APIKey: "test", BaseURL: server.URL})
		testcheck.NoError(t, err)
		var out bytes.Buffer
		err = tts.Stream(context.Background(), "你好", &out, voice.Options{"stream_options": map[string]any{"exclude_aggregated_audio": tc.exclude}})
		server.Close()
		if err != nil || out.String() != tc.want {
			t.Error(tc, out.String(), err)
		}
	}
}

// TestTTS_服务错误 业务失败不能伪装成成功，错误保留状态码并避免复制响应全文。
func TestTTS_服务错误(t *testing.T) {
	for _, body := range []string{`{"data":{"audio":"AA"},"base_resp":{"status_code":2013,"status_msg":"private"}}`, `{"data":{"audio":"0xx"}}`, `{}`, `invalid`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Accept") == "text/event-stream" {
				_, _ = io.WriteString(w, "data: ")
			}
			_, _ = io.WriteString(w, body)
		}))
		tts := testcheck.Result(minimax.New(voice.Config{APIKey: "test", BaseURL: s.URL})).Must(t)
		_, speakErr := tts.Speak(context.Background(), "文本")
		streamErr := tts.Stream(context.Background(), "文本", io.Discard)
		s.Close()
		for _, err := range []error{speakErr, streamErr} {
			if !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "private") || strings.Contains(body, "2013") && !strings.Contains(err.Error(), "2013") {
				t.Error(err)
			}
		}
	}
}
