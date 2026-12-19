// Copyright 2018 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.
//
// 字符串数组源自 GoFrame garray，含 GoEfun 的中文接口、边界处理与抽样实现。

package array

import (
	"encoding/json"
	"math"
	"math/bits"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/internal/rwmutex"
	"github.com/duolabmeng6/goefun/v3/random"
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
		sum += int(convert.E到整数(v))
	}
	return
}

// Sort 按字符串字典序原地排序。默认升序，首个参数为 true 时降序。
func (a *StrArray) Sort(reverse ...bool) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(reverse) > 0 && reverse[0] {
		sort.Sort(sort.Reverse(sort.StringSlice(a.Array)))
	} else {
		sort.Strings(a.Array)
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
	// 先验证下标再扩容。copy 对重叠的源和目标切片也按原顺序搬移。
	rear := a.Array[index:]
	a.Array = append(a.Array, "")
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
	i := a.search(value)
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

// PopRand 随机移除并返回一个元素，空数组返回空串。
func (a *StrArray) PopRand() string {
	items := a.PopRands(1)
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

// PopRands 随机移除并返回指定数量的元素，保留剩余项的相对顺序。数量非正时返回空切片，超过长度时取出全部元素。
func (a *StrArray) PopRands(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size <= 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	out := make([]string, size)
	// 小批量移动的成本低于建立索引。超过两道阈值后，按排名定位并统一整理剩余成员。
	if len(a.Array) >= 1024 && size >= 64 {
		removeSample(a.Array, out)
		a.Array = a.Array[:len(a.Array)-size]
		return out
	}
	for i := range out {
		index := random.E取随机数(0, len(a.Array)-1)
		out[i] = a.Array[index]
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
	}
	return out
}

// removeSample 按剩余位置抽取，用树状数组记录各段已移除的数量。原数组最后只整理一次。
func removeSample(src, out []string) {
	type block struct {
		mask uint64 // 当前 64 项中的移除位置
		lost int    // 以当前块为末端的树状数组节点中，已移除的总项数
	}
	blocks := make([]block, (len(src)+63)/64)
	step := 1 << (bits.Len(uint(len(blocks))) - 1)
	var ends []int
	for i := range out {
		last := len(src) - i - 1
		rank := random.E取随机数(0, last)
		if rank == last {
			ends = append(ends, i)
		}
		// 每次尝试跳过一段完整块。末块多算的空位排在所有真实成员之后，不会被选中。
		b := 0
		for width := step; width > 0; width >>= 1 {
			next := b + width
			if next > len(blocks) {
				continue
			}
			node := &blocks[next-1]
			live := width*64 - node.lost
			if rank < live {
				node.lost++
			} else {
				b = next
				rank -= live
			}
		}
		// 从可用位置中清掉 rank 个最低位，下一位就是原下标。
		avail := ^blocks[b].mask
		for ; rank > 0; rank-- {
			avail &= avail - 1
		}
		pos := bits.TrailingZeros64(avail)
		blocks[b].mask |= 1 << pos
		out[i] = src[b*64+pos]
	}

	write := 0
	for i, value := range src {
		if blocks[i/64].mask&(1<<(i%64)) == 0 {
			src[write] = value
			write++
		}
	}
	// NewStrArrayFrom 允许调用者持有原切片。逐次左移时旧尾项会保留，按相反顺序还原这些位置。
	for i := len(out) - 1; i >= 0; i-- {
		tail := len(src) - i - 1
		if n := len(ends); n > 0 && ends[n-1] == i {
			src[tail] = out[i]
			ends = ends[:n-1]
		} else {
			src[tail] = src[tail-1]
		}
	}
}

// PopLefts 从头部移除并返回最多 size 项。负数返回空切片，启用锁时返回副本。
func (a *StrArray) PopLefts(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size < 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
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
	if size > len(a.Array) {
		size = len(a.Array)
	}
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
	if start < 0 {
		start = 0
	}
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
	return a.search(value)
}

// search 从前向后查找首个匹配。调用方已经取得读锁或写锁。
func (a *StrArray) search(value string) int {
	for i, x := range a.Array {
		if x == value {
			return i
		}
	}
	return -1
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

// Fill 从指定下标起用 value 填充 num 项。负起点按 0 处理，超出已有长度时逐项追加。
func (a *StrArray) Fill(startIndex int, num int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(a.Array) {
		startIndex = len(a.Array)
	}
	for i := 0; i < num; i++ {
		if startIndex < len(a.Array) {
			a.Array[startIndex] = value
		} else {
			a.Array = append(a.Array, value)
		}
		startIndex++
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
	for rest := a.Array; len(rest) > 0; {
		if len(rest) < size {
			size = len(rest)
		}
		parts = append(parts, a.view(rest[:size]))
		rest = rest[size:]
	}
	return parts
}

// Pad 将数组补足到 size 的绝对值。正数向右补，负数向左补，已有长度足够或绝对值超出 int 范围时不修改。
func (a *StrArray) Pad(size int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size == math.MinInt {
		return a
	}
	width := size
	if width < 0 {
		width = -width
	}
	if width <= len(a.Array) {
		return a
	}
	pad := make([]string, width-len(a.Array))
	for i := range pad {
		pad[i] = value
	}
	if size > 0 {
		a.Array = append(a.Array, pad...)
	} else {
		a.Array = append(pad, a.Array...)
	}
	return a
}

// Rand 随机读取一项，保留原元素。空数组返回空串。
func (a *StrArray) Rand() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if len(a.Array) == 0 {
		return ""
	}
	return a.Array[random.E取随机数(0, len(a.Array)-1)]
}

// Rands 随机读取不同位置的元素，最多取当前长度，原数组不变。数量非正时返回空切片。
func (a *StrArray) Rands(size int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if size <= 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	if size == 1 {
		return []string{a.Array[random.E取随机数(0, len(a.Array)-1)]}
	}
	// 样本很少时只记录交换过的位置，抽取比例较高时直接复制洗牌更省时。
	if size <= len(a.Array)/32 {
		return sparseSample(a.Array, size)
	}
	n := append([]string{}, a.Array...)
	for i := 0; i < size; i++ {
		j := random.E取随机数(i, len(n)-1)
		n[i], n[j] = n[j], n[i]
	}
	return n[:size:size]
}

// sparseSample 按原来的部分洗牌顺序只记录被换过的位置。左侧已输出的成员不再被访问。
func sparseSample(src []string, size int) []string {
	swaps := make(map[int]string, size)
	at := func(i int) string {
		if v, ok := swaps[i]; ok {
			return v
		}
		return src[i]
	}
	out := make([]string, size)
	for i := range out {
		j := random.E取随机数(i, len(src)-1)
		out[i] = at(j)
		swaps[j] = at(i)
	}
	return out
}

// Shuffle 原地打乱数组元素，返回原数组。
func (a *StrArray) Shuffle() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := len(a.Array) - 1; i > 0; i-- {
		j := random.E取随机数(0, i)
		a.Array[i], a.Array[j] = a.Array[j], a.Array[i]
	}
	return a
}

// Reverse 原地反转元素顺序并返回原数组对象。
func (a *StrArray) Reverse() *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, j := 0, len(a.Array)-1; i < j; i, j = i+1, j-1 {
		a.Array[i], a.Array[j] = a.Array[j], a.Array[i]
	}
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
	var b strings.Builder
	b.WriteByte('[')
	for i, x := range a.Array {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Quote(x))
	}
	b.WriteByte(']')
	return b.String()
}

// MarshalJSON 将当前切片编码为 JSON，返回编码结果和错误。
func (a *StrArray) MarshalJSON() ([]byte, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return json.Marshal(a.Array)
}

// UnmarshalJSON 从 JSON 读取字符串数组并更新接收者，解码失败时不修改原内容。可用于零值接收者。
func (a *StrArray) UnmarshalJSON(b []byte) error {
	var values []string
	if err := json.Unmarshal(b, &values); err != nil {
		return err
	}
	a.SetArray(values)
	return nil
}

// UnmarshalValue 将字符串和字节切片当作 JSON 解析，其他输入转换为字符串切片。解析失败时返回错误。
func (a *StrArray) UnmarshalValue(value interface{}) error {
	switch value.(type) {
	case string, []byte:
		return a.UnmarshalJSON(convert.E到字节集(value))
	}
	v := reflect.ValueOf(value)
	var values []string
	switch v.Kind() {
	case reflect.Array, reflect.Slice:
		values = make([]string, v.Len())
		for i := range values {
			values[i] = convert.E到文本(v.Index(i).Interface())
		}
	case reflect.Invalid:
	default:
		values = []string{convert.E到文本(value)}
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
