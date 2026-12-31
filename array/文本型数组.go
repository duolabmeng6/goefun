// Copyright 2018 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.
//
// 字符串数组源自 GoFrame garray，含 GoEfun 的中文接口、边界处理与抽样实现。

package array

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/intconv"
	"github.com/duolabmeng6/goefun/v2/internal/rwmutex"
	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
)

// StrArray 保存有序字符串。零值为空且不启用锁。需要内部加锁时使用 [NewStrArray] 并传入 true 或使用 [New文本型数组]。
//
// 直接修改 Array 或共享的切片会绕过内部锁。需要在协程间共享时，
// 请同步外部访问，尤其是组合操作和涉及底层切片的读写。
type StrArray struct {
	mu    *rwmutex.RWMutex
	Array []string
}

// NewStrArray 创建空文本数组。可选参数为 true 时启用内部读写锁，默认关闭。
func NewStrArray(safe ...bool) *StrArray {
	return NewStrArraySize(0, 0, safe...)
}

// NewStrArraySize 创建指定长度和容量的文本数组，初始成员均为空串。
//
// 长度和容量必须非负，且容量不能小于长度。可选的锁开关默认关闭。
func NewStrArraySize(size int, cap int, safe ...bool) *StrArray {
	return NewStrArrayFrom(make([]string, size, cap), safe...)
}

// NewStrArrayFrom 用现有切片建立文本数组，共用底层存储。
//
// 可选参数为 true 时启用内部读写锁。直接操作原切片不受锁保护。需要独立副本时用 [NewStrArrayFromCopy]。
func NewStrArrayFrom(Array []string, safe ...bool) *StrArray {
	return &StrArray{
		mu:    rwmutex.New(safe...),
		Array: Array,
	}
}

// NewStrArrayFromCopy 复制切片后建立文本数组，后续元素修改互不影响。可选的锁开关默认关闭。
func NewStrArrayFromCopy(Array []string, safe ...bool) *StrArray {
	return NewStrArrayFrom(append([]string{}, Array...), safe...)
}

// Get 返回指定下标的元素。下标从 0 开始，越界时会 panic。
func (a *StrArray) Get(index int) string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Array[index]
}

// Set 修改指定下标的元素并返回原数组对象。下标从 0 开始，越界时会 panic。
func (a *StrArray) Set(index int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Array[index] = value
	return a
}

// SetArray 用传入切片替换整组元素，与调用者共享底层存储，返回原数组对象。
func (a *StrArray) SetArray(Array []string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Array = Array
	return a
}

// Replace 从首项开始用传入切片覆盖元素，覆盖数量以两者较短的长度为准，数组长度不变。
func (a *StrArray) Replace(Array []string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	copy(a.Array, Array)
	return a
}

// Sum 将各项转成整数后相加，空数组结果为 0。
func (a *StrArray) Sum() (sum int) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, v := range a.Array {
		sum += int(intconv.Parse(v))
	}
	return
}

// Sort 按字符串字典序原地排序。默认升序，首个参数为 true 时降序。
func (a *StrArray) Sort(reverse ...bool) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	slices.Sort(a.Array)
	if len(reverse) > 0 && reverse[0] {
		slices.Reverse(a.Array)
	}
	return a
}

// SortFunc 按 less 定义的严格顺序原地排序。启用锁时回调在写锁内执行，避免再次访问同一个数组。
func (a *StrArray) SortFunc(less func(v1, v2 string) bool) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	sort.Slice(a.Array, func(i, j int) bool {
		return less(a.Array[i], a.Array[j])
	})
	return a
}

// InsertBefore 在指定下标前插入元素并返回原数组对象。下标从 0 开始，可等于数组长度，越界时会 panic。
func (a *StrArray) InsertBefore(index int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	// 先按原长度检查下标。扩容时只把前缀复制到新数组，后缀统一由 copy 移动。
	rear := a.Array[index:]
	if len(a.Array) < cap(a.Array) {
		a.Array = a.Array[:len(a.Array)+1]
	} else {
		a.Array = append(a.Array[:index], make([]string, len(rear)+1)...)
	}
	copy(a.Array[index+1:], rear)
	a.Array[index] = value
	return a
}

// InsertAfter 在指定下标后插入元素并返回原数组对象。下标从 0 开始，应指向已有元素。
func (a *StrArray) InsertAfter(index int, value string) *StrArray {
	return a.InsertBefore(index+1, value)
}

