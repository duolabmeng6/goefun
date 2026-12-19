package file

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"time"
)

// E写出字节集 从当前位置依次覆盖写入一段或多段字节，成功后位置移到写入内容之后。
// 无写权限、区域被锁或写入出错时返回 false。磁盘写入中途出错可能已修改部分内容。
func E写出字节集(文件号 int, 数据 ...[]byte) bool {
	if len(数据) == 0 {
		return false
	}
	return 编辑(文件号, 合并字节(数据), false, 0)
}

// E插入字节集 将一段或多段字节插入当前位置，后续数据后移，位置保持不变。
// 需要读写权限。失败返回 false，磁盘操作中途出错时可能已修改部分内容。
func E插入字节集(文件号 int, 数据 ...[]byte) bool {
	if len(数据) == 0 {
		return false
	}
	return 编辑(文件号, 合并字节(数据), true, 0)
}

// 合并字节 单段输入仅在同步写入期间借用。多个分段才需要分配合并缓冲区。
func 合并字节(parts [][]byte) []byte {
	if len(parts) == 1 {
		return parts[0]
	}
	return bytes.Join(parts, nil)
}

// E写出文本 将文本、数值、逻辑值或时间依次写到当前位置，不附加换行。
// 字节集和其他不支持的类型被跳过。无可写参数或写入失败返回 false。
func E写出文本(文件号 int, 文本 ...any) bool {
	return 写文本(文件号, 文本, false, false)
}

// E写文本行 将每个可转换的参数分别写成一行，每行末尾添加 CRLF。
// 支持的参数同 [E写出文本]，成功返回 true。
func E写文本行(文件号 int, 文本 ...any) bool {
	return 写文本(文件号, 文本, true, false)
}

// E插入文本 在当前位置插入一段或多段文本，保留原有数据和位置。
// 需要读写权限，参数转换同 [E写出文本]。成功返回 true。
func E插入文本(文件号 int, 文本 ...any) bool {
	return 写文本(文件号, 文本, false, true)
}

// E插入文本行 在当前位置插入一行或多行文本，每行末尾添加 CRLF。
// 需要读写权限，参数转换同 [E写出文本]。成功后位置停留在首行开头。
func E插入文本行(文件号 int, 文本 ...any) bool {
	return 写文本(文件号, 文本, true, true)
}

// 写文本 只转换支持的内置类型，避免执行未知对象的格式化方法。
func 写文本(号 int, 内容 []any, 换行, 插入 bool) bool {
	var b bytes.Buffer
	valid := false
	for _, v := range 内容 {
		switch x := v.(type) {
		case string:
			b.WriteString(x)
		case bool:
			if x {
				b.WriteString("真")
			} else {
				b.WriteString("假")
			}
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
			fmt.Fprint(&b, x)
		case time.Time:
			b.WriteString(x.Format("2006-01-02 15:04:05"))
		default:
			continue
		}
		valid = true
		if 换行 {
			b.WriteString("\r\n")
		}
	}
	return valid && 编辑(号, b.Bytes(), 插入, 0)
}

// E删除数据 从当前位置删除指定字节数，最多删到末尾。后续数据前移，位置不变。
// 需要读写权限。负长度、区域被锁或操作失败返回 false。磁盘错误可能造成部分修改。
func E删除数据(文件号, 字节数 int) bool {
	if 字节数 < 0 {
		return false
	}
	return 编辑(文件号, nil, true, 字节数)
}

