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
	"os"
	"strconv"
	"strings"

	"github.com/duolabmeng6/goefun/v3/convert"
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

// JSONPointerToSlice 将以 / 开头的 JSON 指针拆成路径段，依次还原
//
// 1 表示的斜线和
//
// 0 表示的波浪号。空串或缺少前导斜线时返回错误。
func JSONPointerToSlice(path string) ([]string, error) {
	if len(path) < 1 {
		return nil, errors.New("failed to resolve JSON pointer: path must not be empty")
	}
	if path[0] != '/' {
		return nil, errors.New("failed to resolve JSON pointer: path must begin with '/'")
	}
	hierarchy := strings.Split(path, "/")[1:]
	for i, v := range hierarchy {
		v = strings.Replace(v, "~1", "/", -1)
		v = strings.Replace(v, "~0", "~", -1)
		hierarchy[i] = v
	}
	return hierarchy, nil
}

// DotPathToSlice 以点号分隔路径段，将
//
// 1 还原为点号，将
//
// 0 还原为波浪号。保留空段。
func DotPathToSlice(path string) []string {
	hierarchy := strings.Split(path, ".")
	for i, v := range hierarchy {
		v = strings.Replace(v, "~1", ".", -1)
		v = strings.Replace(v, "~0", "~", -1)
		hierarchy[i] = v
	}
	return hierarchy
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
	if g == nil {
		return ""
	}
	//return g.object.(string)
	return convert.E到文本(g.object)
}

// ToInt 把当前的十进制字符串转成 int。接收者为 nil 时返回 -1，其他类型会导致 panic。忽略解析错误，语法无效时返回 0。
func (g *Container) ToInt() int {
	if g == nil {
		return -1
	}
	int, _ := strconv.Atoi(g.object.(string))
	return int
}

// GetString 按点分路径读取并转换为文本。路径不存在时返回空串。
func (g *Container) GetString(key string) string {
	if g.ExistsP(key) {
		value := g.Path(key).Data()
		return convert.E到文本(value)
	}
	return ""
}

// GetArrayAllData 返回点分路径下的所有子节点。数组沿用原顺序，对象顺序不固定。路径缺失或值为标量时返回 nil。
func (g *Container) GetArrayAllData(s string) []*Container {
	objects := g.Path(s).Children()
	return objects
}

// GetArrayCount 返回点分路径处的数组长度。缺失或类型错误时返回 0，若需区分空数组请用 [Container.ArrayCountP]。
func (g *Container) GetArrayCount(s string) int {
	int, _ := g.ArrayCountP(s)
	return int
}

// E取文本 以点分路径取文本，路径不存在时返回空串。转换规则见 [Container.GetString]。
func (g *Container) E取文本(key string) string {
	return g.GetString(key)
}

// GetInt 读取点分路径处的 int64 值，路径不存在时返回 0。
//
// 只接受实际类型为 int64 的值，类型不符会 panic。[ParseJSON] 默认把数字解为 float64。
func (g *Container) GetInt(key string) int64 {
	if g.ExistsP(key) {
		value := g.Path(key).Data().(int64)
		return value
	}
	return 0
}

// E取值 以点分路径读取 int64，缺失时返回 0。值存在但类型不是 int64 时会 panic，参见 [Container.GetInt]。
func (g *Container) E取值(key string) int64 {
	return g.GetInt(key)
}

// GetBool 读取点分路径处的布尔值。路径缺失时返回 false，已有值类型不是 bool 时会 panic。
func (g *Container) GetBool(key string) bool {
	if g.ExistsP(key) {
		value := g.Path(key).Data().(bool)
		return value
	}
	return false
}

// E取逻辑值 按点分路径取布尔值，缺失时返回 false。类型限制见 [Container.GetBool]。
func (g *Container) E取逻辑值(key string) bool {
	return g.GetBool(key)
}

