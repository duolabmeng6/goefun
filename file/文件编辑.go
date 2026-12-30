package file

import (
	"bytes"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// E写出字节集 从当前位置依次覆盖写入一段或多段字节，成功后位置移到写入内容之后。
// 无写权限、区域被锁或写入出错时返回 false。磁盘写入中途出错可能已修改部分内容。
func E写出字节集(文件号 int, 数据 ...[]byte) bool {
	return len(数据) > 0 && 编辑(文件号, "", 合并字节(数据), false, 0)
}

// E插入字节集 将一段或多段字节插入当前位置，后续数据后移，位置保持不变。
// 需要读写权限。失败返回 false，磁盘操作中途出错时可能已修改部分内容。
func E插入字节集(文件号 int, 数据 ...[]byte) bool {
	return len(数据) > 0 && 编辑(文件号, "", 合并字节(数据), true, 0)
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
	var local [128]byte
	b := local[:0]
	valid := false
	for _, v := range 内容 {
		switch x := v.(type) {
		case string:
			if len(内容) == 1 {
				if 换行 {
					return 编辑(号, x, []byte("\r\n"), 插入, 0)
				}
				return 编辑(号, x, nil, 插入, 0)
			}
			b = append(b, x...)
		case bool:
			if x {
				b = append(b, "真"...)
			} else {
				b = append(b, "假"...)
			}
		case int, int8, int16, int32, int64:
			b = strconv.AppendInt(b, reflect.ValueOf(x).Int(), 10)
		case uint, uint8, uint16, uint32, uint64:
			b = strconv.AppendUint(b, reflect.ValueOf(x).Uint(), 10)
		case float32:
			b = strconv.AppendFloat(b, float64(x), 'g', -1, 32)
		case float64:
			b = strconv.AppendFloat(b, x, 'g', -1, 64)
		case time.Time:
			b = x.AppendFormat(b, time.DateTime)
		default:
			continue
		}
		valid = true
		if 换行 {
			b = append(b, '\r', '\n')
		}
	}
	return valid && 编辑(号, "", b, 插入, 0)
}

// E删除数据 从当前位置删除指定字节数，最多删到末尾。后续数据前移，位置不变。
// 需要读写权限。负长度、区域被锁或操作失败返回 false。磁盘错误可能造成部分修改。
func E删除数据(文件号, 字节数 int) bool {
	return 字节数 >= 0 && 编辑(文件号, "", nil, true, 字节数)
}

// 编辑 将前缀与数据作为同一段，在锁内核对整段的权限和范围。插入和删除均保留原位置。
// 写一行时前缀是文本，数据是换行符。字节集记录的前缀是四个原始长度字节。
func 编辑(号 int, 前缀 string, 数据 []byte, 移动 bool, 删除 int) bool {
	h := 取得(号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	if h.权限&E写出 == 0 || (移动 && h.权限&E读入 == 0) {
		return false
	}
	n, pos := h.长度(), h.位置
	size := len(前缀) + len(数据)
	if n < 0 || size < 0 {
		return false
	}
	if 删除 > 0 {
		if pos >= n {
			return true
		}
		删除 = min(删除, n-pos)
	}
	end := pos
	if 移动 {
		end = max(n, pos)
	}
	if size > math.MaxInt-end {
		return false
	}
	end += size
	start := pos
	if size > 0 {
		start = min(start, n)
	}
	if end != h.可访问末尾(start, end) {
		return false
	}
	if h.磁盘 != nil && h.保护 == nil {
		if 移动 && n > pos && (size > 0 || 删除 > 0) {
			if !h.搬移(pos+删除, n, pos+size) {
				return false
			}
			if 删除 > 0 && h.磁盘.Truncate(int64(n-删除)) != nil {
				return false
			}
		}
		if size > 0 {
			if 前缀 != "" {
				block := h.磁盘缓冲(size)
				offset := copy(block, 前缀)
				copy(block[offset:], 数据)
				数据 = block
			}
			if _, err := h.磁盘.WriteAt(数据, int64(pos)); err != nil {
				return false
			}
		}
	} else if end > 内存容量 || !h.编辑内存(前缀, 数据, 移动, 删除, n, end) {
		return false
	}
	if !移动 {
		h.位置 += size
	}
	return true
}

const 内存容量 = 256 << 20

// 编辑内存 在已检查的范围内替换数据。首次整段写入保存为独立字符串，加密文件写入失败时恢复原切片。
func (h *打开项) 编辑内存(prefix string, data []byte, move bool, del, n, end int) bool {
	pos := h.位置
	if h.保护 != nil && (h.保护.写入失败 || end > 加密文件容量) {
		return false
	}
	if h.磁盘 == nil && n == 0 && pos == 0 && cap(h.内存) == 0 {
		var b strings.Builder
		b.Grow(end)
		b.WriteString(prefix)
		b.Write(data)
		h.原文 = b.String()
		return true
	}
	old := h.内存
	if h.保护 != nil {
		h.内存 = bytes.Clone(old)
	}
	size := len(prefix) + len(data)
	if size > 0 || del > 0 {
		// 首次修改时保留已被读取的旧字符串，跳过文件尾后的空隙填零。
		if h.原文 != "" {
			h.内存 = make([]byte, max(n, end))
			copy(h.内存, h.原文)
			h.原文 = ""
		} else if end > n {
			h.内存 = append(h.内存, make([]byte, end-n)...)
		}
		if move && n > pos {
			copy(h.内存[pos+size:], h.内存[pos+del:n])
			h.内存 = h.内存[:end-del]
		}
		if size > 0 {
			pos += copy(h.内存[pos:], prefix)
			copy(h.内存[pos:], data)
		}
	}
	if h.保护 != nil && !h.保存密文() {
		h.内存 = old
		return false
	}
	return true
}

const 磁盘块大小 = 64 << 10

// 磁盘缓冲 只供普通磁盘文件在组锁内依次搬移和写入，每次都先覆盖全部内容。
func (h *打开项) 磁盘缓冲(n int) []byte {
	if n > 磁盘块大小 {
		return make([]byte, n)
	}
	if cap(h.内存) < n {
		h.内存 = make([]byte, 0, n)
	}
	return h.内存[:n]
}

// 搬移 分块移动磁盘数据，向后移动时从末尾开始复制。
func (h *打开项) 搬移(首, 尾, 目标 int) bool {
	if 首 >= 尾 || 首 == 目标 {
		return true
	}
	b := h.磁盘缓冲(min(磁盘块大小, 尾-首))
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
		if _, err := h.ReadAt(b, int64(from)); err != nil {
			return false
		}
		if _, err := h.磁盘.WriteAt(b, int64(from+delta)); err != nil {
			return false
		}
	}
	return true
}
