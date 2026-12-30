// Copyright (c) 2019 Ashley Jeffs
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

// Package jsondata 提供动态 JSON 节点的查询、修改和序列化。
//
// 路径可以按段指定，也可以使用点分路径或 JSON 指针。数组下标从 0 开始。
// 读取数字时注意解析器默认使用 float64。
package jsondata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/duolabmeng6/goefun/v2/convert"
)

var (
	// ErrOutOfBounds indicates an index was out of bounds.
	ErrOutOfBounds = errors.New("out of bounds")

	// ErrNotObjOrArray is returned when a target is not an object or array type
	// but needs to be for the intended operation.
	ErrNotObjOrArray = errors.New("not an object or array")

	// ErrNotObj is returned when a target is not an object but needs to be for
	// the intended operation.
	ErrNotObj = errors.New("not an object")

	// ErrInvalidQuery is returned when a seach query was not valid.
	ErrInvalidQuery = errors.New("invalid search query")

	// ErrNotArray is returned when a target is not an array but needs to be for
	// the intended operation.
	ErrNotArray = errors.New("not an array")

	// ErrPathCollision is returned when creating a path failed because an
	// element collided with an existing value.
	ErrPathCollision = errors.New("encountered value collision whilst building path")

	// ErrInvalidInputObj is returned when the input value was not a
	// map[string]interface{}.
	ErrInvalidInputObj = errors.New("invalid input object")

	// ErrInvalidInputText is returned when the input data could not be parsed.
	ErrInvalidInputText = errors.New("input text could not be parsed")

	// ErrNotFound is returned when a query leaf is not found.
	ErrNotFound = errors.New("field not found")

	// ErrInvalidPath is returned when the filepath was not valid.
	ErrInvalidPath = errors.New("invalid file path")

	// ErrInvalidBuffer is returned when the input buffer contained an invalid
	// JSON string.
	ErrInvalidBuffer = errors.New("input buffer contained invalid JSON")
)

// JSONPointerToSlice 将以 / 开头的 JSON 指针拆成路径段，依次还原 ~1 表示的斜线和 ~0 表示的波浪号。
// 空串或缺少前导斜线时返回错误。
func JSONPointerToSlice(path string) ([]string, error) {
	return parsePointer(path, nil)
}

// parsePointer 允许只读查询借用局部数组，返回给调用者的分段使用单独的切片。
func parsePointer(path string, dst []string) ([]string, error) {
	if path == "" {
		return nil, errors.New("failed to resolve JSON pointer: path must not be empty")
	}
	if path[0] != '/' {
		return nil, errors.New("failed to resolve JSON pointer: path must begin with '/'")
	}
	return splitPath(path[1:], "/", dst), nil
}

// DotPathToSlice 以点号分隔路径段，将 ~1 还原为点号，将 ~0 还原为波浪号。保留空段。
func DotPathToSlice(path string) []string {
	return splitPath(path, ".", nil)
}

// splitPath 先按单字节的点号或斜线分段，再还原分隔符，最后还原波浪号，避免将 ~01 重复转义。
func splitPath(path, separator string, parts []string) []string {
	if parts == nil {
		parts = make([]string, 0, strings.Count(path, separator)+1)
	}
	escaped := strings.IndexByte(path, '~') >= 0
	for {
		end := strings.IndexByte(path, separator[0])
		if end < 0 {
			end = len(path)
		}
		part := path[:end]
		if escaped && strings.IndexByte(part, '~') >= 0 {
			part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", separator), "~0", "~")
		}
		parts = append(parts, part)
		if end == len(path) {
			return parts
		}
		path = path[end+1:]
	}
}

// Container 表示一个 JSON 节点，可在对象或数组中继续查找或修改值。
type Container struct {
	object interface{}
}

// Data 返回底层值，不复制映射或切片。接收者为 nil 时也返回 nil。
func (g *Container) Data() interface{} {
	if g == nil {
		return nil
	}
	return g.object
}

// ToString 按 core 的文本转换规则返回当前值，接收者为 nil 时返回空串。需要 JSON 编码时请用 [Container.String]。
func (g *Container) ToString() string {
	return convert.E到文本(g.Data())
}