// Remove 删除并返回指定下标的元素。下标从 0 开始，越界时返回空串。
func (a *StrArray) Remove(index int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index < 0 || index >= len(a.Array) {
		return ""
	}
	value := a.Array[index]
	if index == 0 {
		a.Array = a.Array[1:]
	} else {
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
	}
	return value
}

// RemoveValue 删除首个与 value 相等的元素，返回是否删除成功。
func (a *StrArray) RemoveValue(value string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.Index(a.Array, value)
	if i < 0 {
		return false
	}
	a.Array = append(a.Array[:i], a.Array[i+1:]...)
	return true
}

// PushLeft 按参数顺序在数组头部加入元素并返回原数组对象。不复用参数切片的底层存储。
func (a *StrArray) PushLeft(value ...string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	next := make([]string, len(value)+len(a.Array))
	copy(next, value)
	copy(next[len(value):], a.Array)
	a.Array = next
	return a
}

// PushRight 将参数依次加入数组尾部并返回原数组对象。
func (a *StrArray) PushRight(value ...string) *StrArray {
	return a.Append(value...)
}

// PopLeft 移除并返回首个元素，空数组会 panic。
func (a *StrArray) PopLeft() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	value := a.Array[0]
	a.Array = a.Array[1:]
	return value
}

// PopRight 移除并返回最后一个元素，空数组会 panic。
func (a *StrArray) PopRight() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	index := len(a.Array) - 1
	value := a.Array[index]
	a.Array = a.Array[:index]
	return value
}

// PopLefts 从头部移除并返回最多 size 项。负数返回空切片，启用锁时返回副本。
func (a *StrArray) PopLefts(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size < 0 {
		return []string{}
	}
	size = min(size, len(a.Array))
	values := a.view(a.Array[:size])
	a.Array = a.Array[size:]
	return values
}

// PopRights 从尾部移除并按原顺序返回最多 size 项。负数返回空切片。未启用锁时后续追加可能覆盖返回切片。
func (a *StrArray) PopRights(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size < 0 {
		return []string{}
	}
	size = min(size, len(a.Array))
	i := len(a.Array) - size
	values := a.view(a.Array[i:])
	a.Array = a.Array[:i]
	return values
}

// Range 返回从 start 到 end 之前的元素。下标从 0 开始，省略终点时取到末尾。
//
// 负起点按 0 处理，终点应非负，起点大于终点时返回 nil。启用锁时复制结果，否则共享底层存储。
func (a *StrArray) Range(start int, end ...int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	stop := len(a.Array)
	if len(end) > 0 && end[0] < stop {
		stop = end[0]
	}
	start = max(start, 0)
	if start > stop {
		return nil
	}
	return a.view(a.Array[start:stop])
}

// SubSlice 从 offset 开始提取指定数量的元素，省略长度时取到末尾。
//
// 负偏移从末尾计算，负长度取偏移之前的元素。偏移越界时返回 nil，启用锁时返回副本。
func (a *StrArray) SubSlice(offset int, length ...int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	n := len(a.Array)
	if offset < 0 {
		offset += n
	}
	if offset < 0 || offset > n {
		return nil
	}
	end := n
	if len(length) > 0 {
		size := length[0]
		if size < 0 {
			if size < -offset {
				return nil
			}
			end, offset = offset, offset+size
		} else if size < n-offset {
			end = offset + size
		}
	}
	return a.view(a.Array[offset:end])
}

// Append 按顺序追加一个或多个元素并返回原数组对象。
func (a *StrArray) Append(value ...string) *StrArray {
	a.mu.Lock()
	a.Array = append(a.Array, value...)
	a.mu.Unlock()
	return a
}

// Len 返回当前元素数量。
func (a *StrArray) Len() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.Array)
}

// Slice 返回全部元素。启用锁时返回副本，否则与数组共享底层存储。
func (a *StrArray) Slice() []string {
	return a.Range(0)
}

// view 在持锁期间生成视图。启用锁时，不让返回值及其剩余容量暴露内部存储。
func (a *StrArray) view(s []string) []string {
	if a.mu.IsSafe() {
		return append([]string{}, s...)
	}
	return s
}

