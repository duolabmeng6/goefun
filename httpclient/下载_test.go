package httpclient_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/encoding"
	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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
		{"text/plain; charset=gbk", "identity,br", gbk, gbk},
		{"text/plain; charset=gbk", "identity", gbk, text},
		{"text/plain; charset=gbk", "", "", ""},
		{"text/plain", "", "hello", "hello"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.typ)
				if tc.transfer != "" {
					for code := range strings.SplitSeq(tc.transfer, ",") {
						w.Header().Add("Content-Encoding", code)
					}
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
	testcheck.Checkf(t, err == io.ErrUnexpectedEOF && string(data) == gbk, "中断时得到 %x，错误 %v", data, err)
}

// Test分块中断 在完整块的末端中断时同样需要报告错误。
func Test分块中断(t *testing.T) {
	data := bytes.Repeat([]byte("A"), 64<<10)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=gbk")
		w.(http.Flusher).Flush()
		_, _ = w.Write(data)
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))
	defer s.Close()
	got, err := httpclient.NewHttp().GetByte(s.URL)
	testcheck.Checkf(t, err == io.ErrUnexpectedEOF && bytes.Equal(got, data), "中断后收到 %d 字节，错误 %v", len(got), err)
}

// Test连续下载 让独立会话交错使用变长的响应，保留全部结果直到最后核对。
func Test连续下载(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789"), 110000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Path[1:])
		w.Header().Set("Content-Type", "application/octet-stream")
		if r.URL.RawQuery == "chunked" {
			w.Header().Set("Trailer", "X-End")
			w.(http.Flusher).Flush()
		} else {
			w.Header().Set("Content-Length", strconv.Itoa(n))
		}
		_, _ = w.Write(data[:n])
		w.Header().Set("X-End", "ok")
	}))
	t.Cleanup(srv.Close)
	for _, mode := range []string{"chunked", "length", "chunked"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			c := httpclient.NewHttp()
			lengths := []int{0, 1, 512, 513, 65537, 1<<20 + 1, 65536, 513, 0}
			var results [][]byte
			for i, n := range lengths {
				got, err := c.GetByte(srv.URL + "/" + strconv.Itoa(n) + "?" + mode)
				if err != nil || got == nil || !bytes.Equal(got, data[:n]) {
					t.Fatalf("取 %d 字节，得到 %d，错误 %v", n, len(got), err)
				}
				testcheck.Requiref(t, mode != "chunked" || c.Response.Trailer.Get("X-End") == "ok", "未读到结束字段")
				if n > 0 {
					got[0] = byte(i)
				}
				results = append(results, got)
			}
			for i, b := range results {
				if n := lengths[i]; n > 0 && (b[0] != byte(i) || !bytes.Equal(b[1:], data[1:n])) {
					t.Errorf("后续下载影响了第 %d 次结果", i+1)
				}
			}
		})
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
		{"定长附件", "application/octet-stream", bytes.Repeat([]byte("订单号,20261230,0386\n"), 4096)},
		{"大文件", "application/octet-stream", bytes.Repeat([]byte("0123456789"), 157286)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.kind)
				if tc.name == "定长附件" {
					w.Header().Set("Content-Length", strconv.Itoa(len(tc.data)))
				}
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
