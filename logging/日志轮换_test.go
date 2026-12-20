package logging

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// finishLog 在所有写入结束后等待压缩完成，释放测试日志文件。
func finishLog(t *testing.T, w *rollingLog) {
	t.Helper()
	w.mu.Lock()
	done := w.done
	w.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("等待压缩超时")
		}
	}
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// readLog 读取原始日志或完整解压压缩件并检查校验和。
func readLog(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		b, err = io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
	}
	return string(b)
}

// Test日志轮换 检查首次追加和连续写入的大小边界、压缩内容与文件名。
func Test日志轮换(t *testing.T) {
	for _, existing := range []bool{true, false} {
		dir := t.TempDir()
		path := filepath.Join(dir, "服务.访问.log")
		w := &rollingLog{path: path, limit: 4}
		if n, err := w.Write([]byte("12345")); err == nil || n != 0 {
			t.Fatal("接受超大日志")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("拒绝写入时创建了文件")
		}
		if existing {
			if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
				t.Fatal(err)
			}
		} else if _, err := w.Write([]byte("abc")); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("d")); err != nil {
			t.Fatal(err)
		}
		want, active := "abc", "d"
		if !existing {
			if _, err := w.Write([]byte("e")); err != nil {
				t.Fatal(err)
			}
			want, active = "abcd", "e"
		}
		finishLog(t, w)
		archive, err := filepath.Glob(filepath.Join(dir, "服务.访问-????-??-??T??-??-??.???.log.gz"))
		if err != nil || len(archive) != 1 || readLog(t, archive[0]) != want || readLog(t, path) != active {
			t.Fatalf("原文件存在 %t，备份 %v，错误 %v", existing, archive, err)
		}
	}
}

// Test日志备份保留 从文件名判断日期。旧压缩件按原样保留，未压缩的备份在首次写入时补压。
func Test日志备份保留(t *testing.T) {
	for _, ages := range [][]int{{1, 2, 3, 4}, {1, 366}} {
		dir := t.TempDir()
		var names []string
		for i, days := range ages {
			name := filepath.Join(dir, "app-"+time.Now().UTC().Add(-time.Duration(days)*24*time.Hour).Format(backupStamp)+".log")
			names = append(names, name)
			if i > 0 {
				name += ".gz"
			}
			if err := os.WriteFile(name, []byte("历史"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		w := &rollingLog{path: filepath.Join(dir, "app.log"), limit: 4}
		if _, err := w.Write([]byte("new")); err != nil {
			t.Fatal(err)
		}
		finishLog(t, w)
		if readLog(t, names[0]+".gz") != "历史" {
			t.Fatal("历史备份压缩内容异常")
		}
		for i, path := range names {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("仍然存在 %s", path)
			}
			b, err := os.ReadFile(path + ".gz")
			if i >= 3 || ages[i] > 365 {
				if !os.IsNotExist(err) {
					t.Fatalf("仍然保留 %s", path)
				}
			} else if err != nil || i > 0 && string(b) != "历史" {
				t.Fatalf("已保存的备份损坏 %s", path)
			}
		}
	}
}

// Test日志并发轮换 多个协程共同写满四个文件，核对每条记录恰好出现一次。
func Test日志并发轮换(t *testing.T) {
	dir := t.TempDir()
	w := &rollingLog{path: filepath.Join(dir, "app"), limit: 120}
	var wg sync.WaitGroup
	for i := 0; i < 120; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := fmt.Fprintf(w, "%03d\n", n); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	finishLog(t, w)
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 4 {
		t.Fatalf("文件数 %d，错误 %v", len(files), err)
	}
	seen := make(map[string]int)
	for _, file := range files {
		for _, id := range strings.Fields(readLog(t, filepath.Join(dir, file.Name()))) {
			seen[id]++
		}
	}
	for i := 0; i < 120; i++ {
		if seen[fmt.Sprintf("%03d", i)] != 1 {
			t.Fatalf("日志 %d 缺失或重复", i)
		}
	}
}

// Test日志路径错误 确认目录不会被轮换，压缩失败仍保留原文件。
func Test日志路径错误(t *testing.T) {
	dir := t.TempDir()
	w := &rollingLog{path: dir, limit: 10}
	if n, err := w.Write([]byte("x")); n != 0 || err == nil {
		t.Fatal("目录被当作文件写入")
	}
	path := filepath.Join(dir, "old.log")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path+".gz", 0700); err != nil {
		t.Fatal(err)
	}
	compressLog(path)
	if readLog(t, path) != "original" {
		t.Fatal("压缩失败后丢失原件")
	}
}
