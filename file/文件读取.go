package file

import (
	"bufio"
	"bytes"
	"io"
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
			return string(E读入文件(v))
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
	r := bufio.NewReader(io.NewSectionReader(h, int64(h.位置), int64(余量)))
	var out bytes.Buffer
	for {
		b, err := r.ReadByte()
		if err == io.EOF {
			return out.String()
		}
		if err != nil {
			h.位置 = n
			return ""
		}
		h.位置++
		if 按行 {
			if b == '\r' {
				if next, _ := r.Peek(1); len(next) == 1 && next[0] == '\n' {
					h.位置++
				}
				return out.String()
			}
			if b == '\n' {
				return out.String()
			}
		} else if b == 0 || b == 26 {
			return out.String()
		}
		out.WriteByte(b)
	}
}
