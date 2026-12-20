package zipfile

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// extract 按字面前缀筛选成员，分别检查原名与截取后的路径，避免前缀截出越界路径。
func extract(r *zip.Reader, root, prefix string) error {
	if root == "" {
		return os.ErrInvalid
	}
	root = filepath.Clean(root)
	if err := ensureDir(root, 0755); err != nil {
		return err
	}
	prefix = strings.ReplaceAll(prefix, "\\", "/")
	for _, f := range r.File {
		raw := strings.ReplaceAll(f.Name, "\\", "/")
		name, match := strings.CutPrefix(strings.Trim(raw, "/ \t\v\n\r\f\u0085\u00a0"), prefix)
		if !match {
			continue
		}
		name = strings.TrimLeft(name, "/")
		if !localPath(raw) || name != "" && !localPath(name) {
			return fmt.Errorf("%w: %q", zip.ErrInsecurePath, f.Name)
		}
		name = path.Clean(name)
		dir, mode := path.Dir(name), os.FileMode(0755)
		if f.Mode().IsDir() {
			// 一些归档的目录没有执行位，补上所有者执行位以便访问后续成员。
			dir, mode = name, f.Mode().Perm()|0100
		}
		target := root
		if dir != "." {
			for _, part := range strings.Split(dir, "/") {
				target = filepath.Join(target, part)
				if err := ensureDir(target, mode); err != nil {
					return err
				}
			}
		}
		if !f.Mode().IsDir() {
			if err := extractFile(f, filepath.Join(root, filepath.FromSlash(name))); err != nil {
				return err
			}
		}
	}
	return nil
}

// localPath 拒绝上级目录、绝对路径、盘符和当前平台的保留路径。
func localPath(name string) bool {
	return filepath.IsLocal(filepath.FromSlash(name)) &&
		!(len(name) > 1 && name[1] == ':') && !strings.Contains("/"+name+"/", "/../")
}

// ensureDir 检查目录本身而不跟随符号链接。父目录已存在时也要逐层检查解压路径。
func ensureDir(dir string, mode os.FileMode) error {
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		parent := filepath.Dir(dir)
		if parent == dir {
			return err
		}
		if err := ensureDir(parent, mode); err != nil {
			return err
		}
		return os.Mkdir(dir, mode)
	}
	if err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return fmt.Errorf("%w: %q", zip.ErrInsecurePath, dir)
	}
	return err
}

// extractFile 先在目标目录内写完并校验，再替换普通文件，避免截断原件或改写硬链接的另一端。
func extractFile(f *zip.File, target string) error {
	mode := f.Mode().Perm()
	if info, err := os.Lstat(target); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%w: %q", zip.ErrInsecurePath, target)
		}
		mode = info.Mode().Perm()
		if mode&0222 == 0 {
			return fmt.Errorf("%w: %q", os.ErrPermission, target)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	temp, err := os.MkdirTemp(filepath.Dir(target), ".zip-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp)
	name := filepath.Join(temp, "data")
	dst, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer os.Remove(name)
	_, err = io.Copy(dst, src)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, target)
}