// 编辑 在同一把锁内检查权限、计算影响范围并移动数据。插入和删除均保留原位置。
func 编辑(号 int, 数据 []byte, 移动 bool, 删除 int) bool {
	h := 取得(号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	if h.权限&E写出 == 0 || (移动 && h.权限&E读入 == 0) {
		return false
	}
	n, pos := h.长度(), h.位置
	if n < 0 || len(数据) > math.MaxInt-pos {
		return false
	}
	if 删除 > 0 && pos >= n {
		return true
	}
	if 删除 > 0 && 删除 > n-pos {
		删除 = n - pos
	}
	end := pos + len(数据)
	if 移动 && n > pos {
		if len(数据) > math.MaxInt-n {
			return false
		}
		end = n + len(数据)
	}
	start := pos
	if start > n && len(数据) > 0 {
		start = n
	}
	if end != h.可访问末尾(start, end) || (h.磁盘 == nil && end > 内存容量) {
		return false
	}
	// 首次从头写入时取得独立的字符串副本。后续编辑先转回字节切片，已经读出的文本不受影响。
	if h.磁盘 == nil && n == 0 && pos == 0 && cap(h.内存) == 0 {
		h.原文 = string(数据)
		if !移动 {
			h.位置 = len(数据)
		}
		return true
	}
	if h.原文 != "" && (len(数据) > 0 || 删除 > 0) {
		// 预留这次编辑所需空间，避免刚转为字节切片就再次扩容。
		capacity := n
		if end > capacity {
			capacity = end
		}
		h.内存 = make([]byte, n, capacity)
		copy(h.内存, h.原文)
		h.原文 = ""
	}
	if h.保护 != nil {
		if h.保护.写入失败 || end > 加密文件容量 {
			return false
		}
		old := h.内存
		h.内存 = append([]byte(nil), old...)
		if !h.改动(pos, n, 数据, 移动, 删除) || !h.保存密文() {
			h.内存 = old
			return false
		}
	} else if !h.改动(pos, n, 数据, 移动, 删除) {
		return false
	}
	if !移动 {
		h.位置 += len(数据)
	}
	return true
}

// 改动 按检查过的范围执行搬移和写入，位置只在整个编辑成功后提交。
func (h *打开项) 改动(pos, n int, 数据 []byte, 移动 bool, 删除 int) bool {
	if 移动 && n > pos && (len(数据) > 0 || 删除 > 0) {
		if !h.搬移(pos+删除, n, pos+len(数据)) {
			return false
		}
		if 删除 > 0 && !h.缩短(n-删除) {
			return false
		}
	}
	if len(数据) > 0 && h.写入(数据, pos) != nil {
		return false
	}
	return true
}

const 内存容量 = 256 << 20

// 写入 在指定偏移覆盖字节。内存文件扩展时，跳过的空隙用零填充。
func (h *打开项) 写入(b []byte, 位置 int) error {
	if h.磁盘 != nil && h.保护 == nil {
		_, err := h.磁盘.WriteAt(b, int64(位置))
		return err
	}
	end := 位置 + len(b)
	if end > 内存容量 {
		return os.ErrInvalid
	}
	if end > len(h.内存) {
		h.内存 = append(h.内存, make([]byte, end-len(h.内存))...)
	}
	copy(h.内存[位置:], b)
	return nil
}

// 缩短 删除末尾的多余字节，调用前已检查偏移和权限。
func (h *打开项) 缩短(n int) bool {
	if h.磁盘 != nil && h.保护 == nil {
		return h.磁盘.Truncate(int64(n)) == nil
	}
	h.内存 = h.内存[:n]
	return true
}

// 搬移 对内存使用支持重叠的 copy。磁盘分块搬移，向后移动从尾部复制，向前移动从头部复制。
func (h *打开项) 搬移(首, 尾, 目标 int) bool {
	if 首 >= 尾 || 首 == 目标 {
		return true
	}
	if h.磁盘 == nil || h.保护 != nil {
		return h.写入(h.内存[首:尾], 目标) == nil
	}
	size := 64 << 10
	if size > 尾-首 {
		size = 尾 - 首
	}
	b := make([]byte, size)
	delta := 目标 - 首
	for 首 < 尾 {
		if len(b) > 尾-首 {
			b = b[:尾-首]
		}
		from := 首
		if delta > 0 {
			尾 -= len(b)
			from = 尾
		} else {
			首 += len(b)
		}
		if _, err := h.ReadAt(b, int64(from)); err != nil || h.写入(b, from+delta) != nil {
			return false
		}
	}
	return true
}
