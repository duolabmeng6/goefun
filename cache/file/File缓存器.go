package file

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
)

// File缓存器 用本地文件保存 JSON 记录。
type File缓存器 struct {
	互斥锁  sync.Mutex
	存储路径 string
}

// NewFile缓存器 创建一个以文件存储 JSON 的缓存。存储路径应为受控目录，键须是该目录下的单个文件名。
func NewFile缓存器(存储路径 string) *File缓存器 {
	return &File缓存器{
		存储路径: 存储路径,
	}
}

// Set 以 JSON 写入值和按秒计算的到期时间，覆盖同名文件。编码或写入失败返回错误。
func (fc *File缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径, err := fc.path(key)
	if err != nil {
		return err
	}
	内容, _, err := cachedata.Encode(value, 倒计时秒数)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(文件路径, os.O_WRONLY|os.O_CREATE, 0600)
	if errors.Is(err, os.ErrNotExist) {
		if err = os.MkdirAll(fc.存储路径, 0700); err != nil {
			return err
		}
		return os.WriteFile(文件路径, 内容, 0600)
	}
	if err != nil {
		return err
	}

	// 先覆盖，避免每次清空再扩展。按实际写入长度截尾，短写时也不能拼上旧内容。
	n, writeErr := f.Write(内容)
	trimErr := f.Truncate(int64(n))
	return cmp.Or(writeErr, trimErr, f.Close())
}

// Get 读取并解码缓存文件。未找到、数据损坏或过期时返回错误，过期时尝试删除文件。JSON 数字通常读作 float64。
func (fc *File缓存器) Get(key string) (interface{}, error) {
	return fc.read(key, false)
}

// init 只为本后端登记保留整数的读法。
func init() { cachedata.Register((*File缓存器).read) }

// read 只读取一次，在解码时选择是否保留整数。
func (fc *File缓存器) read(key string, exact bool) (any, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径, err := fc.path(key)
	if err != nil {
		return nil, err
	}
	内容, err := os.ReadFile(文件路径)
	if err != nil {
		return nil, err
	}
	if len(内容) == 0 {
		return nil, errors.New("缓存不存在")
	}
	v, err := cachedata.Read(内容, exact)
	if err == cachedata.ErrExpired {
		_ = os.Remove(文件路径)
	}
	return v, err
}

// IsMiss 判断缓存文件是否不存在或已过期。权限错误和 JSON 解码错误不算未命中。
func (fc *File缓存器) IsMiss(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, cachedata.ErrExpired)
}

// Del 删除键对应的文件并返回文件系统错误。请只传入可信文件名。
func (fc *File缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径, err := fc.path(key)
	if err != nil {
		return err
	}

	return os.Remove(文件路径)
}

// path 拒绝空目录、跨目录键和已有的非普通文件。调用者应独占缓存目录，避免路径检查后文件被替换。
func (fc *File缓存器) path(key string) (string, error) {
	if fc.存储路径 == "" || key == "." || !filepath.IsLocal(key) || strings.ContainsAny(key, "/\\:") {
		return "", errors.New("缓存目录或文件名无效")
	}
	path := filepath.Join(fc.存储路径, key)
	info, err := os.Lstat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err == nil && !info.Mode().IsRegular() {
		return "", errors.New("缓存目标不是普通文件")
	}
	return path, nil
}
