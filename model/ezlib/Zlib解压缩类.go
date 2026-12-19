package ezlib

import (
	"bytes"
	"compress/zlib"
	"io"
)

// Zlib压缩数据 将至少 13 字节的输入压缩为 zlib 数据。
//
// 长度不足 13 字节时原样返回输入切片和 nil，此时结果没有 zlib 头。
func Zlib压缩数据(data []byte) ([]byte, error) {
	if data == nil || len(data) < 13 {
		return data, nil
	}
	var in bytes.Buffer
	var err error
	w := zlib.NewWriter(&in)
	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return in.Bytes(), err
	}
	return in.Bytes(), nil
}

// Zlib解压数据 在内存中还原 zlib 数据。
//
// 输入不足 13 字节时直接返回原切片和 nil。其他格式错误或损坏的数据会返回错误。
func Zlib解压数据(data []byte) ([]byte, error) {
	if data == nil || len(data) < 13 {
		return data, nil
	}

	b := bytes.NewReader(data)
	var out bytes.Buffer
	var err error
	r, err := zlib.NewReader(b)
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(&out, r); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
