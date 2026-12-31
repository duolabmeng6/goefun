// Package httpbody 读取带有预计长度或分块传输的 HTTP 正文。
package httpbody

import (
	"bytes"
	"io"
	"sync"
)

// responseBuffers 以 32 KiB 为单位按需分配，每组最多复用 4 MiB。
type responseBuffers [128][]byte

var pool = sync.Pool{New: func() any { return new(responseBuffers) }}

// ReadAll 一直读到结尾，n 为预计字节数，未知时传负数。调用方负责关闭输入流。
// 保留尾部字段和中断时收到的字节。
// 仅为 4 MiB 以内的明确长度预分配。额外预留 MinRead，避免最后一次读取触发扩容。
func ReadAll(r io.Reader, n int64) ([]byte, error) {
	if n >= 0 {
		if n <= bytes.MinRead || n > 4<<20 {
			return io.ReadAll(r)
		}
		buf := bytes.NewBuffer(make([]byte, 0, n+bytes.MinRead))
		_, err := buf.ReadFrom(r)
		return buf.Bytes(), err
	}
	buf := pool.Get().(*responseBuffers)
	blocks := buf[:0]
	var err error
	for err == nil {
		var block []byte
		if i := len(blocks); i < len(buf) {
			block = buf[i]
		}
		if cap(block) == 0 {
			block = make([]byte, 32<<10)
		}
		size := 0
		for size < cap(block) && err == nil {
			var n int
			n, err = r.Read(block[size:cap(block)])
			size += n
		}
		blocks = append(blocks, block[:size])
	}
	// Join 会复制每块有效的字节。空正文也要返回非 nil 的切片。
	data := bytes.Join(blocks, nil)
	if data == nil {
		data = []byte{}
	}
	for _, block := range blocks[:min(len(blocks), len(buf))] {
		clear(block[:cap(block)])
	}
	pool.Put(buf)
	if err == io.EOF {
		err = nil
	}
	return data, err
}
