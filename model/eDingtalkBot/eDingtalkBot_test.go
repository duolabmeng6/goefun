package eDingtalkBot

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	_, restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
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
	if _, err := os.Stat(filepath.Join("cache", "demosample")); err != nil {
		t.Fatal(err)
	}
}

// TestE钉钉上传文件 核对媒体字节、服务错误和本地文件缺失错误。
func TestE钉钉上传文件(t *testing.T) {
	file := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(file, []byte("内容"), 0600); err != nil {
		t.Fatal(err)
	}
	_, restore := localAPI(func(w http.ResponseWriter, r *http.Request) {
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
