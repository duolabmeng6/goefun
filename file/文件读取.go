package file

import (
	"bytes"
	"io"
	"math/bits"
	"strings"
)

// E是否在文件尾 判断下次读取是否已到文件尾。可传 true 同时检查文本终止字节 0 和 26。
// 检查不移动位置，文件号无效时返回 false。
func E是否在文件尾(文件号 int, 检查文本 ...bool) bool {
	h := 取得(文件号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	n := h.长度()
	if n < 0 || len(检查文本) > 1 {
		return false
	}
	if h.位置 >= n {
		return true
	}
	if len(检查文本) == 0 || !检查文本[0] {
		return false
	}
	var b [1]byte
	got, err := h.ReadAt(b[:], int64(h.位置))
	return got == 1 && err == nil && (b[0] == 0 || b[0] == 26)
}

// E读入字节集 从当前位置读取至多指定长度的字节，按实际长度移动位置。
// 读到文件尾时可能少于指定长度。读取失败返回空切片，并将有效文件移到末尾。
func E读入字节集(文件号, 长度 int) []byte {
	h := 取得(文件号)
	if h == nil {
		return []byte{}
	}
	defer h.组.Unlock()
	n := h.长度()
	if n < 0 {
		return []byte{}
	}
	if 长度 < 0 || h.位置 > n || h.权限&E读入 == 0 {
		h.位置 = n
		return []byte{}
	}
	if 长度 > n-h.位置 {
		长度 = n - h.位置
	}
	if end := h.位置 + 长度; h.可访问末尾(h.位置, end) != end {
		h.位置 = n
		return []byte{}
	}
	b := make([]byte, 长度)
	if len(b) > 0 {
		if _, err := h.ReadAt(b, int64(h.位置)); err != nil {
			h.位置 = n
			return []byte{}
		}
	}
	h.位置 += len(b)
	return b
}

// E读入文本 传入路径时读取完整文件，传入文件号时从当前位置读取文本。
//
// 路径形式保留全部原始字节，忽略读取错误，不接受长度参数。
// 文件号形式可指定最多读取的字节数，省略时读到末尾。遇到字节 0 或 26
// 时丢弃这一字节并停止。指定长度可能截断 UTF-8 字符。失败返回空串，
// 文件号有效且读取失败时移到文件尾。按字节原样读取请用 [E读入字节集]。
func E读入文本[T string | int](文件名或文件号 T, 长度 ...int) string {
	switch v := any(文件名或文件号).(type) {
	case string:
		if len(长度) == 0 {
			return 读取文件全文(v)
		}
	case int:
		if len(长度) <= 1 {
			return 读取文本(v, false, 长度)
		}
	}
	return ""
}

// E读入一行 从当前位置读一行，去掉末尾的 CRLF、LF 或 CR，保留空行。
// 末行没有换行也能读出。失败返回空串并移到文件尾。用 [E是否在文件尾] 区分空行和结束。
func E读入一行(文件号 int) string { return 读取文本(文件号, true, nil) }

// 读取文本 按块寻找结束符，读写位置只增加实际消费的字节数，不受预读影响。
func 读取文本(文件号 int, 按行 bool, 限制 []int) string {
	h := 取得(文件号)
	if h == nil {
		return ""
	}
	defer h.组.Unlock()
	// Linux 支持查询文件描述锁时，允许按上一行的提示试读。32 位平台仍先检查长度是否超出 int。
	if 按行 && bits.UintSize == 64 && h.本机锁 && h.磁盘 != nil && h.保护 == nil &&
		h.行预读 != 0 && h.位置 < h.预读上界 {
		return h.读取磁盘文本(h.预读上界, -1, true)
	}
	n := h.长度()
	if n < 0 {
		return ""
	}
	if h.位置 >= n || h.权限&E读入 == 0 || (len(限制) > 0 && 限制[0] < 0) {
		h.位置 = n
		return ""
	}
	余量 := n - h.位置
	if len(限制) > 0 && 限制[0] < 余量 {
		余量 = 限制[0]
	}
	end := h.位置 + 余量
	if h.磁盘 == nil {
		if h.原文 != "" {
			return 内存文本(h, h.原文, end, 按行)
		}
		return 内存文本(h, h.内存, end, 按行)
	}
	return h.读取磁盘文本(end, n, 按行)
}

// 内存文本 从不可变原文或可编辑的字节集返回独立文本。小片段单独复制，避免长期持有大文件。
func 内存文本[T string | []byte](h *打开项, raw T, end int, line bool) string {
	data := raw[h.位置:end]
	i := 分隔位置(data, line)
	h.位置 += i
	if i < len(data) {
		h.位置++
		if line && data[i] == '\r' && h.位置 < end && data[i+1] == '\n' {
			h.位置++
		}
	}
	s := string(data[:i])
	if h.原文 != "" && len(raw) > 16<<10 && i < len(raw)/2 {
		return strings.Clone(s)
	}
	return s
}

// 分隔位置 查找首个行尾或终止标记，未找到时返回长度。分块限制另一类标记的额外扫描范围。
func 分隔位置[T string | []byte](data T, line bool) int {
	// 直接调用对应的 IndexByte，避免通过回调传递切片时磁盘缓冲区逃逸到堆上。
	find := func(part T, c byte) int {
		if s, ok := any(part).(string); ok {
			return strings.IndexByte(s, c)
		}
		return bytes.IndexByte(any(part).([]byte), c)
	}
	a, b := byte(0), byte(26)
	if line {
		a, b = '\n', '\r'
	}
	for offset := 0; offset < len(data); {
		part := data[offset:]
		if len(part) > 4096 {
			// 大段内存先查 1 KiB、2 KiB，再按 4 KiB 查找。仅有 CR 时，少扫后续记录。
			// 此处至少还剩 4,097 字节，offset+1024 不会溢出。磁盘输入最多只有 4 KiB。
			part = part[:min(offset+1024, 4096)]
		}
		i := find(part, a)
		if i >= 0 {
			part = part[:i]
		}
		if j := find(part, b); j >= 0 {
			return offset + j
		}
		if i >= 0 {
			return offset + i
		}
		offset += len(part)
	}
	return len(data)
}

// 读取磁盘文本 分块读取当前可访问区域，预读不推进位置。终止符可能位于锁边界或缓冲区最后一字节。
// n 为 -1 表示读行时尚未查询文件长度，end 只限定第一次读取的范围。
func (h *打开项) 读取磁盘文本(end, n int, line bool) string {
	var buf [4096]byte
	var out strings.Builder
	// 只在能先查外部锁时调整首块大小。Windows 由系统按实际读取范围检查锁。
	chunk := len(buf)
	if line && h.本机锁 && h.行预读 != 0 {
		chunk = int(h.行预读)
	}
	for h.位置 < end {
		want := min(end-h.位置, chunk)
		chunk = len(buf)
		got, err := h.ReadAt(buf[:want], int64(h.位置))
		i := 分隔位置(buf[:got], line)
		// 只有读满且能在首块内确定换行长度时才省去长度查询。块尾的 CR 可能还有后继 LF。
		if n < 0 && (err != nil || i == got || i+1 == got && buf[i] == '\r') {
			n = h.长度()
			if n < 0 {
				return ""
			}
			h.预读上界 = n
			if h.位置 >= n || h.权限&E读入 == 0 {
				h.位置 = n
				return ""
			}
			end = n
			// 普通短读恰好到尾时可以复用刚读到的字节。范围不符或遇锁才重新读取。
			if got != min(want, n-h.位置) || err != nil && err != io.EOF {
				chunk = want
				continue
			}
		}
		h.位置 += i
		if i < got {
			h.位置++
			if line && buf[i] == '\r' && h.位置 < end {
				var peek [1]byte
				if i+1 < got {
					peek[0] = buf[i+1]
				} else {
					h.ReadAt(peek[:], int64(h.位置))
				}
				if peek[0] == '\n' {
					h.位置++
				}
			}
			if line && h.本机锁 {
				// 只记录上次查询的长度和首块提示，不保留行尾后的字节。
				if n >= 0 {
					h.预读上界 = n
				}
				length := min(out.Len()+i, len(buf)/2-2)
				h.行预读 = uint16(max(128, 2*(length+2)))
			}
			if out.Len() == 0 {
				return string(buf[:i])
			}
		}
		// 长行跨多个整块时按倍数扩容，避免每次只增长少量再复制全部内容。
		if i == got && h.位置 < end && out.Cap() < 1<<20 {
			out.Grow(i)
		}
		out.Write(buf[:i])
		if i < got || err == io.EOF {
			break
		}
		if err != nil || got == 0 {
			h.位置 = n
			return ""
		}
	}
	return out.String()
}
