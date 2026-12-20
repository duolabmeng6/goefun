package cache

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"

	"github.com/duolabmeng6/goefun/v3/internal/cachedata"
)

// ErrNotFound 表示管理器读取的键不存在或已过期。自定义后端可以返回或包装这个错误。
var ErrNotFound = cachedata.ErrNotFound

// ErrStorageNotFound 表示未注册所选缓存器，可用 [errors.Is] 判断。
var ErrStorageNotFound = errors.New("未注册缓存器")

// E缓存管理器 按名称选择后端。通过 [New缓存管理器] 创建，注册和选择可并发使用。
// 后端的并发安全由其实现保证，数据库和 Redis 连接由注册方负责关闭。
type E缓存管理器 struct {
	stores *sync.Map
	name   string
}

// New缓存管理器 创建独立的注册表，默认名称为空时使用 "file"。
// 使用前通过 [E缓存管理器.SetStorage] 注册后端，不会自动创建文件或连接数据库。
func New缓存管理器(默认名称 string) *E缓存管理器 {
	if 默认名称 == "" {
		默认名称 = "file"
	}
	return &E缓存管理器{stores: new(sync.Map), name: 默认名称}
}

// SetStorage 注册或替换指定名称的后端。名称不能为空，后端不能为 nil。
// 已经选择该名称的管理器也会看到替换结果。正在进行的操作仍可使用原后端。
func (m *E缓存管理器) SetStorage(name string, store E缓存接口) error {
	if m.stores == nil {
		return errors.New("请用 New缓存管理器 创建缓存管理器")
	}
	if name == "" {
		return errors.New("缓存器名称不能为空")
	}
	v := reflect.ValueOf(store)
	switch v.Kind() {
	case reflect.Invalid:
		return errors.New("缓存器不能为空")
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return errors.New("缓存器不能为空")
		}
	}
	m.stores.Store(name, store)
	return nil
}

// GetStorage 返回使用指定名称的管理器。两者共享注册表，原管理器的选择保持不变。
// 每次读写时才查找后端，未注册时返回可匹配 [ErrStorageNotFound] 的错误。
func (m *E缓存管理器) GetStorage(name string) *E缓存管理器 {
	return &E缓存管理器{stores: m.stores, name: name}
}

// backend 为本次操作选定一个后端，不在注册表锁内调用后端。
func (m *E缓存管理器) backend() (E缓存接口, error) {
	if m.stores != nil {
		if store, ok := m.stores.Load(m.name); ok {
			return store.(E缓存接口), nil
		}
	}
	return nil, fmt.Errorf("%w %q", ErrStorageNotFound, m.name)
}

// Set 写入或覆盖键值，可选的有效期按秒计。省略或传 0 表示不过期，负数或多个秒数返回错误。
//
// 不过期时优先调用后端的 SetForever(key string, value any) error。
// 仅实现 [E缓存接口] 的后端会收到 [math.MaxInt64] 秒，内置后端将到期时间限制在 int64 上限。
func (m *E缓存管理器) Set(key string, value any, seconds ...int64) error {
	if len(seconds) > 1 || len(seconds) == 1 && seconds[0] < 0 {
		return errors.New("有效期只能指定一个非负秒数")
	}
	store, err := m.backend()
	if err != nil {
		return err
	}
	if len(seconds) == 1 && seconds[0] > 0 {
		return store.Set(key, value, seconds[0])
	}
	if permanent, ok := store.(interface{ SetForever(string, any) error }); ok {
		return permanent.SetForever(key, value)
	}
	return store.Set(key, value, math.MaxInt64)
}

// isMiss 识别通用错误和后端特有的缺失信号，不根据错误文字判断。
func isMiss(store E缓存接口, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, cachedata.ErrExpired) {
		return true
	}
	checker, ok := store.(interface{ IsMiss(error) bool })
	return ok && checker.IsMiss(err)
}

// Get 读取键值。缺失或过期时返回 [ErrNotFound]，命中已保存的 nil 时返回 nil 和 nil。
// 连接、权限和解码错误由后端原样返回。
func (m *E缓存管理器) Get(key string) (any, error) {
	store, err := m.backend()
	if err != nil {
		return nil, err
	}
	value, err := store.Get(key)
	if isMiss(store, err) {
		return nil, ErrNotFound
	}
	return value, err
}

// Exists 读取并检查键。缺失或过期时返回 false 和 nil，存入 nil 也算命中。读取故障返回错误。
func (m *E缓存管理器) Exists(key string) (bool, error) {
	_, err := m.Get(key)
	if err == ErrNotFound {
		return false, nil
	}
	return err == nil, err
}

// Delete 删除指定键。键已不存在时也成功，其他错误原样返回。
func (m *E缓存管理器) Delete(key string) error {
	store, err := m.backend()
	if err != nil {
		return err
	}
	err = store.Del(key)
	if isMiss(store, err) {
		return nil
	}
	return err
}

// E设置缓存器 按名称注册或替换后端，参见 [E缓存管理器.SetStorage]。
func (m *E缓存管理器) E设置缓存器(名称 string, 后端 E缓存接口) error {
	return m.SetStorage(名称, 后端)
}

// E取缓存器 选择指定名称的后端，保留原管理器的选择，参见 [E缓存管理器.GetStorage]。
func (m *E缓存管理器) E取缓存器(名称 string) *E缓存管理器 {
	return m.GetStorage(名称)
}

// E设置值 保存键值。有效期按秒计，省略或传 0 表示不过期，参见 [E缓存管理器.Set]。
func (m *E缓存管理器) E设置值(键 string, 值 any, 有效期秒数 ...int64) error {
	return m.Set(键, 值, 有效期秒数...)
}

// E取值 读取键值。缺失或过期时返回 [ErrNotFound]，参见 [E缓存管理器.Get]。
func (m *E缓存管理器) E取值(键 string) (any, error) { return m.Get(键) }

// E是否存在 判断键是否命中，读取故障通过错误返回，参见 [E缓存管理器.Exists]。
func (m *E缓存管理器) E是否存在(键 string) (bool, error) { return m.Exists(键) }

// E删除 删除键，重复删除也成功，参见 [E缓存管理器.Delete]。
func (m *E缓存管理器) E删除(键 string) error { return m.Delete(键) }
