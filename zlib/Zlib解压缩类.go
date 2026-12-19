package zlib

import (
	"bytes"
	"compress/zlib"
)

// Zlib压缩数据 将至少 13 字节的输入压缩为 zlib 数据。
//
// 长度不足 13 字节时原样返回输入切片和 nil，此时结果没有 zlib 头。
func Zlib压缩数据(data []byte) ([]byte, error) {
	if len(data) < 13 {
		return data, nil
	}
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	err := w.Close()
	return buf.Bytes(), err
}

// Zlib解压数据 在内存中还原 zlib 数据。
//
// 输入不足 13 字节时直接返回原切片和 nil。其他格式错误或损坏的数据会返回错误。
func Zlib解压数据(data []byte) ([]byte, error) {
	if len(data) < 13 {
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
