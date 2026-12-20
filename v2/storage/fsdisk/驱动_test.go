package fsdisk_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/duolabmeng6/go-filesystem"
	"github.com/duolabmeng6/go-filesystem/drivers/webdav"
	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/fsdisk"
)

type paged struct {
	filesystem.Adapter
	mode string
}

// ListPage 模拟带空页和目录的三页清单，在最后一页切换成功、游标循环和连接中断。
func (a paged) ListPage(ctx context.Context, prefix string, opts filesystem.ListOptions) (filesystem.Page, error) {
	if prefix != "dir" || opts.Recursive {
		return filesystem.Page{}, filesystem.ErrInvalidPath
	}
	switch opts.Cursor {
	case "":
		return filesystem.Page{Items: []filesystem.Entry{{Type: filesystem.EntryFile, Path: "dir/b"}, {Type: filesystem.EntryDirectory, Path: "dir/sub"}}, NextCursor: "one"}, nil
	case "one":
		return filesystem.Page{NextCursor: "two"}, nil
	case "two":
		if a.mode == "loop" {
			return filesystem.Page{NextCursor: "one"}, nil
		}
		if a.mode == "interrupt" {
			return filesystem.Page{}, io.EOF
		}
		return filesystem.Page{Items: []filesystem.Entry{{Type: filesystem.EntryFile, Path: "dir/a"}}}, nil
	}
	return filesystem.Page{}, filesystem.ErrUnsupported
}

// TestList 确保跨页列举不遗漏、不包含目录，分页失败时不向用户展示残缺结果。
func TestList(t *testing.T) {
	for _, mode := range []string{"ok", "loop", "interrupt"} {
		d, err := fsdisk.New(filesystem.NewDisk(paged{mode: mode}))
		if err != nil {
			t.Fatal(err)
		}
		keys, err := d.List("dir")
		switch mode {
		case "ok":
			if err != nil || !reflect.DeepEqual(keys, []string{"dir/a", "dir/b"}) {
				t.Fatal(keys, err)
			}
		case "loop":
			if keys != nil || !errors.Is(err, filesystem.ErrPaginationCursorLoop) {
				t.Fatal(keys, err)
			}
		case "interrupt":
			if keys != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal(keys, err)
			}
		}
	}
}

type copyOnly struct{ filesystem.Adapter }

// Capabilities 让原始磁盘退回先复制再删除的移动流程。
func (a copyOnly) Capabilities() filesystem.CapabilitySet { return filesystem.NewCapabilitySet() }

// Delete 模拟源文件已复制但无法删除。
func (a copyOnly) Delete(context.Context, string) error { return os.ErrPermission }

// TestPartialMove 验证可从错误中判断移动仅部分成功，保留两份文件供调用方处理。
func TestPartialMove(t *testing.T) {
	base := newTestDisk(t)
	if err := base.Put("old", "data"); err != nil {
		t.Fatal(err)
	}
	d, err := fsdisk.New(filesystem.NewDisk(copyOnly{base.E取磁盘().Adapter()}, filesystem.WithDiskName("mounted")))
	if err != nil {
		t.Fatal(err)
	}
	ok, err := d.Move("old", "new")
	var op *filesystem.OpError
	if ok || !errors.Is(err, filesystem.ErrPartialFailure) || !errors.As(err, &op) || !op.Partial || op.Disk != "mounted" {
		t.Fatal(ok, err)
	}
	for _, k := range []string{"old", "new"} {
		if b, err := base.Get(k); err != nil || string(b) != "data" {
			t.Fatal(k, b, err)
		}
	}
}

// TestLinks 检查本地磁盘不会沿子目录的符号链接访问根目录以外的文件。
func TestLinks(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
		t.Skipf("当前平台不能创建符号链接 %v", err)
	}
	d, err := fsdisk.New本地磁盘(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Put("link/test", "no"); err == nil {
		t.Fatal("意外写入外部目录")
	}
	if _, err = os.Stat(filepath.Join(target, "test")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

// TestWebDAV 通过实际 WebDAV 驱动与回环 HTTP 服务验证中文键、流式写入、读取及文件缺失。
func TestWebDAV(t *testing.T) {
	var mu sync.Mutex
	var body []byte
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dav/设计 1.txt" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case "PUT":
			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			body = data
			w.WriteHeader(http.StatusCreated)
		case "GET":
			_, _ = w.Write(body)
		default:
			t.Error(r.Method)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer s.Close()
	m, err := filesystem.NewFromConfig(context.Background(), filesystem.Config{
		Default: "远程", Disks: map[string]filesystem.DiskConfig{"远程": {Driver: "webdav", Options: map[string]any{"url": s.URL + "/dav"}}},
	}, filesystem.WithDriver("webdav", webdav.NewFactory()))
	if err != nil {
		t.Fatal(err)
	}
	d, err := fsdisk.FromManager(m, "远程")
	if err != nil {
		t.Fatal(err)
	}
	reg := storage.New文件储存类("远程").E设置储存器("远程", d)
	if err = reg.E保存文件("设计 1.txt", strings.NewReader("内容")); err != nil {
		t.Fatal(err)
	}
	b, err := reg.E获取文件("设计 1.txt")
	if err != nil || string(b) != "内容" {
		t.Fatal(b, err)
	}
	if _, err = reg.E获取文件("missing"); !errors.Is(err, filesystem.ErrNotFound) {
		t.Fatal(err)
	}
}
