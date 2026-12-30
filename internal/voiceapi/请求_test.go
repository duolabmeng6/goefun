package voiceapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
)

// TestNew 覆盖不可用的鉴权、地址、超时和配置快照。
func TestNew(t *testing.T) {
	service := Service{URL: "https://example.org/api", Path: "/speak", Env: "VOICE_TEST_KEY"}
	t.Setenv(service.Env, "")
	for _, cfg := range []voice.Config{
		{}, {APIKey: " "}, {APIKey: "x\n"}, {APIKey: "x", BaseURL: "file:///tmp"}, {APIKey: "x", BaseURL: "http://user:pw@host/"}, {APIKey: "x", BaseURL: "https://a/?key=q"}, {APIKey: "x", Timeout: -1},
		{APIKey: "x", Options: voice.Options{"v": math.NaN()}},
	} {
		if _, err := New(cfg, service); !errors.Is(err, voice.ErrConfig) {
			t.Errorf("无效配置返回 %v", err)
		}
	}
	t.Setenv(service.Env, "local-test")
	h := &http.Client{Timeout: time.Second}
	cfg := voice.Config{HTTPClient: h, BaseURL: "https://example.org/api/speak/", Options: voice.Options{"speed": 1.25}}
	client, err := New(cfg, service)
	testcheck.NoError(t, err)
	if client.Key != "local-test" || client.BaseURL != service.URL || client.HTTP.Timeout != time.Second || h.CheckRedirect != nil {
		t.Fatal("错误的配置或修改了传入客户端")
	}
	cfg.Options["speed"] = 8
	var p struct {
		Speed float64 `json:"speed"`
	}
	if err := client.Apply(&p, voice.Options{"speed": nil}); err != nil || p.Speed != 1.25 {
		t.Fatal(p, err)
	}
	for _, opt := range []voice.Options{{"bad": "x"}, {"speed": math.Inf(1)}, {"speed": false}} {
		if !errors.Is(client.Apply(&p, opt), voice.ErrConfig) {
			t.Fatal(opt)
		}
	}
}

// TestClient_Request 核对请求头、取消、失败响应隔离和敏感请求头不随跳转发送。
func TestClient_Request(t *testing.T) {
	var reached atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testcheck.Checkf(t, r.Header.Get("Api-Key") == "private" && r.Header.Get("Authorization") == "", "请求头错误")
		switch r.URL.Path {
		case "/ok":
			b, _ := io.ReadAll(r.Body)
			if string(b) != "body" || r.Method != "POST" || r.Header.Get("Content-Type") != "application/octet-stream" {
				t.Errorf("请求正文 %q", b)
			}
			_, _ = w.Write([]byte{1, 2, 3})
		case "/redirect":
			http.Redirect(w, r, "/forbidden", http.StatusTemporaryRedirect)
		case "/forbidden":
			reached.Add(1)
		default:
			http.Error(w, "private", http.StatusForbidden)
		}
	}))
	defer s.Close()
	c, err := New(voice.Config{APIKey: "private", BaseURL: s.URL}, Service{KeyHeader: "api-key"})
	testcheck.NoError(t, err)
	ctx := context.Background()
	resp, err := c.Request(ctx, "/ok", strings.NewReader("body"), http.Header{"Content-Type": {"application/octet-stream"}})
	testcheck.NoError(t, err)
	audio, err := Audio(resp)
	if err != nil || !bytes.Equal(audio, []byte{1, 2, 3}) {
		t.Fatal(audio, err)
	}
	result := c.Result("test", "句子", audio, time.Now(), map[string]any{"model": "m"}, nil)
	if result.Metadata["model"] != "m" || result.Metadata["audio_bytes"] != 3 || result.Text != "句子" {
		t.Fatal(result)
	}
	for _, path := range []string{"/redirect", "/error"} {
		if _, err := c.Request(ctx, path, nil, nil); !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "private") {
			t.Fatal(err)
		}
	}
	testcheck.Requiref(t, reached.Load() == 0, "不应跳转")
	if _, err := c.Request(ctx, "", make(chan struct{}), nil); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	timeout, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()
	if _, err := c.Request(timeout, "/ok", nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	aborted, stop := context.WithCancel(ctx)
	stop()
	if _, err := c.Request(aborted, "/ok", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// TestAudio 拒绝空内容、伪装成音频的错误和损坏的响应体。
func TestAudio(t *testing.T) {
	for _, body := range []string{"", "占位", "{\"error\":\"denied\"}", "[1]", "html"} {
		resp := &http.Response{Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
		if body == "html" {
			resp.Header.Set("Content-Type", "text/html")
		}
		if body == "占位" {
			resp.Header.Set("Content-Type", "application/json")
		}
		if _, err := Audio(resp); !errors.Is(err, voice.ErrProvider) {
			t.Fatal(body, err)
		}
	}
	pr, pw := io.Pipe()
	_ = pw.CloseWithError(io.ErrUnexpectedEOF)
	if _, err := Read(&http.Response{Body: pr}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

// 本地准备一个只用于说明配置解析的客户端。
func ExampleNew() {
	c, err := New(voice.Config{APIKey: "demo"}, Service{URL: "https://example.org/api"})
	if err != nil {
		panic(err)
	}
	fmt.Println(c.BaseURL, c.HTTP.Timeout)
	// Output: https://example.org/api 1m0s
}

// 将本次语速覆盖合并到新结构体中。
func ExampleClient_Apply() {
	c, err := New(voice.Config{APIKey: "demo", Options: voice.Options{"speed": 1}}, Service{URL: "https://example.org"})
	if err != nil {
		panic(err)
	}
	var p struct {
		Speed float64 `json:"speed"`
	}
	if err := c.Apply(&p, voice.Options{"speed": 1.2}); err != nil {
		panic(err)
	}
	fmt.Println(p.Speed)
	// Output: 1.2
}

// 用回环服务响应请求，以免示例向外部发送文本。
func ExampleClient_Request() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Method+" "+r.URL.Path)
	}))
	defer s.Close()
	c, err := New(voice.Config{APIKey: "demo"}, Service{URL: s.URL})
	if err != nil {
		panic(err)
	}
	resp, err := c.Request(context.Background(), "/speak", map[string]string{"input": "你好"}, nil)
	if err != nil {
		panic(err)
	}
	b, err := Read(resp)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: POST /speak
}

// 空响应会报告服务错误。
func ExampleRead() {
	_, err := Read(&http.Response{Body: http.NoBody})
	fmt.Println(errors.Is(err, voice.ErrProvider))
	// Output: true
}

// 即使服务器没有标注类型，也拒绝将 JSON 错误当作音频。
func ExampleAudio() {
	_, err := Audio(&http.Response{Body: io.NopCloser(strings.NewReader(`{"error":1}`))})
	fmt.Println(errors.Is(err, voice.ErrProvider))
	// Output: true
}

// 给一次合成补充模型和音频长度。
func ExampleClient_Result() {
	s := new(Client).Result("本机", "欢迎", []byte{1, 2}, time.Now(), map[string]any{"model": "demo"}, nil)
	fmt.Println(s.Metadata["model"], s.Metadata["audio_bytes"])
	// Output: demo 2
}
