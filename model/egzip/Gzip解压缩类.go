package egzip

import (
	"bytes"
	"compress/gzip"
	"io"
)

// Gzip压缩数据 把数据压缩为 gzip 格式，返回压缩结果和错误。
//
// 省略级别时使用默认压缩级别，否则使用第一个级别。无效的级别会返回错误。
func Gzip压缩数据(data []byte, level ...int) ([]byte, error) {
	var writer *gzip.Writer
	var buf bytes.Buffer
	var err error
	if len(level) > 0 {
		writer, err = gzip.NewWriterLevel(&buf, level[0])
		if err != nil {
			return nil, err
		}
	} else {
		writer = gzip.NewWriter(&buf)
	}
	if _, err = writer.Write(data); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Gzip解压数据 在内存中还原 gzip 数据。头部、压缩内容或校验不正确时返回错误。
func Gzip解压数据(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(&buf, reader); err != nil {
		return nil, err
	}
	if err = reader.Close(); err != nil {
		return buf.Bytes(), err
	}
	return buf.Bytes(), nil
}
