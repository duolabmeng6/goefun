package voiceapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/voice"
)

type outputFailure struct{ err error }

// Write 模拟写入端拒绝分片或短写。
func (w outputFailure) Write(p []byte) (int, error) { return 0, w.err }

// events 构造可关闭的本地流。
func events(s string) *http.Response { return &http.Response{Body: io.NopCloser(strings.NewReader(s))} }

// part 将测试事件的字符串作为本地音频标记。
func part(b []byte) ([]byte, error) {
	var msg struct{ S string }
	if err := json.Unmarshal(b, &msg); err != nil {
		return nil, err
	}
	return []byte(msg.S), nil
}

// TestStream 覆盖多行数据、心跳、无空行控制消息、结束标记和错误传播。
func TestStream(t *testing.T) {
	const data = ":ping\r\nevent:message\r\ndata: {\r\ndata: \"s\":\"A\"}\r\n\r\ndata:{}\ndata:{\"s\":\"B\"}\ndata: [DONE]\n\ndata: {\"s\":\"C\"}"
	var dst bytes.Buffer
	if err := Stream(events(data), &dst, part); err != nil || dst.String() != "AB" {
		t.Fatal(dst.String(), err)
	}
	for _, input := range []string{"", ":ping\n", "data: []", "data: null", "data: {", "data: [DONE]"} {
		if err := Stream(events(input), io.Discard, part); err == nil {
			t.Errorf("未拒绝 %q", input)
		}
	}
	if err := Stream(events(data), nil, part); !errors.Is(err, voice.ErrConfig) {
		t.Fatal(err)
	}
	for _, failure := range []error{nil, io.ErrClosedPipe} {
		want := failure
		if failure == nil {
			want = io.ErrShortWrite
		}
		if err := Stream(events(data), outputFailure{failure}, part); !errors.Is(err, want) {
			t.Fatal(err)
		}
	}
	pr, pw := io.Pipe()
	_ = pw.CloseWithError(io.ErrUnexpectedEOF)
	if err := Stream(&http.Response{Body: pr}, io.Discard, part); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

// 将服务事件依次解码到同一份输出。
func ExampleStream() {
	var out bytes.Buffer
	err := Stream(events("data: {\"s\":\"一\"}\n\ndata: {\"s\":\"二\"}\n\n"), &out, part)
	if err != nil {
		panic(err)
	}
	fmt.Println(out.String())
	// Output: 一二
}
