package gzip

import (
	"bytes"
	"compress/gzip"
	"sync"
)

// 复用默认级别的压缩器。每次调用交出结果后解除对输出切片的引用。
var writers = sync.Pool{New: func() any {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	return func(data []byte) ([]byte, error) {
		w.Reset(&buf)
		out, err := compress(w, &buf, data)
		buf = bytes.Buffer{}
		return out, err
	}
}}

// Gzip压缩数据 把数据压缩为 gzip 格式，返回压缩结果和错误。
//
// 省略级别时使用默认压缩级别，否则使用第一个级别。无效的级别会返回错误。
func Gzip压缩数据(data []byte, level ...int) ([]byte, error) {
	if len(level) == 0 || level[0] == gzip.DefaultCompression {
		encode := writers.Get().(func([]byte) ([]byte, error))
		out, err := encode(data)
		writers.Put(encode)
		return out, err
	}
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, level[0])
	if err != nil {
		return nil, err
	}
	return compress(w, &buf, data)
}

// compress 完成一个独立数据流，关闭后才能取出尾部校验值。
func compress(w *gzip.Writer, buf *bytes.Buffer, data []byte) ([]byte, error) {
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Gzip解压数据 在内存中还原 gzip 数据。头部、压缩内容或校验不正确时返回错误。
func Gzip解压数据(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	_, err = buf.ReadFrom(reader)
	closeErr := reader.Close()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), closeErr
}
