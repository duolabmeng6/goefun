package cachedata

import (
	"reflect"
	"sync"
)

// Reader 读取给定后端中的原始数值。注册表按类型保存同一个指针，使同一后端的包装值仍可比较。
type Reader struct {
	// Get 的第一个参数须为登记时声明的具体后端。
	Get func(any, string) (any, error)
}

// readers 只登记内置后端，包装类型可能重写 Get，不继承这里的读法。
var readers sync.Map

// Register 在 JSON 后端初始化时登记整数读法。
func Register[T any](read func(T, string, bool) (any, error)) {
	fn := func(store any, key string) (any, error) { return read(store.(T), key, true) }
	readers.Store(reflect.TypeFor[T](), &Reader{Get: fn})
}

// Lookup 返回内置后端的整数读法。其他后端返回 nil。
func Lookup(store any) *Reader {
	v, _ := readers.Load(reflect.TypeOf(store))
	fn, _ := v.(*Reader)
	return fn
}
