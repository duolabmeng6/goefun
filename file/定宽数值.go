package file

import (
	"bytes"
	"encoding/binary"
	"io"
)

const 数值块字节 = 64 << 10

// 编码定宽数值 直接在缓冲区尾部按小端序编码定宽数值或切片。
func 编码定宽数值(b *bytes.Buffer, data any) bool {
	b.Grow(binary.Size(data))
	buf, err := binary.Append(b.AvailableBuffer(), binary.LittleEndian, data)
	if err != nil {
		return false
	}
	b.Write(buf)
	return true
}

// 解码定宽数值块 按首块大小分配缓冲区，逐块读满后按小端序解码到数值切片。
func 解码定宽数值块(r io.Reader, buf *[]byte, data any) bool {
	n := binary.Size(data)
	if cap(*buf) < n {
		*buf = make([]byte, n)
	}
	block := (*buf)[:n]
	if _, err := io.ReadFull(r, block); err != nil {
		return false
	}
	_, err := binary.Decode(block, binary.LittleEndian, data)
	return err == nil
}