// Interfaces 将每个字符串装入独立的接口切片，元素顺序保持不变。
func (a *StrArray) Interfaces() []interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	Array := make([]interface{}, len(a.Array))
	for k, v := range a.Array {
		Array[k] = v
	}
	return Array
}

// Clone 复制当前元素并返回独立数组。副本保留原数组的内部锁设置。
func (a *StrArray) Clone() (newArray *StrArray) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return NewStrArrayFromCopy(a.Array, a.mu.IsSafe())
}

// Clear 移除所有元素并返回原数组对象。
func (a *StrArray) Clear() *StrArray {
	a.mu.Lock()
	if len(a.Array) > 0 {
		a.Array = make([]string, 0)
	}
	a.mu.Unlock()
	return a
}

// Contains 报告是否存在与 value 完全相同的元素。
func (a *StrArray) Contains(value string) bool {
	return a.Search(value) != -1
}

// Search 返回首个完全匹配元素的下标，从 0 起算，找不到返回 -1。
func (a *StrArray) Search(value string) int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return slices.Index(a.Array, value)
}

// Unique 按原顺序去重，保留每个字符串首次出现的位置。
func (a *StrArray) Unique() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	seen := make(map[string]struct{}, len(a.Array))
	dst := a.Array[:0]
	for _, s := range a.Array {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		dst = append(dst, s)
	}
	a.Array = dst
	return a
}

// LockFunc 将底层切片交给回调，启用锁时持有写锁。回调内不要重复获取同一把锁。
func (a *StrArray) LockFunc(f func(Array []string)) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	f(a.Array)
	return a
}

// RLockFunc 将底层切片交给只读回调，启用锁时持有读锁。回调不应修改元素或请求写锁。
func (a *StrArray) RLockFunc(f func(Array []string)) *StrArray {
	a.mu.RLock()
	defer a.mu.RUnlock()
	f(a.Array)
	return a
}

// fillStrings 批量填入同一文本。七个旧指针和一个新指针可共用一次写屏障，末尾不足七项时逐个写入。
func fillStrings(dst []string, v string) {
	if v == "" {
		clear(dst)
		return
	}
	for len(dst) >= 7 {
		dst[0], dst[1], dst[2], dst[3], dst[4], dst[5], dst[6] = v, v, v, v, v, v, v
		dst = dst[7:]
	}
	for i := range dst {
		dst[i] = v
	}
}

// Fill 从指定下标起用 value 填充 num 项。负起点按 0 处理，超出已有长度时逐项追加。
func (a *StrArray) Fill(startIndex int, num int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	start := min(max(startIndex, 0), len(a.Array))
	// 写满原有容量再按单项追加扩容，保留共享数组可见的尾部与增长顺序。
	for num > 0 {
		if start == cap(a.Array) {
			a.Array = append(a.Array, value)
		}
		end := start + min(num, cap(a.Array)-start)
		a.Array = a.Array[:max(len(a.Array), end)]
		fillStrings(a.Array[start:end], value)
		num -= end - start
		start = end
	}
	return a
}

// Chunk 按每组最多 size 项分组。size 小于 1 时返回 nil，未启用锁时与原数组共享底层存储。
func (a *StrArray) Chunk(size int) [][]string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if size < 1 || len(a.Array) == 0 {
		return nil
	}
	parts := make([][]string, 0, 1+(len(a.Array)-1)/size)
	rest := a.Array
	// 非加锁模式返回原有视图，容量延伸到原切片末尾。
	if !a.mu.IsSafe() {
		for len(rest) > 0 {
			w := min(size, len(rest))
			parts = append(parts, rest[:w])
			rest = rest[w:]
		}
		return parts
	}
	// 小组按页复制。首组容量与长度一致时才合并分配，末尾的残组仍单独复制。
	if size <= 16 && len(rest) >= size*4 {
		first := a.view(rest[:size])
		parts = append(parts, first)
		rest = rest[size:]
		if cap(first) == size {
			n := len(rest) - len(rest)%size
			// 每页最多 255 个字符串头。各组容量到此组为止，追加时不会覆盖下一组。
			for page := range slices.Chunk(rest[:n], 255/size*size) {
				parts = slices.AppendSeq(parts, slices.Chunk(slices.Clone(page), size))
			}
			rest = rest[n:]
		}
	}
	for part := range slices.Chunk(rest, size) {
		parts = append(parts, slices.Clone(part))
	}
	return parts
}

