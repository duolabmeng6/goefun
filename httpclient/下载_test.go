package httpclient_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/duolabmeng6/goefun/v2/encoding"
	"github.com/duolabmeng6/goefun/v2/httpclient"
)

// Test下载内容属性 同一段原始字节作为附件应原样保存，作为声明了编码的正文应按声明转码。
func Test下载内容属性(t *testing.T) {
	const text = "用于显示的中文字符测试"
	gbk := encoding.E编码_utf8到gbk(text)
	for _, tc := range []struct{ typ, transfer, body, want string }{
		{"application/octet-stream", "", gbk, gbk},
		{"application/zip", "", gbk, gbk},
		{"image/png", "", gbk, gbk},
		{"Audio/WAV; charset=gbk", "", gbk, gbk},
		{"text/plain; charset=gbk", "", gbk, text},
		{"application/json; charset=\"GBK\"", "", "\"" + gbk + "\"", "\"" + text + "\""},
		{"Application/Problem+JSON; CHARSET=\"gbk\"", "", gbk, text},
		{"text/plain; charset=utf-8", "", text, text},
		{"text/plain; charset=unknown", "", gbk, gbk},
		{"text/plain; charset=gbk; charset=shift_jis", "", gbk, gbk},
		{"not a type", "", gbk, gbk},
		{"", "", text, text},
		{"text/plain; charset=gbk", "br", gbk, gbk},
		{"text/plain; charset=gbk", "identity", gbk, text},
		{"text/plain; charset=gbk", "", "", ""},
		{"text/plain", "", "hello", "hello"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.typ)
				if tc.transfer != "" {
					w.Header().Set("Content-Encoding", tc.transfer)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			c := httpclient.NewHttp()
			for _, method := range []string{http.MethodGet, http.MethodPost} {
				data, err := c.E访问(srv.URL, method, "", "")
				if err != nil || string(data) != tc.want {
					t.Errorf("%s %s 得到 %x，错误 %v，期望 %x", method, tc.transfer, data, err, tc.want)
				}
			}
			raw, err := c.PostFile(srv.URL, map[string]string{"id": "1"})
			if err != nil || string(raw) != tc.body {
				t.Errorf("表单响应未保留原字节 %x %v", raw, err)
			}
		})
	}
}

// Test下载中断 连接中断时调用方仍能保存收到的原始字节。
func Test下载中断(t *testing.T) {
	gbk := encoding.E编码_utf8到gbk("中断的正文")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=gbk")
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, gbk)
	}))
	defer srv.Close()
	data, err := httpclient.NewHttp().GetByte(srv.URL)
	if err != io.ErrUnexpectedEOF || string(data) != gbk {
		t.Errorf("中断时得到 %x，错误 %v", data, err)
	}
}

// Benchmark下载文件 测量通过本地连接连续收取二进制附件和文本，核对内容与状态码。
func Benchmark下载文件(b *testing.B) {
	for _, tc := range []struct {
		name, kind string
		data       []byte
	}{
		{"附件", "application/octet-stream", bytes.Repeat([]byte("订单号,20261230,0386\n"), 4096)},
		{"文本", "text/csv", bytes.Repeat([]byte("订单号,20261230,0386\n"), 4096)},
		{"短文本", "text/plain; charset=utf-8", []byte("取件码 0386")},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.kind)
				_, _ = w.Write(tc.data)
			}))
			defer s.Close()
			c := httpclient.NewHttp()
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.data)))
			for b.Loop() {
				data, err := c.GetByte(s.URL)
				if err != nil || c.E取状态码() != 200 || !bytes.Equal(data, tc.data) {
					b.Fatal(err)
				}
			}
		})
	}
}