// ToInt 把十进制字符串或整数转成 int，接收者为 nil 时返回 -1。
// 字符串沿用 [strconv.Atoi] 的返回值。其他类型或超出 int 范围的数值返回 0。
func (g *Container) ToInt() int {
	if g == nil {
		return -1
	}
	if s, ok := g.object.(string); ok {
		n, _ := strconv.Atoi(s)
		return n
	}
	if n := integer(g.object); n >= math.MinInt && n <= math.MaxInt {
		return int(n)
	}
	return 0
}

// GetString 按点分路径读取并转换为文本。路径不存在时返回空串。
func (g *Container) GetString(key string) string {
	return convert.E到文本(g.dot(key).value)
}

// GetArrayAllData 返回点分路径下的所有子节点。数组沿用原顺序，对象顺序不固定。路径缺失或值为标量时返回 nil。
func (g *Container) GetArrayAllData(s string) []*Container {
	return g.Path(s).Children()
}

// GetArrayCount 返回点分路径处的数组长度。缺失或类型错误时返回 0，若需区分空数组请用 [Container.ArrayCountP]。
func (g *Container) GetArrayCount(s string) int {
	arr, _ := g.dot(s).value.([]any)
	return len(arr)
}

// E取文本 以点分路径取文本，路径不存在时返回空串。转换规则见 [Container.GetString]。
func (g *Container) E取文本(key string) string {
	return g.GetString(key)
}

// GetInt 读取点分路径处的整数。缺失、非整数或超出 int64 范围时返回 0。
//
// [ParseJSON] 默认以 float64 解码，可能损失超过 53 位的整数精度。
// 需要精确保留十进制整数字面量时，请用 [ParseJSONDecoder] 并启用 [json.Decoder.UseNumber]。
func (g *Container) GetInt(key string) int64 {
	return integer(g.dot(key).value)
}

// integer 仅转换 int64 能表示的整数值。浮点上界为开区间，避免 MaxInt64 转浮点后向上舍入。
func integer(value any) int64 {
	if n, ok := value.(json.Number); ok {
		if i, err := n.Int64(); err == nil {
			return i
		}
		return 0
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if i := v.Uint(); i <= math.MaxInt64 {
			return int64(i)
		}
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); f >= math.MinInt64 && f < 1<<63 && math.Trunc(f) == f {
			return int64(f)
		}
	}
	return 0
}

// E取值 以点分路径读取整数，转换及精度规则见 [Container.GetInt]。
func (g *Container) E取值(key string) int64 {
	return g.GetInt(key)
}

// GetBool 读取点分路径处的布尔值。路径缺失或类型不符时返回 false。
func (g *Container) GetBool(key string) bool {
	value, _ := g.dot(key).value.(bool)
	return value
}

// E取逻辑值 按点分路径取布尔值，缺失时返回 false。类型限制见 [Container.GetBool]。
func (g *Container) E取逻辑值(key string) bool {
	return g.GetBool(key)
}

// arrayIndex 校验下标。读写共用边界，只有指针查询和写入需要带路径段的错误。
func arrayIndex(target int, pathSeg string, size int, detailed bool) (int, error) {
	index, err := strconv.Atoi(pathSeg)
	if err == nil && index >= 0 && index < size {
		return index, nil
	}
	if !detailed {
		return 0, ErrOutOfBounds
	}
	if err != nil {
		return 0, fmt.Errorf("failed to resolve path segment '%v': found array but segment value '%v' could not be parsed into array index: %v", target, pathSeg, err)
	}
	return 0, fmt.Errorf("failed to resolve path segment '%v': found array but index '%v' exceeded target array size of '%v'", target, pathSeg, size)
}

// match 单独记录是否命中，以便区分 JSON null 与缺失键。按值查询无需构造节点指针。
type match struct {
	value any
	ok    bool
	err   error
}

// node 只在调用方需要节点且命中时包装底层值。
func (m match) node() *Container {
	if !m.ok {
		return nil
	}
	return &Container{m.value}
}

// dot 用局部数组存放常见的短路径，更长的路径按需增长。
func (g *Container) dot(path string) match {
	var local [8]string
	return g.lookup(splitPath(path, ".", local[:0]), false)
}

