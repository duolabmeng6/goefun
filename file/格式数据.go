package file

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"
)

// E写出数据 从当前位置按小端字节序依次写入一个或多个基本值、切片或数组，成功返回 true。
// 用 [E读入数据] 读回时，字段顺序和宽度须与写入时一致。
//
// int、uint 和 bool 各占 4 字节。int 和 uint 的值须分别在 int32 和 uint32 的范围内。
// false 写为 0，true 写为 1。定宽整数和浮点数按原位宽写入。
//
// string 不能含零字节，写入时在末尾加一个零字节。
// []byte 先写 4 字节的 int32 长度，再写原始字节。
// 其他切片和数组连续写入各元素，不记录长度，读回时须提供相同的元素个数。
//
// time.Time 写为自 1899 年 12 月 30 日 UTC 零点起算的 float64 天数。
// 原始 UTC 日期和天数舍入后的 UTC 日期都须在公元 1 至 9999 年内。
//
// 不支持自定义类型和指针。未提供数据或参数校验失败时返回 false，不写入任何数据。
// 写入失败也返回 false，磁盘错误可能导致部分写入。
func E写出数据(文件号 int, 数据 ...any) bool {
	if len(数据) == 0 {
		return false
	}
	if len(数据) == 1 {
		switch v := 数据[0].(type) {
		case string:
			return strings.IndexByte(v, 0) < 0 && 编辑(文件号, v, []byte{0}, false, 0)
		case []byte:
			if len(v) > math.MaxInt32 {
				return false
			}
			var prefix [4]byte
			binary.LittleEndian.PutUint32(prefix[:], uint32(len(v)))
			return 编辑(文件号, string(prefix[:]), v, false, 0)
		}
		if src, ok := 借用数值字节(数据[0]); ok {
			return 编辑(文件号, "", src, false, 0)
		}
	}
	return 写入记录(文件号, 数据)
}

// 写入记录 预先编码本条记录的全部字段。
func 写入记录(文件号 int, 数据 []any) bool {
	var local [256]byte
	buf := local[:0]
	for i, v := range 数据 {
		var ok bool
		if buf, ok = 编码字段(buf, reflect.ValueOf(v), 数据[i+1:]); !ok {
			return false
		}
	}
	return 编辑(文件号, "", buf, false, 0)
}

// 记录扩容 只在当前变长字段放不下时估算后续字段的字节数。
// 最多向后看 16 个字段，额外预留量不超过 1 MiB。超过这个范围仍可按需写入。
func 记录扩容(buf []byte, n int, more []any) []byte {
	if n <= cap(buf)-len(buf) {
		return buf
	}
	const limit = 1 << 20
	if len(more) > 16 || n > limit || len(buf) > math.MaxInt-limit {
		return slices.Grow(buf, n)
	}
	total := n
	for _, v := range more {
		var extra int
		switch x := v.(type) {
		case string:
			extra = len(x) + 1
		case []byte:
			extra = len(x) + 4
		case int, uint, bool:
			extra = 4
		case time.Time:
			extra = 8
		case int8, uint8, int16, uint16, int32, uint32, int64, uint64, float32, float64,
			[]int8, []int16, []uint16, []int32, []uint32, []int64, []uint64, []float32, []float64:
			extra = binary.Size(x)
		default:
			return slices.Grow(buf, n)
		}
		if extra < 0 || extra > limit-total {
			return slices.Grow(buf, n)
		}
		total += extra
	}
	return slices.Grow(buf, total)
}

const 日期偏移天数 = 25569

// 有效天数 限制在公元 1 年元旦至 10000 年元旦之间，不含上界。两个比较同时排除 NaN 与无穷值。
func 有效天数(days float64) bool { return days >= -693593 && days < 2958466 }

// 编码字段 将一个字段追加到本次记录。复合字段按原有的反射类型和下标顺序递归展开。
func 编码字段(buf []byte, v reflect.Value, more []any) ([]byte, bool) {
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	data := v.Interface()
	order := binary.LittleEndian
	switch x := data.(type) {
	case time.Time:
		year := x.UTC().Year()
		days := float64(x.Unix())/86400 + float64(x.Nanosecond())/86400e9 + 日期偏移天数
		if year < 1 || year > 9999 || !有效天数(days) {
			return nil, false
		}
		return order.AppendUint64(buf, math.Float64bits(days)), true
	case string:
		if strings.IndexByte(x, 0) >= 0 {
			return nil, false
		}
		buf = 记录扩容(buf, len(x)+1, more)
		return append(append(buf, x...), 0), true
	case []byte:
		if len(x) > math.MaxInt32 || len(x) > math.MaxInt-4 {
			return nil, false
		}
		buf = 记录扩容(buf, 4+len(x), more)
		return append(order.AppendUint32(buf, uint32(len(x))), x...), true
	case bool:
		var n uint32
		if x {
			n = 1
		}
		return order.AppendUint32(buf, n), true
	case int:
		if x < math.MinInt32 || x > math.MaxInt32 {
			return nil, false
		}
		return order.AppendUint32(buf, uint32(x)), true
	case uint:
		if uint64(x) > math.MaxUint32 {
			return nil, false
		}
		return order.AppendUint32(buf, uint32(x)), true
	case int8:
		return append(buf, byte(x)), true
	case uint8:
		return append(buf, x), true
	case int16:
		return order.AppendUint16(buf, uint16(x)), true
	case uint16:
		return order.AppendUint16(buf, x), true
	case int32:
		return order.AppendUint32(buf, uint32(x)), true
	case uint32:
		return order.AppendUint32(buf, x), true
	case int64:
		return order.AppendUint64(buf, uint64(x)), true
	case uint64:
		return order.AppendUint64(buf, x), true
	case float32:
		return order.AppendUint32(buf, math.Float32bits(x)), true
	case float64:
		return order.AppendUint64(buf, math.Float64bits(x)), true
	case []int8, []int16, []uint16, []int32, []uint32, []int64, []uint64, []float32, []float64:
		return 编码数值切片(buf, data, more)
	default:
		if v.Type().PkgPath() != "" || (v.Kind() != reflect.Array && v.Kind() != reflect.Slice) {
			return nil, false
		}
		for i := 0; i < v.Len(); i++ {
			var ok bool
			if buf, ok = 编码字段(buf, v.Index(i), nil); !ok {
				return nil, false
			}
		}
		return buf, true
	}
}

