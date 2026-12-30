package dingapi_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/dingapi"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestDo 对照正文大小、读取模式和截止时间核对错误边界。
func TestDo(t *testing.T) {
	for _, size := range []int{(1 << 20) - 1, 1 << 20, (1 << 20) + 1} {
		const prefix = `{"errcode":0}`
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, prefix+strings.Repeat(" ", size-len(prefix)))
		}))
		for _, out := range []*dingapi.Response{nil, {}} {
			req, err := http.NewRequest(http.MethodGet, server.URL, nil)
			testcheck.NoError(t, err)
			err = dingapi.Do(req, 5*time.Second, out)
			if (err == nil) != (size <= 1<<20) {
				t.Errorf("响应长度 %d 的结果有误 %v", size, err)
			}
		}
		server.Close()
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	req, err := http.NewRequest(http.MethodGet, server.URL+"?token=private-fixture", nil)
	testcheck.NoError(t, err)
	if err = dingapi.Do(req, 100*time.Millisecond, nil); err == nil || strings.Contains(err.Error(), "private-fixture") {
		t.Fatal("超时处理错误")
	}
}

// 用本地应答读取业务码，整个示例不访问外部服务。
func ExampleDo() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"errcode":0}`) }))
	defer server.Close()
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		panic(err)
	}
	var result dingapi.Response
	if err := dingapi.Do(req, 5*time.Second, &result); err != nil {
		panic(err)
	}
	fmt.Println(result.Code)
	// Output:
	// 0
}