// lookup 在普通路径上忽略未命中，在 JSON 指针上按字面解析星号并报告定位错误。
func (g *Container) lookup(hierarchy []string, pointer bool) match {
	object := g.Data()
	for i, key := range hierarchy {
		switch v := object.(type) {
		case map[string]any:
			var ok bool
			object, ok = v[key]
			if !ok {
				if pointer {
					return match{err: fmt.Errorf("failed to resolve path segment '%v': key '%v' was not found", i, key)}
				}
				return match{}
			}
		case []any:
			if !pointer && key == "*" {
				return project(v, hierarchy[i+1:])
			}
			index, err := arrayIndex(i, key, len(v), pointer)
			if err != nil {
				return match{err: err}
			}
			object = v[index]
		default:
			if pointer {
				return match{err: fmt.Errorf("failed to resolve path segment '%v': field '%v' was not found", i, key)}
			}
			return match{}
		}
	}
	return match{value: object, ok: true}
}

// project 按原顺序收集匹配项。空集合视为未命中，末尾星号生成独立的浅拷贝。
func project(items []any, rest []string) match {
	if len(items) == 0 {
		return match{}
	}
	if len(rest) == 0 {
		return match{value: slices.Clone(items), ok: true}
	}
	var out []any
	for i, item := range items {
		var m match
		if fields, ok := item.(map[string]any); ok && len(rest) == 1 {
			m.value, m.ok = fields[rest[0]]
		} else {
			m = Wrap(item).lookup(rest, false)
		}
		if !m.ok {
			continue
		}
		// 第二次命中再按剩余行数预留空间，避免仅首行匹配就分配整个数组。
		if len(out) == 1 {
			out = slices.Grow(out, min(len(items)-i, 1024))
		}
		out = append(out, m.value)
	}
	if out == nil {
		return match{}
	}
	return match{value: out, ok: true}
}

// Search 按路径段查找节点，未命中时返回 nil。数组下标从 0 开始，星号汇集匹配项。负下标返回 nil。
func (g *Container) Search(hierarchy ...string) *Container {
	return g.lookup(hierarchy, false).node()
}

// Path 以点分路径查找节点，未命中时返回 nil。转义规则见 [DotPathToSlice]，数组下标须非负。
func (g *Container) Path(path string) *Container {
	return g.dot(path).node()
}

// JSONPointer 按以斜线开头的 JSON 指针读取节点，路径无效或不存在时返回错误。数组下标须非负，不支持通配符。
func (g *Container) JSONPointer(path string) (*Container, error) {
	var local [8]string
	hierarchy, err := parsePointer(path, local[:0])
	if err != nil {
		return nil, err
	}
	m := g.lookup(hierarchy, true)
	return m.node(), m.err
}

// S 是 [Container.Search] 的简写，按路径段查找，未命中时返回 nil。
func (g *Container) S(hierarchy ...string) *Container {
	return g.Search(hierarchy...)
}

// Exists 检查指定路径段能否定位到节点，值为 JSON null 的节点也算存在。
func (g *Container) Exists(hierarchy ...string) bool {
	return g.lookup(hierarchy, false).ok
}

// ExistsP 检查点分路径是否存在，保留对 JSON null 与缺失键的区分。
func (g *Container) ExistsP(path string) bool {
	return g.dot(path).ok
}

// Index 返回从 0 开始的数组元素。非数组或下标越界时返回 nil。
func (g *Container) Index(index int) *Container {
	array, _ := g.Data().([]any)
	if index < 0 || index >= len(array) {
		return nil
	}
	return &Container{array[index]}
}

// Children 返回数组或对象的直接子节点。数组保持顺序，对象顺序不固定，其他类型返回 nil。
func (g *Container) Children() []*Container {
	switch values := g.Data().(type) {
	case []any:
		children := make([]*Container, len(values))
		for i, v := range values {
			children[i] = Wrap(v)
		}
		return children
	case map[string]any:
		children := make([]*Container, 0, len(values))
		for _, v := range values {
			children = append(children, Wrap(v))
		}
		return children
	}
	return nil
}