// E读入数据 从当前位置将 [E写出数据] 的格式数据读到一个或多个非空指针中。
// 数组和普通切片按现有长度读入，[]byte 使用文件中的长度，时间返回 UTC 值。
// 数据不足、目标类型不支持或读入失败时返回 false，保持所有目标和位置不变。
func E读入数据(文件号 int, 目标 ...any) bool {
	if len(目标) == 0 {
		return false
	}
	h := 取得(文件号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	n := h.长度()
	if n < h.位置 || h.权限&E读入 == 0 {
		return false
	}
	if len(h.组.成员) > 1 {
		n = h.本地可访问末尾(h.位置, n)
	}
	if len(目标) == 1 {
		if handled, ok := 尝试读数值(h, n-h.位置, 目标[0]); handled {
			return ok
		}
	}
	size := 4096
	if h.磁盘 == nil {
		var handled, ok bool
		if h.原文 != "" {
			handled, ok = 读内存记录(h, h.原文, 目标)
		} else {
			handled, ok = 读内存记录(h, h.内存, 目标)
		}
		if handled {
			return ok
		}
		// 复合类型仍由通用解码器处理，短记录无需分配整个预读缓冲区。
		size = min(size, n-h.位置)
	}
	section := io.NewSectionReader(h, int64(h.位置), int64(n-h.位置))
	r := bufio.NewReaderSize(section, size)
	values := make([]reflect.Value, len(目标))
	for i, target := range 目标 {
		v := reflect.ValueOf(target)
		if v.Kind() != reflect.Pointer || v.IsNil() || !v.Elem().CanSet() {
			return false
		}
		values[i] = reflect.New(v.Elem().Type()).Elem()
		if !解码字段(r, section, v.Elem(), values[i]) {
			return false
		}
	}
	used, err := section.Seek(0, io.SeekCurrent)
	if err != nil {
		return false
	}
	for i, v := range values {
		reflect.ValueOf(目标[i]).Elem().Set(v)
	}
	h.位置 += int(used) - r.Buffered()
	return true
}

// 解码字段 解码到临时值。定宽数值切片在分配前核对剩余字节数，字节集按实际可读数据增长。
func 解码字段(r *bufio.Reader, section *io.SectionReader, original, dst reflect.Value) bool {
	if !dst.CanAddr() || !dst.Addr().CanInterface() {
		return false
	}
	read := func(v any) bool { return binary.Read(r, binary.LittleEndian, v) == nil }
	switch target := dst.Addr().Interface().(type) {
	case *time.Time:
		var days float64
		if !read(&days) || !有效天数(days) {
			return false
		}
		*target = 还原日期(days)
	case *string:
		s, err := r.ReadString(0)
		if err != nil {
			return false
		}
		*target = s[:len(s)-1]
	case *[]byte:
		var n int32
		if !read(&n) || n < 0 {
			return false
		}
		b, err := io.ReadAll(io.LimitReader(r, int64(n)))
		if err != nil || len(b) != int(n) {
			return false
		}
		*target = b
	case *bool:
		var x int32
		if !read(&x) {
			return false
		}
		*target = x != 0
	case *int:
		var x int32
		if !read(&x) {
			return false
		}
		*target = int(x)
	case *uint:
		var x uint32
		if !read(&x) {
			return false
		}
		*target = uint(x)
	case *int8, *uint8, *int16, *uint16, *int32, *uint32, *int64, *uint64, *float32, *float64:
		return read(target)
	case *[]int8, *[]int16, *[]uint16, *[]int32, *[]uint32, *[]int64, *[]uint64, *[]float32, *[]float64:
		used, err := section.Seek(0, io.SeekCurrent)
		if err != nil {
			return false
		}
		// section 的位置包含预读字节，r.Buffered() 返回其中尚未消费的字节数。
		remaining := section.Size() - (used - int64(r.Buffered()))
		width := int(dst.Type().Elem().Size())
		if int64(original.Len()) > remaining/int64(width) {
			return false
		}
		s := reflect.MakeSlice(dst.Type(), original.Len(), original.Len())
		dst.Set(s)
		var buf []byte
		chunk := 数值块字节 / width
		for s.Len() > chunk {
			if !解码定宽数值块(r, &buf, s.Slice(0, chunk).Interface()) {
				return false
			}
			s = s.Slice(chunk, s.Len())
		}
		return 解码定宽数值块(r, &buf, s.Interface())
	default:
		if dst.Type().PkgPath() != "" || (dst.Kind() != reflect.Array && dst.Kind() != reflect.Slice) {
			return false
		}
		if dst.Kind() == reflect.Slice {
			dst.Set(reflect.MakeSlice(dst.Type(), original.Len(), original.Len()))
		}
		for i := 0; i < original.Len(); i++ {
			if !解码字段(r, section, original.Index(i), dst.Index(i)) {
				return false
			}
		}
	}
	return true
}

// 还原日期 将校验过的天数按微秒舍入为 UTC 时间。
func 还原日期(days float64) time.Time {
	return time.UnixMicro(int64(math.Round((days - 日期偏移天数) * 86400e6))).UTC()
}
