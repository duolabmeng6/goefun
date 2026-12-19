package array

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/internal/rwmutex"
	"github.com/duolabmeng6/goefun/v3/random"
)

// StrArray 保存有序字符串。请通过 [NewStrArray] 或 [New文本型数组] 初始化。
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
	return &StrArray{
		mu:    rwmutex.New(safe...),
		Array: make([]string, size, cap),
	}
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
	newArray := make([]string, len(Array))
	copy(newArray, Array)
	return &StrArray{
		mu:    rwmutex.New(safe...),
		Array: newArray,
	}
}

// Get 返回指定下标的元素。下标从 0 开始，越界时会 panic。
func (a *StrArray) Get(index int) string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	value := a.Array[index]
	return value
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
	max := len(Array)
	if max > len(a.Array) {
		max = len(a.Array)
	}
	for i := 0; i < max; i++ {
		a.Array[i] = Array[i]
	}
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
	rear := append([]string{}, a.Array[index:]...)
	a.Array = append(a.Array[0:index], value)
	a.Array = append(a.Array, rear...)
	return a
}

// InsertAfter 在指定下标后插入元素并返回原数组对象。下标从 0 开始，应指向已有元素。
func (a *StrArray) InsertAfter(index int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	rear := append([]string{}, a.Array[index+1:]...)
	a.Array = append(a.Array[0:index+1], value)
	a.Array = append(a.Array, rear...)
	return a
}

// Remove 删除并返回指定下标的元素。下标从 0 开始，越界时返回空串。
func (a *StrArray) Remove(index int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index < 0 || index >= len(a.Array) {
		return ""
	}
	// Determine Array boundaries when deleting to improve deletion efficiency。
	if index == 0 {
		value := a.Array[0]
		a.Array = a.Array[1:]
		return value
	} else if index == len(a.Array)-1 {
		value := a.Array[index]
		a.Array = a.Array[:index]
		return value
	}
	// If it is a non-boundary delete,
	// it will involve the creation of an Array,
	// then the deletion is less efficient.
	value := a.Array[index]
	a.Array = append(a.Array[:index], a.Array[index+1:]...)
	return value
}

// RemoveValue 删除首个与 value 相等的元素，返回是否删除成功。
func (a *StrArray) RemoveValue(value string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, x := range a.Array {
		if x == value {
			a.Array = append(a.Array[:i], a.Array[i+1:]...)
			return true
		}
	}
	return false
}

// PushLeft 按参数顺序在数组头部加入元素并返回原数组对象。
func (a *StrArray) PushLeft(value ...string) *StrArray {
	a.mu.Lock()
	a.Array = append(value, a.Array...)
	a.mu.Unlock()
	return a
}