// ChildrenMap 返回以对象键为索引的直接子节点映射，非对象返回空映射。
func (g *Container) ChildrenMap() map[string]*Container {
	if mmap, ok := g.Data().(map[string]interface{}); ok {
		children := make(map[string]*Container, len(mmap))
		for name, obj := range mmap {
			children[name] = &Container{obj}
		}
		return children
	}
	return map[string]*Container{}
}

// Set 按路径段写入值并返回对应节点，省略路径时替换根值。写入时按需创建对象，类型冲突会返回错误。
//
// 已有数组使用从 0 开始的非负下标。非根数组可用单个减号作为路径段追加元素。
func (g *Container) Set(value interface{}, hierarchy ...string) (*Container, error) {
	if g == nil {
		return nil, errors.New("failed to resolve path, container is nil")
	}
	if len(hierarchy) == 0 {
		g.object = value
		return g, nil
	}
	if g.object == nil {
		g.object = map[string]interface{}{}
	}
	object := g.object

	for target := 0; target < len(hierarchy); target++ {
		pathSeg := hierarchy[target]
		if mmap, ok := object.(map[string]interface{}); ok {
			if mmap == nil {
				return nil, ErrPathCollision
			}
			if target == len(hierarchy)-1 {
				object = value
				mmap[pathSeg] = object
			} else if object = mmap[pathSeg]; object == nil {
				mmap[pathSeg] = map[string]interface{}{}
				object = mmap[pathSeg]
			}
		} else if marray, ok := object.([]interface{}); ok {
			if pathSeg == "-" {
				if target < 1 {
					return nil, errors.New("unable to append new array index at root of path")
				}
				if target == len(hierarchy)-1 {
					object = value
				} else {
					object = map[string]interface{}{}
				}
				marray = append(marray, object)
				if _, err := g.Set(marray, hierarchy[:target]...); err != nil {
					return nil, err
				}
			} else {
				index, err := arrayIndex(target, pathSeg, len(marray), true)
				if err != nil {
					return nil, err
				}
				if target == len(hierarchy)-1 {
					object = value
					marray[index] = object
				} else if object = marray[index]; object == nil {
					return nil, fmt.Errorf("failed to resolve path segment '%v': field '%v' was not found", target, pathSeg)
				}
			}
		} else {
			return nil, ErrPathCollision
		}
	}
	return &Container{object}, nil
}

// SetP 按点分路径写入值并返回新节点。路径冲突时返回错误，写入规则见 [Container.Set]。
func (g *Container) SetP(value interface{}, path string) (*Container, error) {
	return g.Set(value, DotPathToSlice(path)...)
}

// SetIndex 将当前数组指定位置替换为新值并返回对应节点。下标从 0 开始，越界或非数组返回错误。
func (g *Container) SetIndex(value interface{}, index int) (*Container, error) {
	if array, ok := g.Data().([]interface{}); ok {
		if index < 0 || index >= len(array) {
			return nil, ErrOutOfBounds
		}
		array[index] = value
		return &Container{array[index]}, nil
	}
	return nil, ErrNotArray
}

// SetJSONPointer 按 JSON 指针写入值并返回新节点。无效指针或路径冲突返回错误。转义规则见 [JSONPointerToSlice]。
func (g *Container) SetJSONPointer(value interface{}, path string) (*Container, error) {
	var local [8]string
	hierarchy, err := parsePointer(path, local[:0])
	if err != nil {
		return nil, err
	}
	return g.Set(value, hierarchy...)
}

// Object 在分段路径写入空对象并返回新节点，覆盖已有值。省略路径时替换根节点，路径冲突返回错误。
func (g *Container) Object(hierarchy ...string) (*Container, error) {
	return g.Set(map[string]interface{}{}, hierarchy...)
}

// ObjectP 在点分路径写入空对象并返回新节点，路径冲突时返回错误。
func (g *Container) ObjectP(path string) (*Container, error) {
	return g.Object(DotPathToSlice(path)...)
}

// ObjectI 用空对象替换当前数组中指定的元素。下标和错误规则见 [Container.SetIndex]。
func (g *Container) ObjectI(index int) (*Container, error) {
	return g.SetIndex(map[string]interface{}{}, index)
}

// Array 在分段路径写入空数组并返回新节点，省略路径时替换根节点。路径冲突返回错误。
func (g *Container) Array(hierarchy ...string) (*Container, error) {
	return g.Set([]interface{}{}, hierarchy...)
}

