package openai

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// localCompletion 在内存中检查旧版补全调用所提交的提示词。
type localCompletion struct{ prompt string }

// RoundTrip 返回内存应答，不创建任何到远程服务的连接。
func (r *localCompletion) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	var input struct {
		Prompt string `json:"prompt"`
	}
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		return nil, err
	}
	r.prompt = input.Prompt
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"choices":[{"text":"\n你好"}]}`))}, nil
}

// TestOpenAI翻译_本地应答 检查模板替换和响应的开头换行处理。
func TestOpenAI翻译_本地应答(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	sample := new(localCompletion)
	http.DefaultTransport = sample
	svc := NewOpenAI翻译("{目标语言} {内容}", "sample")
	got, err := svc.E翻译("hello", "en_US", "zh_CN")
	if err != nil || got != "你好" || sample.prompt != "zh hello" {
		t.Fatalf("提示词 %q，译文 %q，错误 %v", sample.prompt, got, err)
	}
}