// Pad 将数组补足到 size 的绝对值。正数向右补，负数向左补，已有长度足够或绝对值超出 int 范围时不修改。
func (a *StrArray) Pad(size int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := len(a.Array)
	var pad []string
	if size > n {
		a.Array = append(a.Array, make([]string, size-n)...)
		pad = a.Array[n:]
	} else if size != math.MinInt && -size > n {
		k := -size - n
		if n > 0 && k <= cap(a.Array) {
			// 从长度为零、容量为 k 的切片追加整段，必定分配新存储。增长后的容量与从 k 项追加原数组相同。
			dst := append(a.Array[:0:k], make([]string, -size)...)
			copy(dst[k:], a.Array)
			a.Array = dst
		} else {
			a.Array = append(make([]string, k), a.Array...)
		}
		pad = a.Array[:k]
	}
	// 扩展出来的位置已有零值。
	if value != "" {
		fillStrings(pad, value)
	}
	return a
}

// Reverse 原地反转元素顺序并返回原数组对象。
func (a *StrArray) Reverse() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	slices.Reverse(a.Array)
	return a
}

// Join 用 glue 连接各元素，空数组返回空串。
func (a *StrArray) Join(glue string) string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return strings.Join(a.Array, glue)
}

// CountValues 统计每个字符串的出现次数，返回以字符串为键的映射。
func (a *StrArray) CountValues() map[string]int {
	m := make(map[string]int)
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, v := range a.Array {
		m[v]++
	}
	return m
}

// Iterator 从首项开始访问下标和值，回调返回 false 时停止。行为同 [StrArray.IteratorAsc]。
func (a *StrArray) Iterator(f func(k int, v string) bool) {
	a.IteratorAsc(f)
}

// IteratorAsc 按下标递增顺序访问元素，回调返回 false 时停止。启用锁时回调在读锁内执行。
func (a *StrArray) IteratorAsc(f func(k int, v string) bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for k, v := range a.Array {
		if !f(k, v) {
			break
		}
	}
}

// IteratorDesc 按下标递减顺序访问元素，回调返回 false 时停止。启用锁时回调在读锁内执行。
func (a *StrArray) IteratorDesc(f func(k int, v string) bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for i := len(a.Array) - 1; i >= 0; i-- {
		if !f(i, a.Array[i]) {
			break
		}
	}
}

// String 返回方括号内的带引号字符串列表，空数组返回 []。
func (a *StrArray) String() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if len(a.Array) == 0 {
		return "[]"
	}
	// 两侧方括号、每项两个引号、项间逗号合计 3n+1 字节。
	// 标准库转义只会增加长度。如果下界已经超出 int，保留按需扩容的行为。
	size := 1
	for _, x := range a.Array {
		if len(x) > math.MaxInt-size-3 {
			size = 0
			break
		}
		size += len(x) + 3
	}
	var b strings.Builder
	b.Grow(size)
	var local [128]byte
	scratch := local[:0]
	b.WriteByte('[')
	for i, x := range a.Array {
		if i != 0 {
			b.WriteByte(',')
		}
		n := quotePrefix(x)
		b.WriteByte('"')
		b.WriteString(x[:n])
		if n == len(x) {
			b.WriteByte('"')
			continue
		}
		// 切口在码点边界。标准库保留合法的替代字符，对每个损坏字节使用十六进制转义。
		// 起始引号已经写入，只跳过后缀第一个引号，保留其结束引号。
		scratch = strconv.AppendQuote(scratch[:0], x[n:])
		b.Write(scratch[1:])
	}
	b.WriteByte(']')
	return b.String()
}