// ArrayP 在点分路径写入空数组并返回新节点，路径冲突时返回错误。
func (g *Container) ArrayP(path string) (*Container, error) {
	return g.Array(DotPathToSlice(path)...)
}

// ArrayI 用空数组替换指定元素并返回新节点。下标和错误规则见 [Container.SetIndex]。
func (g *Container) ArrayI(index int) (*Container, error) {
	return g.SetIndex([]interface{}{}, index)
}

// ArrayOfSize 在分段路径写入长度为 size 的数组，初值均为 nil。省略路径时替换根节点，size 为负时返回错误。
func (g *Container) ArrayOfSize(size int, hierarchy ...string) (*Container, error) {
	if size < 0 {
		return nil, ErrOutOfBounds
	}
	a := make([]interface{}, size)
	return g.Set(a, hierarchy...)
}

// ArrayOfSizeP 在点分路径写入指定长度的数组，初值为 nil。长度须非负，路径冲突时返回错误。
func (g *Container) ArrayOfSizeP(size int, path string) (*Container, error) {
	return g.ArrayOfSize(size, DotPathToSlice(path)...)
}

// ArrayOfSizeI 用指定长度的数组替换当前数组中的一个元素。长度须非负，下标规则见 [Container.SetIndex]。
func (g *Container) ArrayOfSizeI(size, index int) (*Container, error) {
	if size < 0 {
		return nil, ErrOutOfBounds
	}
	a := make([]interface{}, size)
	return g.SetIndex(a, index)
}

// Delete 按路径段删除对象键或嵌套数组元素。路径为空、键不存在或目标不支持删除时返回错误。
//
// 数组下标须非负。删除根数组元素请用 [Container.ArrayRemove]。
func (g *Container) Delete(hierarchy ...string) error {
	if g == nil || g.object == nil {
		return ErrNotObj
	}
	if len(hierarchy) == 0 {
		return ErrInvalidQuery
	}

	last := len(hierarchy) - 1
	parent, key := hierarchy[:last], hierarchy[last]
	switch obj := g.lookup(parent, false).value.(type) {
	case map[string]any:
		if _, ok := obj[key]; !ok {
			return ErrNotFound
		}
		delete(obj, key)
		return nil
	case []any:
		if last == 0 {
			return errors.New("unable to delete array index at root of path")
		}
		index, err := strconv.Atoi(key)
		if err != nil {
			return fmt.Errorf("failed to parse array index '%v': %v", key, err)
		}
		return g.ArrayRemove(index, parent...)
	}
	return ErrNotObjOrArray
}

// DeleteP 按点分路径删除节点。缺失键返回错误，数组限制见 [Container.Delete]。
func (g *Container) DeleteP(path string) error {
	return g.Delete(DotPathToSlice(path)...)
}

// MergeFn 将源对象递归并入当前对象。同名键的两端都是对象时继续递归，否则用回调返回值解决冲突。
//
// 回调依次接收原值和传入值，发生冲突时未提供回调会返回 [ErrPathCollision]。源值不是对象时不做修改，写入失败时返回错误。
func (g *Container) MergeFn(source *Container, collisionFn func(destination, source interface{}) interface{}) error {
	var merge func(map[string]any, []string) error
	merge = func(fields map[string]any, path []string) error {
		for key, value := range fields {
			next := append(path, key)
			if existing := g.lookup(next, false); existing.ok {
				dst := existing.value
				obj, srcIsMap := value.(map[string]any)
				if _, dstIsMap := dst.(map[string]any); srcIsMap && dstIsMap {
					if err := merge(obj, next); err != nil {
						return err
					}
					continue
				}
				if collisionFn == nil {
					return ErrPathCollision
				}
				value = collisionFn(dst, value)
			}
			if _, err := g.Set(value, next...); err != nil {
				return err
			}
		}
		return nil
	}
	fields, _ := source.Data().(map[string]any)
	return merge(fields, nil)
}

