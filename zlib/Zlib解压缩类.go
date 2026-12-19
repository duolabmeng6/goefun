package zlib

import (
	"bytes"
	"compress/zlib"
)

const 压缩分界长度 = 13

// Zlib压缩数据 将输入压缩为至少 13 字节的 zlib 数据流。
//
// 输入不足 13 字节时跳过压缩，直接返回原切片和 nil。
func Zlib压缩数据(data []byte) ([]byte, error) {
	if len(data) < 压缩分界长度 {
		return data, nil
	}
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil || buf.Len() >= 压缩分界长度 {
		return buf.Bytes(), err
	}

	// 压缩结果过短时，重写数据流并用 Flush 加入同步标记，避免解压时被当作原文。
	buf.Reset()
	w.Reset(&buf)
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
