package file

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"reflect"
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
		if src, ok := 借用数值字节(数据[0]); ok {
			return 编辑(文件号, src, false, 0)
		}
	}
	var b bytes.Buffer
	for _, v := range 数据 {
		if !编码字段(&b, reflect.ValueOf(v)) {
			return false
		}
	}
	return 编辑(文件号, b.Bytes(), false, 0)
}

const 日期偏移天数 = 25569

// 有效天数 限制在公元 1 年元旦至 10000 年元旦之间，不含上界。两个比较同时排除 NaN 与无穷值。
func 有效天数(days float64) bool { return days >= -693593 && days < 2958466 }

// 编码字段 逐个展开数组，平台相关整数先检查范围再固定宽度。
func 编码字段(b *bytes.Buffer, v reflect.Value) bool {
	if !v.IsValid() || !v.CanInterface() {
		return false
	}
	data := v.Interface()
	switch x := data.(type) {
	case time.Time:
		year := x.UTC().Year()
		days := float64(x.Unix())/86400 + float64(x.Nanosecond())/86400e9 + 日期偏移天数
		if year < 1 || year > 9999 || !有效天数(days) {
			return false
		}
		data = days
	case string:
		if strings.IndexByte(x, 0) >= 0 {
			return false
		}
		b.WriteString(x)
		b.WriteByte(0)
		return true
	case []byte:
		if len(x) > math.MaxInt32 || len(x) > math.MaxInt-4 {
			return false
		}
		b.Grow(4 + len(x))
		block := binary.LittleEndian.AppendUint32(b.AvailableBuffer(), uint32(len(x)))
		b.Write(append(block, x...))
		return true
	case bool:
		data = int32(0)
		if x {
			data = int32(1)
		}
	case int:
		if x < math.MinInt32 || x > math.MaxInt32 {
			return false
		}
		data = int32(x)
	case uint:
		if uint64(x) > math.MaxUint32 {
			return false
		}
		data = uint32(x)
	case int8, uint8, int16, uint16, int32, uint32, int64, uint64, float32, float64:
	case []int8, []int16, []uint16, []int32, []uint32, []int64, []uint64, []float32, []float64:
		return 编码数值切片(b, data)
	default:
		if v.Type().PkgPath() != "" || (v.Kind() != reflect.Array && v.Kind() != reflect.Slice) {
			return false
		}
		for i := 0; i < v.Len(); i++ {
			if !编码字段(b, v.Index(i)) {
				return false
			}
		}
		return true
	}
	return 编码定宽数值(b, data)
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
		if dst, ok := 目标[0].(*[]byte); ok && h.磁盘 == nil && len(h.组.成员) == 1 {
			if handled, ok := h.尝试读字节记录(n, dst); handled {
				return ok
			}
		}
	}
	section := io.NewSectionReader(h, int64(h.位置), int64(n-h.位置))
	r := bufio.NewReader(section)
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
		*target = time.UnixMicro(int64(math.Round((days - 日期偏移天数) * 86400e6))).UTC()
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

// 尝试读字节记录 仅从独立内存文件读取一个有长度前缀的字节集，返回是否处理和是否成功。
// 短记录沿用 io.ReadAll 的小缓冲区。大记录在检查完整长度后直接复制到独立结果。
func (h *打开项) 尝试读字节记录(n int, dst *[]byte) (handled, ok bool) {
	if dst == nil || n-h.位置 < 4 {
		return true, false
	}
	start := h.位置 + 4
	var size int
	if h.原文 != "" {
		size = int(binary.LittleEndian.Uint32([]byte(h.原文[h.位置:start])))
	} else {
		size = int(binary.LittleEndian.Uint32(h.内存[h.位置:start]))
	}
	if size < 0 || size > n-start {
		return true, false
	}
	if size < 512 {
		return false, false
	}
	end := start + size
	if h.原文 != "" {
		*dst = append([]byte(nil), h.原文[start:end]...)
	} else {
		*dst = append([]byte(nil), h.内存[start:end]...)
	}
	h.位置 = end
	return true, true
}
