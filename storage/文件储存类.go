// Package storage 提供按名称选择后端的文件及对象存储接口。
//
// 通过 [New文件储存类] 和 [E文件储存类.E设置储存器] 注册实际使用的后端。
// 本地目录、阿里云 OSS、七牛 KODO 分别由 local、oss、qiniu 子包提供。
package storage

import (
	"fmt"
	"sync"
)

// E文件储存类 保存后端注册表和当前选择。用 [New文件储存类] 构造。
type E文件储存类 struct {
	disks *sync.Map
	name  string
}

// New文件储存类 创建后端注册表，默认使用指定的名称。未注册后端时访问文件将返回错误。
func New文件储存类(默认储存器 string) *E文件储存类 {
	return &E文件储存类{disks: new(sync.Map), name: 默认储存器}
}

// E设置储存器 按名称注册或替换后端，返回同一实例。共享此注册表的其他选择器也会看到更新。
// 传入 nil 可取消注册。后端的资源由调用者管理。
func (c *E文件储存类) E设置储存器(储存器名称 string, disk E文件储存接口) *E文件储存类 {
	if disk == nil {
		c.disks.Delete(储存器名称)
	} else {
		c.disks.Store(储存器名称, disk)
	}
	return c
}

// Disk 返回选择指定名称的新实例，与原实例共享注册表。选择不会改变原实例。
func (c *E文件储存类) Disk(储存器名称 string) *E文件储存类 {
	return &E文件储存类{disks: c.disks, name: 储存器名称}
}

// E储存器 返回选择指定名称的新实例，行为与 [E文件储存类.Disk] 一致。
func (c *E文件储存类) E储存器(储存器名称 string) *E文件储存类 {
	return c.Disk(储存器名称)
}

// getDisk 解析本次请求的后端。没有注册时返回包含名称的错误。
func (c *E文件储存类) getDisk() (E文件储存接口, error) {
	if c.disks != nil {
		if disk, ok := c.disks.Load(c.name); ok {
			return disk.(E文件储存接口), nil
		}
	}
	return nil, fmt.Errorf("没有设置储存器 %q", c.name)
}

// Put 通过当前后端将值写入指定键，返回后端写入错误。
func (c *E文件储存类) Put(key string, value interface{}) error {
	disk, err := c.getDisk()
	if err != nil {
		return err
	}
	return disk.Put(key, value)
}

// Get 通过当前后端读取指定键的内容，错误处理取决于所选后端。
func (c *E文件储存类) Get(key string) ([]byte, error) {
	disk, err := c.getDisk()
	if err != nil {
		return nil, err
	}
	return disk.Get(key)
}

// Delete 通过当前后端删除指定键并返回后端错误。
func (c *E文件储存类) Delete(key string) error {
	disk, err := c.getDisk()
	if err != nil {
		return err
	}
	return disk.Delete(key)
}

// Move 通过当前后端将源键移动到目标键，返回是否成功及可能的错误。
func (c *E文件储存类) Move(key string, tokey string) (bool, error) {
	disk, err := c.getDisk()
	if err != nil {
		return false, err
	}
	return disk.Move(key, tokey)
}

// Copy 通过当前后端把源键复制到目标键，返回是否成功及可能的错误。
func (c *E文件储存类) Copy(key string, tokey string) (bool, error) {
	disk, err := c.getDisk()
	if err != nil {
		return false, err
	}
	return disk.Copy(key, tokey)
}

// Exists 通过当前后端查询指定键是否存在，需先检查后端错误。
func (c *E文件储存类) Exists(key string) (bool, error) {
	disk, err := c.getDisk()
	if err != nil {
		return false, err
	}
	return disk.Exists(key)
}

// Size 通过当前后端获取指定键的字节数。错误和缺失时的返回值由后端决定。
func (c *E文件储存类) Size(key string) (int64, error) {
	disk, err := c.getDisk()
	if err != nil {
		return -1, err
	}
	return disk.Size(key)
}

// List 通过当前后端按目录或对象前缀列出键名，范围与分页由后端决定。
func (c *E文件储存类) List(key string) ([]string, error) {
	disk, err := c.getDisk()
	if err != nil {
		return nil, err
	}
	return disk.List(key)
}

// MimeType 通过当前后端获取后端报告或推测的 MIME 类型。
func (c *E文件储存类) MimeType(key string) (string, error) {
	disk, err := c.getDisk()
	if err != nil {
		return "", err
	}
	return disk.MimeType(key)
}

// E保存文件 委托已注册的当前后端将值写入指定键，返回后端写入错误。
func (c *E文件储存类) E保存文件(key string, value interface{}) error {
	return c.Put(key, value)
}

// E获取文件 委托已注册的当前后端读取指定键的内容，错误处理取决于所选后端。
func (c *E文件储存类) E获取文件(key string) ([]byte, error) {
	return c.Get(key)
}

// E删除文件 委托已注册的当前后端删除指定键并返回后端错误。
func (c *E文件储存类) E删除文件(key string) error {
	return c.Delete(key)
}

// E移动文件 委托已注册的当前后端将源键移动到目标键，返回是否成功及可能的错误。
func (c *E文件储存类) E移动文件(key string, tokey string) (bool, error) {
	return c.Move(key, tokey)
}

// E复制文件 委托已注册的当前后端把源键复制到目标键，返回是否成功及可能的错误。
func (c *E文件储存类) E复制文件(key string, tokey string) (bool, error) {
	return c.Copy(key, tokey)
}

// E文件是否存在 委托已注册的当前后端查询指定键是否存在，需先检查后端错误。
func (c *E文件储存类) E文件是否存在(key string) (bool, error) {
	return c.Exists(key)
}

// E获取文件大小 委托已注册的当前后端获取指定键的字节数。错误和缺失时的返回值由后端决定。
func (c *E文件储存类) E获取文件大小(key string) (int64, error) {
	return c.Size(key)
}

// E获取文件列表 委托已注册的当前后端按目录或对象前缀列出键名，范围与分页由后端决定。
func (c *E文件储存类) E获取文件列表(key string) ([]string, error) {
	return c.List(key)
}

// E获取文件类型 委托已注册的当前后端获取后端报告或推测的 MIME 类型。
func (c *E文件储存类) E获取文件类型(key string) (string, error) {
	return c.MimeType(key)
}
