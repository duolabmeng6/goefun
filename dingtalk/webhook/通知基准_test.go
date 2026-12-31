package webhook_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dingtalk/webhook"
)

// Benchmark到店通知 以回环地址接收消息并应答，计入请求构造和检查返回值的时间。
func Benchmark到店通知(b *testing.B) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, e := io.Copy(io.Discard, r.Body); e != nil {
			b.Error(e)
		}
		io.WriteString(w, "{\"errcode\":0}")
	}))
	defer s.Close()
	bot := webhook.New钉钉机器人(s.URL+"?access_token=local", "local")
	for _, tc := range []struct {
		name  string
		value string
		mode  int
	}{
		{"单号", "请取件 000386", 0},
		{"定向", "北店 请取件 000386", 2},
		{"清单", strings.Repeat("📣 取件 000386\n", 128), 3},
	} {
		b.Run("文本/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				if err := bot.E发送文本消息(tc.value, tc.mode, "demo"); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("排版/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				if err := bot.E发送markdown消息("到店", tc.value, tc.mode, "demo"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
