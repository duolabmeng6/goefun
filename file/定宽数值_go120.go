//go:build !go1.23

package file

import (
	"bytes"
	"encoding/binary"
	"io"
)

// 编码定宽数值 在 Go 1.23 之前按小端序写入定宽数值或切片。
func 编码定宽数值(b *bytes.Buffer, data any) bool {
	return binary.Write(b, binary.LittleEndian, data) == nil
}

// 解码定宽数值块 在 Go 1.23 之前由 binary.Read 为每块分配缓冲区并按小端序解码。
func 解码定宽数值块(r io.Reader, _ *[]byte, data any) bool {
	return binary.Read(r, binary.LittleEndian, data) == nil
}
