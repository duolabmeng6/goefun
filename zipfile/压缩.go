package zipfile

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// inputPath 优先从工作目录读取，找不到相对路径时再检查程序目录和开发环境中的主包目录。
func inputPath(name string) (string, os.FileInfo, error) {
	root, err := filepath.Abs(name)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(root)
	if !os.IsNotExist(err) || filepath.IsAbs(name) {
		return root, info, err
	}
	if exe, e := os.Executable(); e == nil {
		if p := filepath.Join(filepath.Dir(exe), name); p != root {
			if i, e := os.Stat(p); e == nil {
				return p, i, nil
			}
		}
	}
	for skip := 1; ; skip++ {
		pc, file, _, ok := runtime.Caller(skip)
		if !ok {
			break
		}
		if fn := runtime.FuncForPC(pc); fn != nil && strings.HasPrefix(fn.Name(), "main.") && filepath.IsAbs(file) {
			p := filepath.Join(filepath.Dir(file), name)
			if i, e := os.Stat(p); e == nil {
				return p, i, nil
			}
			break
		}
	}
	return "", nil, err
}

// zipEntry 保存待写入的路径和跟随符号链接取得的文件信息。
type zipEntry struct {
	name string
	info os.FileInfo
}

// scanDir 收集目录内容，允许不同路径引用同一目录，但拒绝指向祖先的循环链接。
func scanDir(entries *[]zipEntry, dir string, ancestors []os.FileInfo) error {
	items, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, item := range items {
		name := filepath.Join(dir, item.Name())
		info, err := os.Stat(name)
		if err != nil {
			return err
		}
		*entries = append(*entries, zipEntry{name, info})
		if info.IsDir() {
			for _, parent := range ancestors {
				if os.SameFile(info, parent) {
					return fmt.Errorf("ZIP 目录循环引用 %q", name)
				}
			}
			if err := scanDir(entries, name, append(ancestors, info)); err != nil {
				return err
			}
		}
	}
	return nil
}

// archive 保存本次归档的输出位置和各成员共用的复制缓冲区。
type archive struct {
	*zip.Writer
	output os.FileInfo
	target string
	buf    []byte
}

// addPath 将单个输入按路径排序后写入，保持多个输入的先后顺序。
func (a *archive) addPath(name, prefix string) error {
	root, info, err := inputPath(name)
	if err != nil {
		return err
	}
	prefix = strings.TrimRight(prefix, "\\/")
	var entries []zipEntry
	if info.IsDir() {
		if prefix == "" {
			prefix = filepath.Base(root)
		} else {
			prefix += "/"
		}
		if err := scanDir(&entries, root, []os.FileInfo{info}); err != nil {
			return err
		}
		slices.SortFunc(entries, func(a, b zipEntry) int { return strings.Compare(a.name, b.name) })
	} else {
		entries = []zipEntry{{root, info}}
	}
	prefix = strings.ReplaceAll(prefix, "//", "/")
	for _, entry := range entries {
		if info.IsDir() && entry.name == a.target || os.SameFile(entry.info, a.output) {
			continue
		}
		// 显式前缀与子目录之间沿用双斜杠，确保历史归档成员名不变。
		dir := prefix
		if info.IsDir() {
			dir += filepath.Dir(entry.name[len(root):])
		}
		dir = strings.TrimRight(strings.ReplaceAll(dir, "\\", "/"), "/")
		if err := a.write(entry, dir); err != nil {
			return err
		}
	}
	return nil
}

// write 保存成员名、时间和权限，普通文件使用 Deflate 压缩。
func (a *archive) write(e zipEntry, dir string) error {
	h, err := zip.FileInfoHeader(e.info)
	if err != nil {
		return err
	}
	if dir != "" {
		h.Name = dir + "/" + h.Name
	}
	if e.info.IsDir() {
		h.Name += "/"
		_, err = a.CreateHeader(h)
		return err
	}
	if !e.info.Mode().IsRegular() {
		return fmt.Errorf("ZIP 不支持特殊文件 %q", e.name)
	}
	src, err := os.Open(e.name)
	if err != nil {
		return err
	}
	defer src.Close()
	h.Method = zip.Deflate
	dst, err := a.CreateHeader(h)
	if err != nil {
		return err
	}
	// 隐藏文件的 WriteTo，避免它在回退到普通读取时为每个成员重新分配缓冲区。
	if a.buf == nil {
		a.buf = make([]byte, 32<<10)
	}
	_, err = io.CopyBuffer(dst, struct{ io.Reader }{src}, a.buf)
	return err
}
