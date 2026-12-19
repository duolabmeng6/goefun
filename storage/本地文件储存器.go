package storage

import (
	"sync"

	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/text"
)

// 本地文件储存器 将键映射到根目录下的文件路径。
type 本地文件储存器 struct {
	互斥锁  sync.Mutex
	存储路径 string
}

// New本地文件储存器 创建在指定目录下读写文件的后端，空目录参数使用 ./storage/。目录末尾自动补斜线。
//
// 返回类型未导出，包外可用短变量声明接收并直接调用 Put、Get 等方法。键名与目录直接拼接，仅传入受控的相对路径。
func New本地文件储存器(存储路径 string) *本地文件储存器 {
	//存储路径 是否为空 为空则使用默认路径 ./storage/
	if 存储路径 == "" {
		存储路径 = "./storage/"
	}
	//检查路径后缀是否有 / 如果没有则加上
	if text.E取文本右边(存储路径, 1) != "/" {
		存储路径 = 存储路径 + "/"
	}

	return &本地文件储存器{
		互斥锁:  sync.Mutex{},
		存储路径: 存储路径,
	}
}

// Put 将内容转为字节后写入根目录下的指定文件，已有文件会被覆盖。写入失败返回错误。
func (fc *本地文件储存器) Put(key string, data interface{}) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return file.E写到文件(fc.存储路径+key, convert.E到字节集(data))
}

// Get 读取指定文件并返回内容。底层读取错误不会传出，本方法的 error 始终为 nil。
func (fc *本地文件储存器) Get(key string) ([]byte, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	数据 := file.E读入文件(fc.存储路径 + key)
	return 数据, nil
}

// Delete 删除指定文件并返回文件系统错误。
func (fc *本地文件储存器) Delete(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return file.E删除文件(fc.存储路径 + key)
}

// Move 移动本地文件。成功时返回 true，失败时返回 false 和文件系统错误。
func (fc *本地文件储存器) Move(key string, tokey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	err := file.E移动文件(fc.存储路径+key, fc.存储路径+tokey)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Copy 复制本地文件，成功返回 true。目标已存在且更长时可能保留尾部旧内容。
func (fc *本地文件储存器) Copy(key string, tokey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	err := file.E复制文件(fc.存储路径+key, fc.存储路径+tokey)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Exists 检查文件是否存在。仅用布尔值表示结果，error 始终为 nil。
func (fc *本地文件储存器) Exists(key string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return file.E文件是否存在(fc.存储路径 + key), nil
}

// Size 返回文件字节数。获取文件状态失败时返回 -1 和 nil。
func (fc *本地文件储存器) Size(key string) (int64, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return file.E取文件尺寸(fc.存储路径 + key), nil
}

// List 列出指定目录的直接子文件名，不递归也不含路径。读取目录失败时返回错误。
func (fc *本地文件储存器) List(key string) ([]string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 枚举文件
	文件列表 := []string{}
	err := file.E文件枚举(fc.存储路径+key, "", &文件列表, false, false)
	if err != nil {
		return nil, err
	}

	return 文件列表, nil
}

// MimeType 读取文件开头的固定大小缓冲区推测 MIME 类型。空文件或读取失败时返回空串和 nil，短文本可能被识别为二进制。
func (fc *本地文件储存器) MimeType(key string) (string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return file.E取文件Mime(fc.存储路径 + key), nil
}
