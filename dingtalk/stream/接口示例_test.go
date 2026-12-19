package stream

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
)

// localAPI 将令牌和上传请求限定在本地回环服务，返回恢复地址和关闭服务的函数。
func localAPI(handler http.HandlerFunc) func() {
	server := httptest.NewServer(handler)
	old := dingtalkAPI
	dingtalkAPI = server.URL
	return func() { dingtalkAPI = old; server.Close() }
}

// 在临时工作目录内模拟服务应答，核对本地缓存只触发一次请求。
func ExampleE钉钉取Token() {
	dir, err := os.MkdirTemp("", "bot-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	previous, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err = os.Chdir(dir); err != nil {
		panic(err)
	}
	defer func() {
		if err := os.Chdir(previous); err != nil {
			panic(err)
		}
	}()
	var hits atomic.Int32
	restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		io.WriteString(w, `{"access_token":"demo"}`)
	})
	defer restore()
	first := E钉钉取Token("sample", "local")
	second := E钉钉取Token("sample", "local")
	fmt.Println(first != "" && first == second, hits.Load())
	// Output:
	// true 1
}

// 上传临时文件到本地回环服务，获取示例媒体编号。
func ExampleE钉钉上传文件() {
	dir, err := os.MkdirTemp("", "bot-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "note.txt")
	if err = os.WriteFile(file, []byte("本地样本"), 0600); err != nil {
		panic(err)
	}
	restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		io.WriteString(w, `{"media_id":"item-1"}`)
	})
	defer restore()
	id, err := E钉钉上传文件("demo", file)
	if err != nil {
		panic(err)
	}
	fmt.Println(id)
	// Output:
	// item-1
}
