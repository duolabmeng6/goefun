package zlib

import (
	"bytes"
	"compress/zlib"
	"sync"
)

const 压缩分界长度 = 13

// 每次调用独占压缩器。归还前解除对结果切片的引用。
var writers = sync.Pool{New: func() any {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	return func(data []byte) ([]byte, error) {
		w.Reset(&buf)
		out, err := compress(w, &buf, data)
		buf = bytes.Buffer{}
		return out, err
	}
}}

// Zlib压缩数据 将输入压缩为至少 13 字节的 zlib 数据流。
//
// 输入不足 13 字节时跳过压缩，直接返回原切片和 nil。
func Zlib压缩数据(data []byte) ([]byte, error) {
	if len(data) < 压缩分界长度 {
		return data, nil
	}
	encode := writers.Get().(func([]byte) ([]byte, error))
	out, err := encode(data)
	writers.Put(encode)
	return out, err
}

// compress 生成可由长度阈值识别的独立数据流。
func compress(w *zlib.Writer, buf *bytes.Buffer, data []byte) ([]byte, error) {
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil || buf.Len() >= 压缩分界长度 {
		return buf.Bytes(), err
	}

	// 压缩结果过短时，重写数据流并用 Flush 加入同步标记，避免解压时被当作原文。
	buf.Reset()
	w.Reset(buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Flush(); err != nil {
		return nil, err
	}
	err := w.Close()
	return buf.Bytes(), err
}

// Zlib解压数据 还原长度至少为 13 字节的 zlib 数据流。
//
// 输入不足 13 字节时，即使是合法的 zlib 数据流也直接返回原切片和 nil。
// 其他输入若格式错误或校验失败，则返回 nil 和错误。
func Zlib解压数据(data []byte) ([]byte, error) {
	if len(data) < 压缩分界长度 {
		return data, nil
	}
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var out bytes.Buffer
	if _, err := out.ReadFrom(r); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
