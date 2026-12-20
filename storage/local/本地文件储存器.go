// Package local 在受控的本地目录中保存文件。键使用斜线分隔的相对路径。
// 应由应用独占根目录，避免其他进程在检查后替换路径。
package local

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/file"
)

// E本地文件储存器 将相对键映射到指定目录下的普通文件。使用 [New本地文件储存器] 创建。
type E本地文件储存器 struct {
	mu   sync.Mutex
	root string
}

// New本地文件储存器 指定文件根目录。空目录参数使用工作目录下的 storage 子目录。
// 支持多级键，拒绝绝对路径、父目录分量和根目录下的符号链接。
func New本地文件储存器(存储路径 string) *E本地文件储存器 {
	if 存储路径 == "" {
		存储路径 = "storage"
	}
	return &E本地文件储存器{root: filepath.Clean(存储路径)}
}

// path 验证键的每个现有分量再拼接本地路径，空键仅可用于列出根目录。
func (d *E本地文件储存器) path(key string, list bool) (string, error) {
	if list {
		key = strings.TrimSuffix(key, "/")
		if key == "" || key == "." {
			return d.root, nil
		}
	}
	if !fs.ValidPath(key) || key == "." || !filepath.IsLocal(key) || strings.ContainsAny(key, "\\:") {
		return "", fs.ErrInvalid
	}
	path := d.root
	parts := strings.Split(key, "/")
	for i, part := range parts {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		// 中间分量和列表目标必须为目录，读写目标必须为普通文件。
		if list || i < len(parts)-1 {
			if !info.IsDir() {
				return "", fs.ErrInvalid
			}
		} else if !info.Mode().IsRegular() {
			return "", fs.ErrInvalid
		}
	}
	return path, nil
}

// Put 保存值的字节表示，必要时创建父目录。已有文件会被覆盖。
func (d *E本地文件储存器) Put(key string, data any) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, false)
	if err != nil {
		return err
	}
	return file.E写到文件(path, convert.E到字节集(data))
}

// Get 读取整个文件，文件缺失或不可读时返回错误。
func (d *E本地文件储存器) Get(key string) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, false)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Delete 删除文件并返回文件系统错误。
func (d *E本地文件储存器) Delete(key string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, false)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// Move 将源文件移动到已有目录中的目标位置，覆盖规则由操作系统决定。
func (d *E本地文件储存器) Move(key, tokey string) (bool, error) {
	return d.transfer(key, tokey, file.E移动文件)
}

// Copy 将源文件完整复制到已有目录中的目标位置，同名文件会被覆盖。
func (d *E本地文件储存器) Copy(key, tokey string) (bool, error) {
	return d.transfer(key, tokey, file.E复制文件)
}

// transfer 验证源和目标键，再对相应路径执行复制或移动。
func (d *E本地文件储存器) transfer(key, tokey string, op func(string, string) error) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	src, err := d.path(key, false)
	if err != nil {
		return false, err
	}
	dst, err := d.path(tokey, false)
	if err != nil {
		return false, err
	}
	err = op(src, dst)
	return err == nil, err
}

// Exists 检查文件是否存在，文件缺失返回 false 和 nil，其他错误原样返回。
func (d *E本地文件储存器) Exists(key string) (bool, error) {
	_, err := d.Size(key)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// Size 返回文件字节数。文件缺失或无法读取状态时返回 -1 和错误。
func (d *E本地文件储存器) Size(key string) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, false)
	if err != nil {
		return -1, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return -1, err
	}
	return st.Size(), nil
}

// List 列出目录中普通文件的文件名，按文件名排序。空键列出根目录，不递归。
func (d *E本地文件储存器) List(key string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, true)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// MimeType 通过文件开头最多 512 字节识别媒体类型，空文件返回空串，无法读取时返回错误。
func (d *E本地文件储存器) MimeType(key string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	path, err := d.path(key, false)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 512))
	if err != nil || len(data) == 0 {
		return "", err
	}
	return http.DetectContentType(data), nil
}
