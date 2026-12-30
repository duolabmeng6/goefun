package logging

import (
	"bufio"
	"compress/gzip"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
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
	t := time.Now().UTC().Truncate(time.Millisecond)
	// 清理可能已经释放了较早的文件名。重启后也要从最后一份备份继续。
	for last := range logBackups(path) {
		if !last.Before(t) {
			t = last.Add(time.Millisecond)
		}
		break
	}
next:
	for ; t.Year() <= 9999; t = t.Add(time.Millisecond) {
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
	return errors.New("日志轮换时间超出文件名范围")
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

// logBackups 按文件名时间从新到旧列出本日志的普通文件，忽略目录和符号链接。
func logBackups(path string) iter.Seq2[time.Time, string] {
	return func(yield func(time.Time, string) bool) {
		dir, name := filepath.Dir(path), filepath.Base(path)
		ext := filepath.Ext(name)
		prefix := strings.TrimSuffix(name, ext) + "-"
		files, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, entry := range slices.Backward(files) {
			rest, ok := strings.CutPrefix(entry.Name(), prefix)
			if !ok || !entry.Type().IsRegular() || len(rest) < len(backupStamp) {
				continue
			}
			stamp, suffix := rest[:len(backupStamp)], rest[len(backupStamp):]
			if suffix != ext && suffix != ext+".gz" {
				continue
			}
			if t, err := time.Parse(backupStamp, stamp); err == nil && !yield(t, filepath.Join(dir, entry.Name())) {
				return
			}
		}
	}
}

// tidyLogs 按文件名中的日期倒序保留三份一年内的日志，同名的原件和压缩件只计一次。
func tidyLogs(path string) {
	cutoff := time.Now().Add(-365 * 24 * time.Hour)
	gz := filepath.Ext(path) + ".gz"
	var raw []string
	var last time.Time
	count := 0
	for t, file := range logBackups(path) {
		if t != last {
			count++
			last = t
		}
		if count > 3 || t.Before(cutoff) {
			os.Remove(file)
		} else if !strings.HasSuffix(file, gz) {
			raw = append(raw, file)
		}
	}
	// 先释放过期文件占用的空间，压缩时仍需同时保留原件。
	for _, file := range raw {
		compressLog(file)
	}
}

// compressLog 只补压缺失的备份。若同一时刻已有压缩件，保留两份内容直至过期。
func compressLog(path string) {
	archive := path + ".gz"
	if _, err := os.Lstat(archive); !os.IsNotExist(err) {
		return
	}
	src, err := os.Open(path)
	if err != nil {
		return
	}
	info, err := src.Stat()
	if err != nil {
		src.Close()
		return
	}
	// 独占创建同目录的临时文件。Windows 上删除原件前要先关闭文件。
	tmp := filepath.Join(filepath.Dir(path), ".log-"+rand.Text())
	dst, err := newLogFile(tmp, info)
	if err != nil {
		src.Close()
		return
	}

	w := archiveWriters.Get().(*archiveWriter)
	w.dst.Reset(dst)
	w.z.Reset(w.dst)
	// 隐去文件的 WriteTo，让 io.CopyBuffer 使用上面的可复用缓冲。
	_, err = io.CopyBuffer(w.z, struct{ io.Reader }{src}, w.buf[:])
	err = errors.Join(err, src.Close(), w.z.Close(), w.dst.Flush(), dst.Close())
	w.dst.Reset(io.Discard)
	archiveWriters.Put(w)
	if err == nil && publishLog(tmp, archive) {
		os.Remove(path)
	}
	os.Remove(tmp)
}

// publishLog 优先用硬链接避免覆盖压缩期间出现的备份。不支持硬链接时，按单写者约定复查后改名。
func publishLog(tmp, archive string) bool {
	if os.Link(tmp, archive) == nil {
		return true
	}
	_, err := os.Lstat(archive)
	return os.IsNotExist(err) && os.Rename(tmp, archive) == nil
}

// archiveWriter 每个清理任务独占读写缓冲和压缩器。归还前解除对输出文件的引用。
type archiveWriter struct {
	buf [32 << 10]byte
	dst *bufio.Writer
	z   *gzip.Writer
}

var archiveWriters = sync.Pool{New: func() any {
	return &archiveWriter{dst: bufio.NewWriterSize(io.Discard, 64<<10), z: gzip.NewWriter(io.Discard)}
}}
