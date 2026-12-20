// Package fsdisk 把 go-filesystem 的磁盘接到 GoEfun 的中文文件储存接口。
// 这是一个要求 Go 1.27.5 或更高版本的独立模块。可直接使用 [New本地磁盘]，
// 或用 [New] 和 [FromManager] 复用已经配置的网络磁盘、只读磁盘和目录范围。
package fsdisk

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"

	"github.com/duolabmeng6/go-filesystem"
	"github.com/duolabmeng6/go-filesystem/local"
	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/storage"
)

// E文件系统储存器 绑定一个 go-filesystem 磁盘。使用 [New]、[New本地磁盘] 或 [FromManager] 构造。
// 并发支持和底层资源的生命周期由驱动决定。文件键使用斜线分隔的相对路径。
type E文件系统储存器 struct {
	disk *filesystem.Disk
	ctx  context.Context
}

var _ storage.E文件储存接口 = (*E文件系统储存器)(nil)

// isNil 识别装入接口后仍为空指针的驱动、上下文或读取器。
func isNil(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan:
		return r.IsNil()
	}
	return false
}

// New 将已配置的磁盘包装为 [storage.E文件储存接口]。保留磁盘上的只读限制、路径前缀和原始错误。
func New(disk *filesystem.Disk) (*E文件系统储存器, error) {
	if disk == nil || isNil(disk.Adapter()) {
		return nil, filesystem.ErrDiskNotFound
	}
	return &E文件系统储存器{disk: disk, ctx: context.Background()}, nil
}

// New本地磁盘 创建或打开指定目录，按 go-filesystem 本地驱动的默认私有权限写入。
// root 必须明确指定。应使用可信、独占的目录，不允许其他进程替换根目录。
func New本地磁盘(root string) (*E文件系统储存器, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("%w，必须指定本地根目录", filesystem.ErrInvalidPath)
	}
	disk, err := local.NewDisk(local.Config{Root: root})
	if err != nil {
		return nil, err
	}
	return New(disk)
}

// FromManager 从管理器选择一个命名磁盘。空名称选择默认磁盘。管理器后续替换磁盘不会改变本次绑定。
func FromManager(manager *filesystem.Manager, name string) (*E文件系统储存器, error) {
	if manager == nil {
		return nil, filesystem.ErrDiskNotFound
	}
	var disk *filesystem.Disk
	var err error
	if name == "" {
		disk, err = manager.DefaultDisk()
	} else {
		disk, err = manager.Disk(name)
	}
	if err != nil {
		return nil, err
	}
	return New(disk)
}

// E取磁盘 返回原始磁盘，用于 Open、ListPage、URL、分片上传等驱动特有的调用。
// 未初始化时返回 nil。使用原始磁盘的方法需要显式传入上下文。
func (d *E文件系统储存器) E取磁盘() *filesystem.Disk {
	if d == nil {
		return nil
	}
	return d.disk
}

// WithContext 返回仅供本次请求使用的副本，原实例的上下文不变。ctx 不能为空。
// 不要将带请求期限的副本长期注册到共享的储存器列表。
func (d *E文件系统储存器) WithContext(ctx context.Context) (*E文件系统储存器, error) {
	if d.E取磁盘() == nil {
		return nil, filesystem.ErrDiskNotFound
	}
	if isNil(ctx) {
		return nil, fmt.Errorf("fsdisk 的上下文不能为空")
	}
	return &E文件系统储存器{disk: d.disk, ctx: ctx}, nil
}

// ready 在调用驱动及读取输入之前检查磁盘和上下文。
func (d *E文件系统储存器) ready() error {
	if d.E取磁盘() == nil {
		return filesystem.ErrDiskNotFound
	}
	return d.ctx.Err()
}