// searchStrict 依次解析对象键和非负数组下标，返回节点或定位错误。允许通配符时收集数组的匹配项，没有匹配项时返回两个 nil。
func (g *Container) searchStrict(allowWildcard bool, hierarchy ...string) (*Container, error) {
	object := g.Data()
	for target := 0; target < len(hierarchy); target++ {
		pathSeg := hierarchy[target]
		if mmap, ok := object.(map[string]interface{}); ok {
			object, ok = mmap[pathSeg]
			if !ok {
				return nil, fmt.Errorf("failed to resolve path segment '%v': key '%v' was not found", target, pathSeg)
			}
		} else if marray, ok := object.([]interface{}); ok {
			if allowWildcard && pathSeg == "*" {
				tmpArray := []interface{}{}
				for _, val := range marray {
					if (target + 1) >= len(hierarchy) {
						tmpArray = append(tmpArray, val)
					} else if res := Wrap(val).Search(hierarchy[target+1:]...); res != nil {
						tmpArray = append(tmpArray, res.Data())
					}
				}
				if len(tmpArray) == 0 {
					return nil, nil
				}
				return &Container{tmpArray}, nil
			}
			index, err := strconv.Atoi(pathSeg)
			if err != nil {
				return nil, fmt.Errorf("failed to resolve path segment '%v': found array but segment value '%v' could not be parsed into array index: %v", target, pathSeg, err)
			}
			if len(marray) <= index {
				return nil, fmt.Errorf("failed to resolve path segment '%v': found array but index '%v' exceeded target array size of '%v'", target, pathSeg, len(marray))
			}
			object = marray[index]
		} else {
			return nil, fmt.Errorf("failed to resolve path segment '%v': field '%v' was not found", target, pathSeg)
		}
	}
	return &Container{object}, nil
}

// Search 按路径段查找节点，未命中时返回 nil。数组下标从 0 开始，星号汇集匹配项。请勿传入负下标。
func (g *Container) Search(hierarchy ...string) *Container {
	c, _ := g.searchStrict(true, hierarchy...)
	return c
}

// Path 以点分路径查找节点，未命中时返回 nil。转义规则见 [DotPathToSlice]，数组下标须非负。
func (g *Container) Path(path string) *Container {
	return g.Search(DotPathToSlice(path)...)
}

// JSONPointer 按以斜线开头的 JSON 指针读取节点，路径无效或不存在时返回错误。数组下标须非负，不支持通配符。
func (g *Container) JSONPointer(path string) (*Container, error) {
	hierarchy, err := JSONPointerToSlice(path)
	if err != nil {
		return nil, err
	}
	return g.searchStrict(false, hierarchy...)
}

// S 是 [Container.Search] 的简写，按路径段查找，未命中时返回 nil。
func (g *Container) S(hierarchy ...string) *Container {
	return g.Search(hierarchy...)
}

// Exists 检查指定路径段能否定位到节点，值为 JSON null 的节点也算存在。
func (g *Container) Exists(hierarchy ...string) bool {
	return g.Search(hierarchy...) != nil
}

// ExistsP 检查点分路径是否存在，保留对 JSON null 与缺失键的区分。
func (g *Container) ExistsP(path string) bool {
	return g.Exists(DotPathToSlice(path)...)
}

// Index 返回从 0 开始的数组元素。非数组或下标达到长度时返回 nil，负下标会 panic。
func (g *Container) Index(index int) *Container {
	if array, ok := g.Data().([]interface{}); ok {
		if index >= len(array) {
			return nil
		}
		return &Container{array[index]}
	}
	return nil
}