// PushRight 将参数依次加入数组尾部并返回原数组对象。
func (a *StrArray) PushRight(value ...string) *StrArray {
	a.mu.Lock()
	a.Array = append(a.Array, value...)
	a.mu.Unlock()
	return a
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

// PopRands 随机移除并返回指定数量的元素。数量应非负，超过长度时取出全部元素。
func (a *StrArray) PopRands(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size <= 0 {
		return []string{}
	}
	if size > len(a.Array) {
		size = len(a.Array)
	}
	Array := make([]string, size)
	for i := 0; i < size; i++ {
		index := random.E取随机数(0, len(a.Array)-1)
		Array[i] = a.Array[index]
		a.Array = append(a.Array[:index], a.Array[index+1:]...)
	}
	return Array
}

// PopLefts 从头部移除并返回最多 size 项。数量应非负，结果可能共享底层存储。
func (a *StrArray) PopLefts(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	length := len(a.Array)
	if size > length {
		size = length
	}
	value := a.Array[0:size]
	a.Array = a.Array[size:]
	return value
}

// PopRights 从尾部移除并按原顺序返回最多 size 项。数量应非负。未启用锁时后续追加可能覆盖返回切片。
func (a *StrArray) PopRights(size int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	index := len(a.Array) - size
	if index < 0 {
		index = 0
	}
	value := a.Array[index:]
	if a.mu.IsSafe() {
		value = append([]string{}, value...)
	}
	a.Array = a.Array[:index]
	return value
}

// Range 返回从 start 到 end 之前的元素。下标从 0 开始，省略终点时取到末尾。
//
// 负起点按 0 处理，终点应非负，起点大于终点时返回 nil。启用锁时复制结果，否则共享底层存储。
func (a *StrArray) Range(start int, end ...int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	offsetEnd := len(a.Array)
	if len(end) > 0 && end[0] < offsetEnd {
		offsetEnd = end[0]
	}
	if offsetEnd < 0 || start > offsetEnd {
		return nil
	}
	if start < 0 {
		start = 0
	}
	Array := ([]string)(nil)
	if a.mu.IsSafe() {
		Array = make([]string, offsetEnd-start)
		copy(Array, a.Array[start:offsetEnd])
	} else {
		Array = a.Array[start:offsetEnd]
	}
	return Array
}

// SubSlice 从 offset 开始提取指定数量的元素，省略长度时取到末尾。
//
// 负偏移从末尾计算，负长度取偏移之前的元素。偏移越界时返回 nil，启用锁时返回副本。
func (a *StrArray) SubSlice(offset int, length ...int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	size := len(a.Array)
	if len(length) > 0 {
		size = length[0]
	}
	if offset > len(a.Array) {
		return nil
	}
	if offset < 0 {
		offset = len(a.Array) + offset
		if offset < 0 {
			return nil
		}
	}
	if size < 0 {
		offset += size
		size = -size
		if offset < 0 {
			return nil
		}
	}
	if size > len(a.Array)-offset {
		size = len(a.Array) - offset
	}
	end := offset + size
	if a.mu.IsSafe() {
		s := make([]string, size)
		copy(s, a.Array[offset:])
		return s
	} else {
		return a.Array[offset:end]
	}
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
	length := len(a.Array)
	a.mu.RUnlock()
	return length
}

// Slice 返回全部元素。启用锁时返回副本，否则与数组共享底层存储。
func (a *StrArray) Slice() []string {
	Array := ([]string)(nil)
	if a.mu.IsSafe() {
		a.mu.RLock()
		defer a.mu.RUnlock()
		Array = make([]string, len(a.Array))
		copy(Array, a.Array)
	} else {
		Array = a.Array
	}
	return Array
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
	Array := make([]string, len(a.Array))
	copy(Array, a.Array)
	a.mu.RUnlock()
	return NewStrArrayFrom(Array, a.mu.IsSafe())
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
	result := -1
	for index, v := range a.Array {
		if strings.Compare(v, value) == 0 {
			result = index
			break
		}
	}
	a.mu.RUnlock()
	return result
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
	for i := startIndex; i < startIndex+num; i++ {
		if i > len(a.Array)-1 {
			a.Array = append(a.Array, value)
		} else {
			a.Array[i] = value
		}
	}
	return a
}

// Chunk 按每组最多 size 项分组。size 小于 1 时返回 nil，未启用锁时与原数组共享底层存储。
func (a *StrArray) Chunk(size int) [][]string {
	if size < 1 {
		return nil
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	length := len(a.Array)
	chunks := int(math.Ceil(float64(length) / float64(size)))
	var n [][]string
	for i, end := 0, 0; chunks > 0; chunks-- {
		end = (i + 1) * size
		if end > length {
			end = length
		}
		part := a.Array[i*size : end]
		if a.mu.IsSafe() {
			part = append([]string{}, part...)
		}
		n = append(n, part)
		i++
	}
	return n
}

// Pad 将数组补足到 size 的绝对值。正数向右补，负数向左补，已有长度足够时不修改。
func (a *StrArray) Pad(size int, value string) *StrArray {
	a.mu.Lock()
	defer a.mu.Unlock()
	if size == 0 || (size > 0 && size < len(a.Array)) || (size < 0 && size > -len(a.Array)) {
		return a
	}
	n := size
	if size < 0 {
		n = -size
	}
	n -= len(a.Array)
	tmp := make([]string, n)
	for i := 0; i < n; i++ {
		tmp[i] = value
	}
	if size > 0 {
		a.Array = append(a.Array, tmp...)
	} else {
		a.Array = append(tmp, a.Array...)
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
	n := append([]string{}, a.Array...)
	for i := 0; i < size; i++ {
		j := random.E取随机数(i, len(n)-1)
		n[i], n[j] = n[j], n[i]
	}
	return n[:size:size]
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
	buffer := bytes.NewBuffer(nil)
	for k, v := range a.Array {
		buffer.WriteString(v)
		if k != len(a.Array)-1 {
			buffer.WriteString(glue)
		}
	}
	return buffer.String()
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

// UnmarshalJSON 从 JSON 读取字符串数组并更新接收者，格式错误时返回错误。可用于零值接收者。
func (a *StrArray) UnmarshalJSON(b []byte) error {
	if a.mu == nil {
		a.mu = rwmutex.New()
		a.Array = make([]string, 0)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := json.Unmarshal(b, &a.Array); err != nil {
		return err
	}
	return nil
}

// UnmarshalValue 将字符串和字节切片当作 JSON 解析，其他输入转换为字符串切片。解析失败时返回错误。
func (a *StrArray) UnmarshalValue(value interface{}) error {
	if a.mu == nil {
		a.mu = rwmutex.New()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch value.(type) {
	case string, []byte:
		return json.Unmarshal(convert.E到字节集(value), &a.Array)
	default:
		v := reflect.ValueOf(value)
		if !v.IsValid() {
			a.Array = nil
			return nil
		}
		if v.Kind() != reflect.Array && v.Kind() != reflect.Slice {
			a.Array = []string{convert.E到文本(value)}
			return nil
		}
		a.Array = make([]string, v.Len())
		for i := range a.Array {
			a.Array[i] = convert.E到文本(v.Index(i).Interface())
		}
	}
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
