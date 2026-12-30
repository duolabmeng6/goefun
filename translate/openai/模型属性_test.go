package openai_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/openai"
)

type 本地应答 func(*http.Request) (*http.Response, error)

// RoundTrip 将模型请求交给内存应答，不发送到外部。
func (f 本地应答) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestOpenAI翻译_E使用模型 验证修改原配置后，两个模块仍各自使用指定模型和创建时的配置。
func TestOpenAI翻译_E使用模型(t *testing.T) {
	prev := http.DefaultTransport
	defer func() { http.DefaultTransport = prev }()
	const input = "第一行\n🌱{目标语言}\""
	base := openai.NewOpenAI翻译("{目标语言}|{内容}", "example-key")
	a, b := base.E使用模型("one"), base.E使用模型("two")
	base.Key, base.Prompt = "changed", "changed"
	for k := range base.E语言转转换键值 {
		base.E语言转转换键值[k] = "changed"
	}
	registry := translate.New翻译()
	calls := 0
	var model string
	http.DefaultTransport = 本地应答(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		calls++
		if r.Method != "POST" || r.URL.String() != "https://api.openai.com/v1/responses" || r.Header.Get("Authorization") != "Bearer example-key" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			t.Fatal("请求地址、方法或头字段不正确")
		}
		if _, ok := r.Context().Deadline(); !ok {
			t.Fatal("未限制请求耗时")
		}
		var body struct {
			Model, Input string
			Store        *bool
			Max          int `json:"max_output_tokens"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != model || body.Input != "zh|"+input || body.Store == nil || *body.Store || body.Max != 1000 {
			t.Fatal("请求字段不匹配")
		}
		const reply = `{"status":"completed","output":[{"type":"reasoning","content":{"extra":1}},{"type":"message","role":"assistant","content":[{"type":"output_text","text":"\n\n甲"},{"type":"output_text","text":"乙"}]},{"type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"🌱"}]}]}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(reply))}, nil
	})
	for _, tc := range []struct {
		name string
		svc  translate.E翻译模块
	}{{"one", a}, {"two", b}, {"one", a}} {
		model = tc.name
		registry.E注册服务("翻译", tc.svc)
		svc := registry.E取翻译模块("翻译")
		testcheck.Requiref(t, reflect.DeepEqual(svc.E取初始化参数(), base.E取初始化参数()), "参数名改变")
		got, err := svc.E翻译(input, "en_US", "zh_CN")
		testcheck.Requiref(t, err == nil && got == "\n甲乙🌱", "译文 %q，错误 %v", got, err)
	}
	for _, svc := range []translate.E翻译模块{base.E使用模型(" "), openai.NewOpenAI翻译("", "").E使用模型("one")} {
		if got, err := svc.E翻译(input, "", ""); err == nil || got != "" {
			t.Error("应先拒绝空配置")
		}
	}
	testcheck.Requiref(t, calls == 3, "实际请求 %d 次", calls)
}

// Test指定模型错误属性 异常响应不能成为译文，也不能把密钥、提示词或服务端原文带入错误。
func Test指定模型错误属性(t *testing.T) {
	prev := http.DefaultTransport
	defer func() { http.DefaultTransport = prev }()
	svc := openai.NewOpenAI翻译("", "example-key").E使用模型("example")
	const valid = `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hello"}]}]}`
	for i, tc := range []struct {
		code int
		body string
	}{
		{0, ""}, {307, ""}, {429, `{"error":{"message":"private-detail"}}`},
		{200, `{"status":"completed","output":[]}`}, {200, `{`},
		{200, valid + strings.Repeat(" ", (1<<20)-len(valid)+1)},
		{200, strings.Replace(valid, "hello", "\xff", 1)},
		{200, strings.Replace(valid, "hello", "\\n\\t ", 1)},
		{200, strings.Replace(valid, "hello", "", 1)},
		{200, strings.Replace(valid, "assistant", "user", 1)},
		{200, strings.Replace(valid, `"role":`, `"status":"incomplete","role":`, 1)},
		{200, strings.Replace(valid, `"output":`, `"error":{"message":"private-detail"},"output":`, 1)},
		{200, strings.Replace(valid, `"output":`, `"incomplete_details":{},"output":`, 1)},
		{200, strings.Replace(valid, `"content":[`, `"content":[{"type":"refusal"},`, 1)},
		{200, strings.Replace(valid, `"content":[`, `"content":[{"type":"unknown"},`, 1)},
		{200, `{"status":"incomplete","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"部分"}]}]}`},
		{200, `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"refusal","refusal":"private-detail"}]}]}`},
	} {
		n := 0
		http.DefaultTransport = 本地应答(func(r *http.Request) (*http.Response, error) {
			n++
			defer r.Body.Close()
			if tc.code == 0 {
				return nil, errors.New("private-detail")
			}
			h := make(http.Header)
			if tc.code == 307 {
				h.Set("Location", "https://example.invalid/")
			}
			return &http.Response{StatusCode: tc.code, Header: h, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		got, err := svc.E翻译("demo-input", "en_US", "zh_CN")
		testcheck.Requiref(t, n == 1 && err != nil && got == "", "样本 %d，状态 %d，调用 %d 次，未正确拒绝", i, tc.code, n)
		for _, s := range []string{"example-key", "private-detail", "demo-input"} {
			testcheck.Checkf(t, !strings.Contains(err.Error(), s), "状态 %d 泄露了请求或应答信息", tc.code)
		}
	}
}

// Test补全结果属性 验证旧接口仍使用原来的模型，并拒绝业务错误、无结果和被截断的文本。
func Test补全结果属性(t *testing.T) {
	prev := http.DefaultTransport
	defer func() { http.DefaultTransport = prev }()
	svc := openai.NewOpenAI翻译("", "example-key")
	for _, reply := range []string{`{"error":{}}`, `{"choices":[]}`, `{"choices":[{}]}`, `{"choices":[{"text":"部分","finish_reason":"length"}]}`} {
		http.DefaultTransport = 本地应答(func(r *http.Request) (*http.Response, error) {
			defer r.Body.Close()
			var data struct{ Model, Prompt string }
			if r.URL.String() != "https://api.openai.com/v1/completions" || json.NewDecoder(r.Body).Decode(&data) != nil || data.Model != "text-davinci-003" || data.Prompt != "Translate this into zh:\n\nhi\n\n" {
				t.Fatal("旧请求更改了模型、提示词或接口")
			}
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(reply))}, nil
		})
		if got, err := svc.E翻译("hi", "en_US", "zh_CN"); got != "" || err == nil {
			t.Fatalf("未拒绝 %s", reply)
		}
	}
}
