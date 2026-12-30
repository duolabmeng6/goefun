package voiceapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
)

// dashDemo 用本地服务同时模拟音频下载和事件流。
func dashDemo() (*Client, func()) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/bytes":
			fmt.Fprint(w, "audio")
		case r.URL.Path == "/bad":
			fmt.Fprint(w, `{"code":"InvalidParameter","message":"private"}`)
		case r.Header.Get("X-DashScope-SSE") == "enable":
			fmt.Fprintln(w, `data: {"output":{"audio":{"data":"YWJj"}}}`)
		default:
			fmt.Fprintf(w, `{"request_id":"id","output":{"audio":{"url":"http://%s/bytes"}}}`, r.Host)
		}
	}))
	c, _ := New(voice.Config{BaseURL: s.URL, APIKey: "test"}, Service{})
	return c, s.Close
}

// TestClient_DashSpeech 检查下载结果和服务错误中隐藏的原文。
func TestClient_DashSpeech(t *testing.T) {
	c, closeDemo := dashDemo()
	defer closeDemo()
	ctx := context.Background()
	b, m, err := c.DashSpeech(ctx, "/tts", map[string]any{"model": "demo"})
	if err != nil || string(b) != "audio" || m["request_id"] != "id" {
		t.Fatal(b, m, err)
	}
	if _, _, err = c.DashSpeech(ctx, "/bad", map[string]any{}); !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "private") {
		t.Fatal(err)
	}
	if _, err = parseDash([]byte("bad")); !errors.Is(err, voice.ErrProvider) {
		t.Fatal(err)
	}
}

// TestClient_DashStream 验证空输出被拒绝，原始音频流只写出一次。
func TestClient_DashStream(t *testing.T) {
	c, closeDemo := dashDemo()
	defer closeDemo()
	var b bytes.Buffer
	if err := c.DashStream(context.Background(), "/tts", map[string]any{}, &b); err != nil || b.String() != "abc" {
		t.Fatal(b.String(), err)
	}
	testcheck.RequireErrorIs(t, c.DashStream(context.Background(), "/tts", map[string]any{}, nil), voice.ErrConfig)
}

// TestCosyParameters 验证合成参数映射后不会污染原始参数。
func TestCosyParameters(t *testing.T) {
	p := map[string]any{"text": "欢迎", "synthesis_type": 2, "speech_rate": 1.2, "pitch_rate": 1.1, "additional_params": map[string]any{"foo": true}}
	in := CosyParameters(p)
	if in["type"] != 2 || in["rate"] != 1.2 || in["pitch"] != 1.1 || in["foo"] != true || in["text"] != nil || p["rate"] != nil {
		t.Fatal(in)
	}
}

// 取回同步音频并读取请求编号。
func ExampleClient_DashSpeech() {
	c, closeDemo := dashDemo()
	defer closeDemo()
	b, meta, err := c.DashSpeech(context.Background(), "/tts", map[string]any{"model": "demo"})
	fmt.Println(len(b), meta["request_id"], err)
	// Output: 5 id <nil>
}

// 将解码音频交给写入器。
func ExampleClient_DashStream() {
	c, closeDemo := dashDemo()
	defer closeDemo()
	fmt.Println(c.DashStream(context.Background(), "/tts", map[string]any{"model": "demo"}, io.Discard))
	// Output: <nil>
}

// 查看语速在百炼请求中的字段名。
func ExampleCosyParameters() {
	fmt.Println(CosyParameters(map[string]any{"speech_rate": 1.2})["rate"])
	// Output: 1.2
}