// Merge 合并源对象，递归处理同名对象，其他冲突值按原值在前的顺序组成数组并展开一层已有数组。自定义冲突处理见 [Container.MergeFn]。
func (g *Container) Merge(source *Container) error {
	return g.MergeFn(source, func(dest, source interface{}) interface{} {
		destArr, destIsArray := dest.([]interface{})
		sourceArr, sourceIsArray := source.([]interface{})
		if destIsArray {
			if sourceIsArray {
				return append(destArr, sourceArr...)
			}
			return append(destArr, source)
		}
		if sourceIsArray {
			return append(append([]interface{}{}, dest), sourceArr...)
		}
		return []interface{}{dest, source}
	})
}

// ArrayAppend 在路径对应的数组末尾追加单个值，省略路径操作根节点。已有非空标量会成为首项，切片作为一个整体追加。
func (g *Container) ArrayAppend(value interface{}, hierarchy ...string) error {
	return g.ArrayConcat([]any{value}, hierarchy...)
}

// ArrayAppendP 按点分路径追加一个元素，写入失败时返回错误。需要展开切片请用 [Container.ArrayConcatP]。
func (g *Container) ArrayAppendP(value interface{}, path string) error {
	return g.ArrayAppend(value, DotPathToSlice(path)...)
}

// ArrayConcat 向分段路径的数组追加值，将 []interface{} 展开一层。已有非空标量保留为首项，写入失败时返回错误。
func (g *Container) ArrayConcat(value interface{}, hierarchy ...string) error {
	d := g.lookup(hierarchy, false).value
	array, ok := d.([]any)
	if !ok && d != nil {
		array = []any{d}
	}
	if elements, ok := value.([]any); ok {
		array = append(array, elements...)
	} else {
		array = append(array, value)
	}
	_, err := g.Set(array, hierarchy...)
	return err
}

// ArrayConcatP 按点分路径拼接数组，展开规则见 [Container.ArrayConcat]。
func (g *Container) ArrayConcatP(value interface{}, path string) error {
	return g.ArrayConcat(value, DotPathToSlice(path)...)
}

// indexedArray 统一数组读写边界。负下标优先返回越界错误。
func (g *Container) indexedArray(index int, hierarchy []string) ([]any, error) {
	if index < 0 {
		return nil, ErrOutOfBounds
	}
	array, ok := g.lookup(hierarchy, false).value.([]any)
	if !ok {
		return nil, ErrNotArray
	}
	if index >= len(array) {
		return nil, ErrOutOfBounds
	}
	return array, nil
}

// ArrayRemove 按从 0 开始的下标移除分段路径下的数组元素，后续元素前移。目标非数组或下标越界时返回错误。
func (g *Container) ArrayRemove(index int, hierarchy ...string) error {
	array, err := g.indexedArray(index, hierarchy)
	if err == nil {
		_, err = g.Set(append(array[:index], array[index+1:]...), hierarchy...)
	}
	return err
}

// ArrayRemoveP 按点分路径删除数组中指定的元素。下标从 0 开始，非数组或越界时返回错误。
func (g *Container) ArrayRemoveP(index int, path string) error {
	return g.ArrayRemove(index, DotPathToSlice(path)...)
}

// ArrayElement 取分段路径下从 0 开始的数组元素。目标非数组或下标越界时返回错误。
func (g *Container) ArrayElement(index int, hierarchy ...string) (*Container, error) {
	array, err := g.indexedArray(index, hierarchy)
	if err != nil {
		return nil, err
	}
	return Wrap(array[index]), nil
}

// ArrayElementP 按点分路径取从 0 开始的数组元素，非数组或下标越界返回错误。
func (g *Container) ArrayElementP(index int, path string) (*Container, error) {
	return g.ArrayElement(index, DotPathToSlice(path)...)
}

// ArrayCount 统计分段路径处的数组长度，省略路径时检查根值。目标非数组时返回 0 和 [ErrNotArray]。
func (g *Container) ArrayCount(hierarchy ...string) (int, error) {
	if array, ok := g.lookup(hierarchy, false).value.([]any); ok {
		return len(array), nil
	}
	return 0, ErrNotArray
}

// ArrayCountP 统计点分路径处的数组长度。目标缺失或非数组时返回 0 和 [ErrNotArray]。
func (g *Container) ArrayCountP(path string) (int, error) {
	var local [8]string
	return g.ArrayCount(splitPath(path, ".", local[:0])...)
}

