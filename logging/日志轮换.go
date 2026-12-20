package logging

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// rollingLog 串行写入完整日志行。清理任务只操作已轮换的文件。
type rollingLog struct {
	path    string
	limit   int64
	mu      sync.Mutex
	file    *os.File
	size    int64
	done    chan struct{}
	pending bool
}

// Write 按字节判断是否需要轮换。已有文件首次追加达到上限即轮换，已打开的文件允许恰好写满。
func (w *rollingLog) Write(p []byte) (int, error) {
	length := int64(len(p))
	if length > w.limit {
		return 0, fmt.Errorf("write length %d exceeds maximum file size %d", length, w.limit)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil || length > w.limit-w.size {
		if err := w.open(length); err != nil {
			return 0, err
		}
		w.schedule()
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

// open 追加已有日志或先归档再创建新文件。调用方持有写锁。
func (w *rollingLog) open(length int64) error {
	if w.path == "" {
		w.path = filepath.Join(os.TempDir(), filepath.Base(os.Args[0])+"-lumberjack.log")
	}
	if w.file != nil {
		old := w.file
		w.file = nil
		if err := old.Close(); err != nil {
			return err
		}
	}
	info, err := os.Stat(w.path)
	switch {
	case os.IsNotExist(err):
		if err := os.MkdirAll(filepath.Dir(w.path), 0755); err != nil {
			return err
		}
	case err != nil:
		return err
	case !info.Mode().IsRegular() || info.Size() < w.limit-length:
		w.file, err = os.OpenFile(w.path, os.O_APPEND|os.O_WRONLY, 0)
		w.size = info.Size()
		return err
	default:
		if err := rotate(w.path); err != nil {
			return err
		}
	}
	w.size = 0
	w.file, err = newLogFile(w.path, info)
	return err
}

// newLogFile 独占创建文件，沿用旧文件的权限和 Linux 属主。
func newLogFile(path string, info os.FileInfo) (*os.File, error) {
	mode := os.FileMode(0600)
	if info != nil {
		mode = info.Mode().Perm()
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err == nil && info != nil {
		if err := copyOwner(file, info); err != nil {
			file.Close()
			os.Remove(path)
			return nil, err
		}
	}
	return file, err
}

// backupStamp 保留旧版日志文件名中的 UTC 毫秒时间。
const backupStamp = "2006-01-02T15-04-05.000"

// rotate 将当前日志移到带时间戳的路径。同毫秒或时钟回拨时避开已有备份。
func rotate(path string) error {
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
next:
	for t := time.Now().UTC(); ; t = t.Add(time.Millisecond) {
		dest := stem + "-" + t.Format(backupStamp) + ext
		for _, candidate := range []string{dest, dest + ".gz"} {
			if _, err := os.Lstat(candidate); err == nil {
				continue next
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		return os.Rename(path, dest)
	}
}

// schedule 合并压缩期间的清理请求，每个日志器最多有一个后台任务。
func (w *rollingLog) schedule() {
	if w.done != nil {
		w.pending = true
		return
	}
	w.done = make(chan struct{})
	go func() {
		for {
			tidyLogs(w.path)
			w.mu.Lock()
			if !w.pending {
				close(w.done)
				w.done = nil
				w.mu.Unlock()
				return
			}
			w.pending = false
			w.mu.Unlock()
		}
	}()
}

// tidyLogs 按文件名中的日期倒序保留三份一年内的日志，同名的原件和压缩件只计一次。
func tidyLogs(path string) {
	dir, name := filepath.Dir(path), filepath.Base(path)
	ext := filepath.Ext(name)
	prefix := strings.TrimSuffix(name, ext) + "-"
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-365 * 24 * time.Hour)
	var raw []string
	count, last := 0, ""
	for i := len(files) - 1; i >= 0; i-- {
		entry := files[i]
		rest, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || !entry.Type().IsRegular() || len(rest) < len(backupStamp) {
			continue
		}
		stamp, suffix := rest[:len(backupStamp)], rest[len(backupStamp):]
		if suffix != ext && suffix != ext+".gz" {
			continue
		}
		t, err := time.Parse(backupStamp, stamp)
		if err != nil {
			continue
		}
		if stamp != last {
			count++
			last = stamp
		}
		file := filepath.Join(dir, entry.Name())
		if count > 3 || t.Before(cutoff) {
			os.Remove(file)
		} else if !strings.HasSuffix(file, ".gz") {
			raw = append(raw, file)
		}
	}
	// 先释放过期文件占用的空间，压缩时仍需同时保留原件。
	for _, file := range raw {
		compressLog(file)
	}
}

// compressLog 完整写出 gzip 后才替换压缩件。失败时保留原件供下次清理重试。
func compressLog(path string) {
	dir, err := os.MkdirTemp(filepath.Dir(path), ".log-*")
	if err != nil {
		return
	}
	defer os.Remove(dir)
	tmp := filepath.Join(dir, "data")
	defer os.Remove(tmp)
	src, err := os.Open(path)
	if err != nil {
		return
	}
	// Windows 上必须先关闭源文件再删除。写入和关闭任一失败时均可重试。
	err = writeGzip(src, tmp)
	if src.Close() == nil && err == nil && os.Rename(tmp, path+".gz") == nil {
		os.Remove(path)
	}
}

// writeGzip 压缩日志并检查 gzip 尾部和目标文件的写入错误。
func writeGzip(src *os.File, path string) error {
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := newLogFile(path, info)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(dst)
	_, err = io.Copy(z, src)
	return errors.Join(err, z.Close(), dst.Close())
}
