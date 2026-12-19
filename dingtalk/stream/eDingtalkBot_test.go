package stream

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// TestE钉钉取Token 核对请求字段与命中缓存后的实际请求次数。
func TestE钉钉取Token(t *testing.T) {
	dir := t.TempDir()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatal(err)
		}
	}()
	var calls atomic.Int32
	restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/gettoken" || r.URL.Query().Get("appkey") != "demo" || r.URL.Query().Get("appsecret") != "sample" || r.Method != "GET" {
			t.Error("令牌请求参数错误")
		}
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		io.WriteString(w, `{"access_token":"fixture"}`)
	})
	defer restore()
	for i := 0; i < 2; i++ {
		if v := E钉钉取Token("demo", "sample"); v != "fixture" {
			t.Fatal("令牌值未正确读取")
		}
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("命中缓存后累计请求 %d 次", n)
	}
	entries, err := os.ReadDir("cache")
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "dingtalk-") || strings.Contains(entries[0].Name(), "demo") || strings.Contains(entries[0].Name(), "sample") {
		t.Fatal("令牌应写入单独且不含原始凭据的文件")
	}
}

// TestE钉钉上传文件 核对媒体字节、服务错误和本地文件缺失错误。
func TestE钉钉上传文件(t *testing.T) {
	file := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(file, []byte("内容"), 0600); err != nil {
		t.Fatal(err)
	}
	restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		if r.URL.Path != "/media/upload" || r.Method != "POST" || r.FormValue("type") != "file" {
			t.Error("表单信息错误")
		}
		f, h, err := r.FormFile("media")
		if err != nil {
			t.Error(err)
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil || string(data) != "内容" || h.Filename != "note.txt" {
			t.Errorf("文件名与内容不匹配 %v", err)
		}
		if r.URL.Query().Get("access_token") == "sample" {
			io.WriteString(w, `{"media_id":"local-1"}`)
		} else {
			io.WriteString(w, `{"errmsg":"rejected"}`)
		}
	})
	defer restore()
	if id, err := E钉钉上传文件("sample", file); err != nil || id != "local-1" {
		t.Fatalf("媒体编号 %q，错误 %v", id, err)
	}
	if _, err := E钉钉上传文件("bad", file); err == nil || err.Error() != "rejected" {
		t.Fatalf("服务端错误 %v", err)
	}
	if _, err := E钉钉上传文件("sample", file+".absent"); err == nil {
		t.Error("文件缺失应返回错误")
	}
}

// Test令牌键与编码属性 参数边界、保留字符和不同凭据应分别缓存。失败结果不覆盖成功结果或阻止重试。
func Test令牌键与编码属性(t *testing.T) {
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(old); err != nil {
			t.Error(err)
		}
	}()
	var calls atomic.Int32
	restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		q := r.URL.Query()
		if q.Get("appkey") == "fail" {
			w.WriteHeader(503)
			io.WriteString(w, `{"access_token":"invalid"}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": q.Get("appkey") + "|" + q.Get("appsecret")})
	})
	defer restore()
	for n := 0; n < 3; n++ {
		for _, tc := range [][2]string{{"abc", "de"}, {"ab", "cde"}, {"example+中文", "?&=+/%"}} {
			if got := E钉钉取Token(tc[0], tc[1]); got != tc[0]+"|"+tc[1] {
				t.Fatal("凭据边界或 URL 编码丢失")
			}
		}
		if got := E钉钉取Token("fail", "test"); got != "" {
			t.Fatal("错误响应产生了令牌")
		}
	}
	files, e := os.ReadDir("cache")
	if e != nil || len(files) != 3 || calls.Load() != 6 {
		t.Fatalf("文件数 %d，请求数 %d，错误 %v", len(files), calls.Load(), e)
	}
}