// Bytes 返回紧凑 JSON 字节，编码失败时返回文本 null。若需取得错误请用 [Container.MarshalJSON]。
func (g *Container) Bytes() []byte {
	if bytes, err := json.Marshal(g.Data()); err == nil {
		return bytes
	}
	return []byte("null")
}

// BytesIndent 返回按前缀和缩进格式化的 JSON 字节，空值或编码失败时返回文本 null。
func (g *Container) BytesIndent(prefix string, indent string) []byte {
	if data, err := json.MarshalIndent(g.Data(), prefix, indent); err == nil {
		return data
	}
	return []byte("null")
}

// String 返回紧凑的 JSON 文本，编码失败时返回 null。字符串值会带 JSON 引号。
func (g *Container) String() string {
	return string(g.Bytes())
}

// StringIndent 返回按前缀和缩进格式化的 JSON 文本。编码失败时返回 null。
func (g *Container) StringIndent(prefix string, indent string) string {
	return string(g.BytesIndent(prefix, indent))
}

// EncodeOpt 配置 [Container.EncodeJSON] 使用的编码器。
type EncodeOpt func(e *json.Encoder)

// EncodeOptHTMLEscape 返回 [Container.EncodeJSON] 的编码选项，控制是否转义 HTML 特殊字符。
func EncodeOptHTMLEscape(doEscape bool) EncodeOpt {
	return func(e *json.Encoder) {
		e.SetEscapeHTML(doEscape)
	}
}

// EncodeOptIndent 返回 [Container.EncodeJSON] 的编码选项，设置换行后的行前缀与各级缩进。
func EncodeOptIndent(prefix string, indent string) EncodeOpt {
	return func(e *json.Encoder) {
		e.SetIndent(prefix, indent)
	}
}

// EncodeJSON 按传入选项依次配置 JSON 编码器并返回不含末尾换行的字节。默认不转义 HTML 特殊字符，编码失败返回文本 null。
func (g *Container) EncodeJSON(encodeOpts ...EncodeOpt) []byte {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false) // Do not escape by default.
	for _, opt := range encodeOpts {
		opt(encoder)
	}
	if err := encoder.Encode(g.object); err != nil {
		return []byte("null")
	}
	result := b.Bytes()
	if len(result) > 0 {
		result = result[:len(result)-1]
	}
	return result
}

// New 创建一个可直接写入键值的空 JSON 对象。
func New() *Container {
	return &Container{map[string]interface{}{}}
}

// Wrap 将已有值包装成容器，不复制底层数据。按路径读写时对象和数组应使用 map[string]interface{} 和 []interface{}。
func Wrap(root interface{}) *Container {
	return &Container{root}
}

// ParseJSON 解析一个完整的 JSON 值。语法错误或多余内容会返回错误，数字默认解为 float64。
func ParseJSON(sample []byte) (*Container, error) {
	var gabs Container

	if err := json.Unmarshal(sample, &gabs.object); err != nil {
		return nil, err
	}

	return &gabs, nil
}

// ParseJSONDecoder 用调用方配置的解码器读取下一个 JSON 值，保留 UseNumber 等设置。输入结束时返回 [io.EOF]。
func ParseJSONDecoder(decoder *json.Decoder) (*Container, error) {
	var gabs Container

	if err := decoder.Decode(&gabs.object); err != nil {
		return nil, err
	}

	return &gabs, nil
}

// ParseJSONFile 读取并解析指定路径的 JSON 文件。空路径返回 [ErrInvalidPath]，读取或解析失败返回对应错误。
func ParseJSONFile(path string) (*Container, error) {
	if path == "" {
		return nil, ErrInvalidPath
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseJSON(data)
}

// ParseJSONBuffer 从输入流解码第一个 JSON 值并返回容器。解码失败时返回错误，不关闭输入流。
func ParseJSONBuffer(buffer io.Reader) (*Container, error) {
	return ParseJSONDecoder(json.NewDecoder(buffer))
}

// MarshalJSON 实现 [json.Marshaler]，返回底层值的 JSON 编码和可能的错误。
func (g *Container) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.Data())
}