// Put 将内容写入文件。字符串、字节集和带 Bytes 方法的值沿用 [convert.E到字节集] 的规则。
// 其他 io.Reader 从当前位置流式读取，调用方负责关闭。其余值按 GoEfun 的字节转换规则保存。
func (d *E文件系统储存器) Put(key string, data any) error {
	if err := d.ready(); err != nil {
		return err
	}
	switch v := data.(type) {
	case interface{ Bytes() []byte }:
		if isNil(v) {
			return fmt.Errorf("fsdisk 的字节来源不能为空")
		}
	case io.Reader:
		if isNil(v) {
			return fmt.Errorf("fsdisk 的读取器不能为空")
		}
		return d.disk.Write(d.ctx, key, v)
	}
	return d.disk.Put(d.ctx, key, convert.E到字节集(data))
}

// Get 读取文件的所有内容。大文件可通过 [E文件系统储存器.E取磁盘] 调用 Open，并自行关闭返回的流。
func (d *E文件系统储存器) Get(key string) ([]byte, error) {
	if err := d.ready(); err != nil {
		return nil, err
	}
	return d.disk.Get(d.ctx, key)
}

// Delete 删除一个文件，保留上游驱动对文件缺失和只读磁盘的错误语义。
func (d *E文件系统储存器) Delete(key string) error {
	if err := d.ready(); err != nil {
		return err
	}
	return d.disk.Delete(d.ctx, key)
}

// transfer 拒绝同键和整目录操作，避免驱动回退到复制后删除时误删源文件。
func (d *E文件系统储存器) transfer(src, dst string, move bool) (bool, error) {
	if err := d.ready(); err != nil {
		return false, err
	}
	if src == dst || dst == "" {
		return false, fmt.Errorf("%w，必须指定不同的目标键", filesystem.ErrInvalidPath)
	}
	if _, err := filesystem.NormalizePath(dst); err != nil {
		return false, err
	}
	info, err := d.disk.Stat(d.ctx, src)
	if err != nil {
		return false, err
	}
	if info.IsDir {
		return false, fmt.Errorf("%w，文件操作不接受目录", filesystem.ErrInvalidPath)
	}
	if move {
		err = d.disk.Move(d.ctx, src, dst)
	} else {
		err = d.disk.Copy(d.ctx, src, dst)
	}
	return err == nil, err
}

// Move 移动单个文件。仅在操作完整成功时返回 true。非原子移动失败后可能同时存在两份文件。
func (d *E文件系统储存器) Move(src, dst string) (bool, error) {
	return d.transfer(src, dst, true)
}

// Copy 复制单个文件。仅在复制成功时返回 true，目标覆盖规则由驱动决定。
func (d *E文件系统储存器) Copy(src, dst string) (bool, error) {
	return d.transfer(src, dst, false)
}

// Exists 检查文件或目录是否存在，权限和网络错误与文件缺失分开返回。
func (d *E文件系统储存器) Exists(key string) (bool, error) {
	if err := d.ready(); err != nil {
		return false, err
	}
	return d.disk.Exists(d.ctx, key)
}

// Size 获取文件字节数，查询失败时返回 -1 和原始错误。
func (d *E文件系统储存器) Size(key string) (int64, error) {
	if err := d.ready(); err != nil {
		return -1, err
	}
	n, err := d.disk.Size(d.ctx, key)
	if err != nil {
		return -1, err
	}
	return n, nil
}

// List 读取当前目录的全部分页，返回按键排序、可直接传给 Get 的完整相对文件键。
// 空字符串表示根目录。结果不含目录和下层文件。中途失败时不返回不完整的文件列表。
func (d *E文件系统储存器) List(dir string) ([]string, error) {
	if err := d.ready(); err != nil {
		return nil, err
	}
	keys, err := d.disk.Files(d.ctx, dir)
	if err != nil {
		return nil, err
	}
	sort.Strings(keys)
	return keys, nil
}

// MimeType 获取驱动报告或根据文件开头识别的 MIME 类型。
func (d *E文件系统储存器) MimeType(key string) (string, error) {
	if err := d.ready(); err != nil {
		return "", err
	}
	return d.disk.MimeType(d.ctx, key)
}
