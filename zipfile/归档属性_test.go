package zipfile_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v3/zipfile"
)

// Test打包失败属性 输入缺失或移动失败时，不得以半份归档替换已有文件，也不应留下中间文件。
func Test打包失败属性(t *testing.T) {
	source := sourceFile(t)
	root, temp := t.TempDir(), t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temp)
	}
	target := filepath.Join(root, "原件.zip")
	missing := filepath.Join(root, "无此文件")
	for _, input := range []string{missing, source + "," + missing, missing + "," + source} {
		for _, exists := range []bool{false, true} {
			if exists {
				if err := os.WriteFile(target, []byte("保留"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := zipfile.Zip压缩到文件(input, target); err == nil {
				t.Error("缺失输入未报错")
			}
			got, err := os.ReadFile(target)
			if exists && (err != nil || string(got) != "保留") {
				t.Errorf("旧目标被替换，现长 %d 字节，错误 %v", len(got), err)
			}
			if !exists && !os.IsNotExist(err) {
				t.Errorf("失败后创建了 %d 字节的目标", len(got))
			}
			if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
	}
	for _, dst := range []string{root, filepath.Join(missing, "结果.zip")} {
		if err := zipfile.Zip压缩到文件(source, dst); err == nil {
			t.Error("移动失败未报错")
		}
	}
	for _, dir := range []string{root, temp} {
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Errorf("目录中遗留 %d 项，错误 %v", len(entries), err)
		}
	}
}

type limitedSink struct {
	n   int
	err error
}

// Write 最多接收剩余额度内的字节，只有短写时才返回预设错误。
func (w *limitedSink) Write(p []byte) (int, error) {
	n := len(p)
	if n > w.n {
		n = w.n
	}
	w.n -= n
	if n < len(p) {
		return n, w.err
	}
	return n, nil
}

// Test归档短写属性 任意位置写不完都要报告错误，包括结束时才输出的目录。
func Test归档短写属性(t *testing.T) {
	src := sourceFile(t)
	var b bytes.Buffer
	if err := zipfile.Zip压缩到io(src, &b, "docs"); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil || len(r.File) != 1 || r.File[0].Name != "docs/data.txt" {
		t.Fatalf("无法读取正常归档，错误 %v", err)
	}
	for _, failure := range []error{io.ErrClosedPipe, nil} {
		want := failure
		if want == nil {
			want = io.ErrShortWrite
		}
		for n := 0; n < b.Len(); n++ {
			sink := &limitedSink{n, failure}
			err := zipfile.Zip压缩到io(src, sink, "docs")
			if !errors.Is(err, want) || sink.n != 0 {
				t.Errorf("限制为 %d 字节时剩余 %d，得到 %v，期望 %v", n, sink.n, err, want)
				break
			}
		}
	}
}