// quotePrefix 返回双引号内可以确定无须转义的前缀长度。遇到替代字符也交由标准库判断。
func quotePrefix(x string) int {
	// 同时检查八个 ASCII 字节的范围、引号和反斜杠。
	// 若出现借位，整组回到逐码点检查。见 P163。
	const ones = 0x0101010101010101
	const high = ones << 7
	off := 0
	for off <= len(x)-8 {
		w := binary.LittleEndian.Uint64([]byte(x[off : off+8]))
		outside := w | (w - 0x20*ones) | (w + ones)
		special := ((w ^ 0x22*ones) - ones) | ((w ^ 0x5c*ones) - ones)
		if (outside|special)&high != 0 {
			break
		}
		off += 8
	}
	for i, r := range x[off:] {
		if r < 0x80 {
			if r < 0x20 || r == 0x7f || r == '"' || r == '\\' {
				return off + i
			}
			continue
		}
		// 基本汉字、全角 ASCII 形式和中日韩标点块内除 U+3000 外的码点均可打印。
		if r >= 0x4e00 && r <= 0x9fff || r >= 0xff01 && r <= 0xff5e || r >= 0x3001 && r <= 0x303f {
			continue
		}
		if r == '\ufffd' || !strconv.IsPrint(r) {
			return off + i
		}
	}
	return len(x)
}

// MarshalJSON 将当前切片编码为 JSON，返回编码结果和错误。
func (a *StrArray) MarshalJSON() ([]byte, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return json.Marshal(a.Array)
}

// hasControl 判断是否含有 JSON 字符串中必须转义的控制字符。
func hasControl(data []byte) bool {
	// 从低字节起，第一个小于 32 的字节减去 32 后最高位置一。见 P169。
	const low uint64 = 0x2020202020202020
	var i int
	for i <= len(data)-8 {
		w := binary.LittleEndian.Uint64(data[i:])
		if (w-low)&^w&0x8080808080808080 != 0 {
			return true
		}
		i += 8
	}
	for _, v := range data[i:] {
		if v < 0x20 {
			return true
		}
	}
	return false
}

// listCaps 依次记录本进程逐项追加字符串时的容量，零为未记录。只保存数字，表外照常追加。
var listCaps [64]atomic.Int64

// listCapacity 找到首个足够的容量。若记录不足，只预留已知的最后一档。见 P172。
func listCapacity(count int) (capacity, next int) {
	for capacity < count && next < len(listCaps) {
		c := int(listCaps[next].Load())
		if c == 0 {
			break
		}
		capacity = c
		next++
	}
	return capacity, next
}

// plainList 只解码无转义的紧凑字符串数组。其他输入返回 nil，让标准库处理全部原始字节。
func plainList(b []byte) []string {
	if len(b) < 4 || string(b[:2]) != `["` || string(b[len(b)-2:]) != `"]` {
		return nil
	}
	data := b[2 : len(b)-2]
	if bytes.IndexByte(data, '\\') >= 0 || !utf8scan.Valid(data) || hasControl(data) {
		return nil
	}
	// 除首尾外，双引号只能成对出现在分隔符中。
	count := 1
	for rest := data; ; {
		n := bytes.IndexByte(rest, '"')
		if n < 0 {
			break
		}
		if len(rest)-n < 3 || string(rest[n:n+3]) != `","` {
			return nil
		}
		count++
		rest = rest[n+3:]
	}

	// 短项最多共用 4 KiB，长项单独复制。块耗尽后清除引用，空串也不会留住长项。见 P170。
	capacity, next := listCapacity(count)
	out := make([]string, 0, capacity)
	var block string
	for data := b[2:]; ; {
		n := bytes.IndexByte(data, '"')
		if len(block) < n {
			block = string(data[:min(len(data), max(4096, n))])
		}
		out = append(out, block[:n])
		if cap(out) != capacity && next < len(listCaps) {
			// 并发重开不同长度的清单，在同一档也会得到相同的容量。
			capacity = cap(out)
			listCaps[next].Store(int64(capacity))
			next++
		}
		if n == len(data)-2 {
			return out
		}
		skip := n + 3
		data = data[skip:]
		if skip >= len(block) {
			block = ""
		} else {
			block = block[skip:]
		}
	}
}

// UnmarshalJSON 从 JSON 读取字符串数组并更新接收者，解码失败时不修改原内容。可用于零值接收者。
// 无转义的紧凑数组中，短项可共享最多 4 KiB 的副本，不引用输入字节。
func (a *StrArray) UnmarshalJSON(b []byte) error {
	values := plainList(b)
	if values == nil {
		// 单独保存后备结果，只在确有需要时才把切片地址交给解码器。
		var decoded []string
		if err := json.Unmarshal(b, &decoded); err != nil {
			return err
		}
		values = decoded
	}
	a.SetArray(values)
	return nil
}