// Children 返回数组或对象的直接子节点。数组保持顺序，对象顺序不固定，其他类型返回 nil。
func (g *Container) Children() []*Container {
	if array, ok := g.Data().([]interface{}); ok {
		children := make([]*Container, len(array))
		for i := 0; i < len(array); i++ {
			children[i] = &Container{array[i]}
		}
		return children
	}
	if mmap, ok := g.Data().(map[string]interface{}); ok {
		children := []*Container{}
		for _, obj := range mmap {
			children = append(children, &Container{obj})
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
				index, err := strconv.Atoi(pathSeg)
				if err != nil {
					return nil, fmt.Errorf("failed to resolve path segment '%v': found array but segment value '%v' could not be parsed into array index: %v", target, pathSeg, err)
				}
				if len(marray) <= index {
					return nil, fmt.Errorf("failed to resolve path segment '%v': found array but index '%v' exceeded target array size of '%v'", target, pathSeg, len(marray))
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

// SetIndex 将当前数组指定位置替换为新值并返回对应节点。下标从 0 开始，过大或非数组返回错误，负值会 panic。
func (g *Container) SetIndex(value interface{}, index int) (*Container, error) {
	if array, ok := g.Data().([]interface{}); ok {
		if index >= len(array) {
			return nil, ErrOutOfBounds
		}
		array[index] = value
		return &Container{array[index]}, nil
	}
	return nil, ErrNotArray
}

// SetJSONPointer 按 JSON 指针写入值并返回新节点。无效指针或路径冲突返回错误。转义规则见 [JSONPointerToSlice]。
func (g *Container) SetJSONPointer(value interface{}, path string) (*Container, error) {
	hierarchy, err := JSONPointerToSlice(path)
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

// ArrayOfSize 在分段路径写入长度为 size 的数组，初值均为 nil。省略路径时替换根节点，size 为负时会 panic。
func (g *Container) ArrayOfSize(size int, hierarchy ...string) (*Container, error) {
	a := make([]interface{}, size)
	return g.Set(a, hierarchy...)
}

// ArrayOfSizeP 在点分路径写入指定长度的数组，初值为 nil。长度须非负，路径冲突时返回错误。
func (g *Container) ArrayOfSizeP(size int, path string) (*Container, error) {
	return g.ArrayOfSize(size, DotPathToSlice(path)...)
}

// ArrayOfSizeI 用指定长度的数组替换当前数组中的一个元素。长度须非负，下标规则见 [Container.SetIndex]。
func (g *Container) ArrayOfSizeI(size, index int) (*Container, error) {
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

	object := g.object
	target := hierarchy[len(hierarchy)-1]
	if len(hierarchy) > 1 {
		object = g.Search(hierarchy[:len(hierarchy)-1]...).Data()
	}

	if obj, ok := object.(map[string]interface{}); ok {
		if _, ok = obj[target]; !ok {
			return ErrNotFound
		}
		delete(obj, target)
		return nil
	}
	if array, ok := object.([]interface{}); ok {
		if len(hierarchy) < 2 {
			return errors.New("unable to delete array index at root of path")
		}
		index, err := strconv.Atoi(target)
		if err != nil {
			return fmt.Errorf("failed to parse array index '%v': %v", target, err)
		}
		if index >= len(array) {
			return ErrOutOfBounds
		}
		array = append(array[:index], array[index+1:]...)
		g.Set(array, hierarchy[:len(hierarchy)-1]...)
		return nil
	}
	return ErrNotObjOrArray
}

// DeleteP 按点分路径删除节点。缺失键返回错误，数组限制见 [Container.Delete]。
func (g *Container) DeleteP(path string) error {
	return g.Delete(DotPathToSlice(path)...)
}

// MergeFn 将源对象递归并入当前对象。同名键的两端都是对象时继续递归，否则用回调返回值解决冲突。
//
// 回调依次接收原值和传入值，发生冲突时必须非 nil。源值不是对象时不做修改，写入失败时返回错误。
func (g *Container) MergeFn(source *Container, collisionFn func(destination, source interface{}) interface{}) error {
	var recursiveFnc func(map[string]interface{}, []string) error
	recursiveFnc = func(mmap map[string]interface{}, path []string) error {
		for key, value := range mmap {
			newPath := append(path, key)
			if g.Exists(newPath...) {
				existingData := g.Search(newPath...).Data()
				switch t := value.(type) {
				case map[string]interface{}:
					switch existingVal := existingData.(type) {
					case map[string]interface{}:
						if err := recursiveFnc(t, newPath); err != nil {
							return err
						}
					default:
						if _, err := g.Set(collisionFn(existingVal, t), newPath...); err != nil {
							return err
						}
					}
				default:
					if _, err := g.Set(collisionFn(existingData, t), newPath...); err != nil {
						return err
					}
				}
			} else {
				// path doesn't exist. So set the value
				if _, err := g.Set(value, newPath...); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if mmap, ok := source.Data().(map[string]interface{}); ok {
		return recursiveFnc(mmap, []string{})
	}
	return nil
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
	if array, ok := g.Search(hierarchy...).Data().([]interface{}); ok {
		array = append(array, value)
		_, err := g.Set(array, hierarchy...)
		return err
	}

	newArray := []interface{}{}
	if d := g.Search(hierarchy...).Data(); d != nil {
		newArray = append(newArray, d)
	}
	newArray = append(newArray, value)

	_, err := g.Set(newArray, hierarchy...)
	return err
}

// ArrayAppendP 按点分路径追加一个元素，写入失败时返回错误。需要展开切片请用 [Container.ArrayConcatP]。
func (g *Container) ArrayAppendP(value interface{}, path string) error {
	return g.ArrayAppend(value, DotPathToSlice(path)...)
}

// ArrayConcat 向分段路径的数组追加值，将 []interface{} 展开一层。已有非空标量保留为首项，写入失败时返回错误。
func (g *Container) ArrayConcat(value interface{}, hierarchy ...string) error {
	var array []interface{}
	if d := g.Search(hierarchy...).Data(); d != nil {
		if targetArray, ok := d.([]interface{}); !ok {
			// If the data exists, and it is not a slice of interface,
			// append it as the first element of our new array.
			array = append(array, d)
		} else {
			// If the data exists, and it is a slice of interface,
			// assign it to our variable.
			array = targetArray
		}
	}

	switch v := value.(type) {
	case []interface{}:
		// If we have been given a slice of interface, expand it when appending.
		array = append(array, v...)
	default:
		array = append(array, v)
	}

	_, err := g.Set(array, hierarchy...)

	return err
}

// ArrayConcatP 按点分路径拼接数组，展开规则见 [Container.ArrayConcat]。
func (g *Container) ArrayConcatP(value interface{}, path string) error {
	return g.ArrayConcat(value, DotPathToSlice(path)...)
}

// ArrayRemove 按从 0 开始的下标移除分段路径下的数组元素，后续元素前移。目标非数组或下标越界时返回错误。
func (g *Container) ArrayRemove(index int, hierarchy ...string) error {
	if index < 0 {
		return ErrOutOfBounds
	}
	array, ok := g.Search(hierarchy...).Data().([]interface{})
	if !ok {
		return ErrNotArray
	}
	if index < len(array) {
		array = append(array[:index], array[index+1:]...)
	} else {
		return ErrOutOfBounds
	}
	_, err := g.Set(array, hierarchy...)
	return err
}

// ArrayRemoveP 按点分路径删除数组中指定的元素。下标从 0 开始，非数组或越界时返回错误。
func (g *Container) ArrayRemoveP(index int, path string) error {
	return g.ArrayRemove(index, DotPathToSlice(path)...)
}

// ArrayElement 取分段路径下从 0 开始的数组元素。目标非数组或下标越界时返回错误。
func (g *Container) ArrayElement(index int, hierarchy ...string) (*Container, error) {
	if index < 0 {
		return nil, ErrOutOfBounds
	}
	array, ok := g.Search(hierarchy...).Data().([]interface{})
	if !ok {
		return nil, ErrNotArray
	}
	if index < len(array) {
		return &Container{array[index]}, nil
	}
	return nil, ErrOutOfBounds
}

// ArrayElementP 按点分路径取从 0 开始的数组元素，非数组或下标越界返回错误。
func (g *Container) ArrayElementP(index int, path string) (*Container, error) {
	return g.ArrayElement(index, DotPathToSlice(path)...)
}

// ArrayCount 统计分段路径处的数组长度，省略路径时检查根值。目标非数组时返回 0 和 [ErrNotArray]。
func (g *Container) ArrayCount(hierarchy ...string) (int, error) {
	if array, ok := g.Search(hierarchy...).Data().([]interface{}); ok {
		return len(array), nil
	}
	return 0, ErrNotArray
}

// ArrayCountP 统计点分路径处的数组长度。目标缺失或非数组时返回 0 和 [ErrNotArray]。
func (g *Container) ArrayCountP(path string) (int, error) {
	return g.ArrayCount(DotPathToSlice(path)...)
}

// Bytes 返回紧凑 JSON 字节，编码失败时返回文本 null。若需取得错误请用 [Container.MarshalJSON]。
func (g *Container) Bytes() []byte {
	if bytes, err := json.Marshal(g.Data()); err == nil {
		return bytes
	}
	return []byte("null")
}

// BytesIndent 返回按前缀和缩进格式化的 JSON 字节，空值或编码失败时返回文本 null。接收者须非 nil。
func (g *Container) BytesIndent(prefix string, indent string) []byte {
	if g.object != nil {
		if bytes, err := json.MarshalIndent(g.Data(), prefix, indent); err == nil {
			return bytes
		}
	}
	return []byte("null")
}

// String 返回紧凑的 JSON 文本，编码失败时返回 null。字符串值会带 JSON 引号。
func (g *Container) String() string {
	return string(g.Bytes())
}

// StringIndent 返回按前缀和缩进格式化的 JSON 文本。接收者须非 nil，编码失败时返回 null。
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
	if len(path) > 0 {
		cBytes, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		container, err := ParseJSON(cBytes)
		if err != nil {
			return nil, err
		}

		return container, nil
	}
	return nil, ErrInvalidPath
}

// ParseJSONBuffer 从输入流解码第一个 JSON 值并返回容器。解码失败时返回错误，不关闭输入流。
func ParseJSONBuffer(buffer io.Reader) (*Container, error) {
	var gabs Container
	jsonDecoder := json.NewDecoder(buffer)
	if err := jsonDecoder.Decode(&gabs.object); err != nil {
		return nil, err
	}

	return &gabs, nil
}

// MarshalJSON 实现 [json.Marshaler]，返回底层值的 JSON 编码和可能的错误。
func (g *Container) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.Data())
}