// importCells 仅对元素类型明确的列逐项追加。短值共用最多 4 KiB 的副本，长值单独保存。
func importCells[T int | int64 | float64 | []byte](src []T) []string {
	out := make([]string, len(src))
	var b strings.Builder
	// 最接近零的负数写成 -0. 后接 323 个零和末位 5。
	var tmp [327]byte
	for i, v := range src {
		var raw []byte
		switch x := any(v).(type) {
		case int:
			if uint(x) < 100 {
				out[i] = strconv.Itoa(x)
				continue
			}
			raw = strconv.AppendInt(tmp[:0], int64(x), 10)
		case int64:
			if uint64(x) < 100 {
				out[i] = strconv.FormatInt(x, 10)
				continue
			}
			raw = strconv.AppendInt(tmp[:0], x, 10)
		case float64:
			raw = strconv.AppendFloat(tmp[:0], x, 'f', -1, 64)
		case []byte:
			raw = x
		}
		if len(raw) < 2 || len(raw) > 1024 || len(src) == 1 {
			out[i] = string(raw)
			continue
		}
		// Builder 只向后写，换批时 Reset 丢弃旧缓存。已取出的字符串仍然有效。
		if b.Cap()-b.Len() < len(raw) {
			b.Reset()
			// 以当前长度估计后续用量，先限制项数避免乘法溢出。见 P174。
			b.Grow(min(4096, min(len(src)-i, 1024)*max(4, len(raw))))
		}
		start := b.Len()
		b.Write(raw)
		out[i] = b.String()[start:]
	}
	return out
}

// UnmarshalValue 将字符串和字节切片当作 JSON 解析，其他输入转换为字符串切片。
// 导入切片不会与调用方共享底层数组。JSON 解析失败时返回错误并保留原内容。
func (a *StrArray) UnmarshalValue(value interface{}) error {
	var values []string
	switch src := value.(type) {
	case string, []byte:
		return a.UnmarshalJSON(convert.E到字节集(value))
	case []string:
		values = make([]string, len(src))
		copy(values, src)
	case []any:
		values = make([]string, len(src))
		for i, v := range src {
			values[i] = convert.E到文本(v)
		}
	case []int:
		values = importCells(src)
	case []int64:
		values = importCells(src)
	case []float64:
		values = importCells(src)
	case [][]byte:
		values = importCells(src)
	case nil:
	default:
		v := reflect.ValueOf(value)
		if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
			values = []string{convert.E到文本(value)}
			break
		}
		values = make([]string, v.Len())
		// 具名容器的元素也可能是普通 string。具名元素仍需遵守自定义的格式。
		if v.Type().Elem() == reflect.TypeFor[string]() {
			reflect.Copy(reflect.ValueOf(values), v)
			break
		}
		for i := range values {
			values[i] = convert.E到文本(v.Index(i).Interface())
		}
	}
	a.SetArray(values)
	return nil
}

// New文本型数组 创建启用内部读写锁的空文本数组。下标从 0 开始。
func New文本型数组() *StrArray {
	return NewStrArraySize(0, 0, true)
}

// E加入成员 在数组末尾添加一个字符串。
func (a *StrArray) E加入成员(s string) {
	a.Append(s)
}

// E取数组成员数 返回当前数组中的字符串数量。
func (a *StrArray) E取数组成员数() int {
	return a.Len()
}

// E删除成员 移除指定下标的成员，下标从 0 开始，越界时不修改数组。
func (a *StrArray) E删除成员(欲删除的位置 int) {
	a.Remove(欲删除的位置)
}

// E清除数组 移除全部成员，清空后仍可继续加入成员。
func (a *StrArray) E清除数组() {
	a.Clear()
}

// E数组排序 按字符串字典序原地排序。传 true 为降序，传 false 为升序。参见 [StrArray.Sort]。
func (a *StrArray) E数组排序(是否降序 bool) {
	a.Sort(是否降序)
}

// E插入成员 在指定下标之前插入新成员。位置从 0 开始，等于数组长度时追加，越界时会 panic。
func (a *StrArray) E插入成员(欲插入的位置 int, 欲插入的成员数据 string) {
	a.InsertBefore(欲插入的位置, 欲插入的成员数据)
}

// E取值 返回指定下标的字符串。下标从 0 开始，越界时会 panic。
func (a *StrArray) E取值(i int) string {
	return a.Get(i)
}
