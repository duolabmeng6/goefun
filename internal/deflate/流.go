// Package deflate 为 gzip 和 zlib 共用内存缓冲的管理逻辑。
package deflate

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"io"
	"sync"
)

// Stream 按格式和级别分别复用编解码器，使用后不能复制。
type Stream struct {
	zlib    bool
	writers [gzip.BestCompression - gzip.HuffmanOnly + 1]sync.Pool
	readers sync.Pool
}

// Zlib 接口按长度决定是否压缩或还原。
const minZlib = 13

var (
	Gzip Stream               // Gzip 支持指定压缩级别。
	Zlib = Stream{zlib: true} // Zlib 对短于 13 字节的数据直接透传。
)

// encoder 持有独立的输出缓冲和固定级别的标准库压缩器。
type encoder struct {
	buf bytes.Buffer
	w   interface {
		io.WriteCloser
		Flush() error
		Reset(io.Writer)
	}
}

// Encode 默认使用标准压缩级别。Gzip 接受指定的第一个级别。Zlib 透传的短数据与输入共享内存。
func (s *Stream) Encode(data []byte, levels ...int) ([]byte, error) {
	if s.zlib && len(data) < minZlib {
		return data, nil
	}
	level := gzip.DefaultCompression
	if !s.zlib && len(levels) > 0 {
		level = levels[0]
	}
	// 越界时交给标准库报告级别错误，避免自行构造错误文本。
	i := level - gzip.HuffmanOnly
	var e *encoder
	if uint(i) < uint(len(s.writers)) {
		e, _ = s.writers[i].Get().(*encoder)
	}
	if e == nil {
		e = new(encoder)
		if s.zlib {
			e.w = zlib.NewWriter(&e.buf)
		} else {
			var err error
			e.w, err = gzip.NewWriterLevel(&e.buf, level)
			if err != nil {
				return nil, err
			}
		}
	}
	// Zlib 压缩结果若短到会被误认为原文，再写一遍并加同步标记。
	for flush := false; ; flush = true {
		e.buf.Reset()
		e.w.Reset(&e.buf)
		if _, err := e.w.Write(data); err != nil {
			return nil, err
		}
		if flush {
			if err := e.w.Flush(); err != nil {
				return nil, err
			}
		}
		if err := e.w.Close(); err != nil {
			return nil, err
		}
		if !s.zlib || e.buf.Len() >= minZlib || flush {
			break
		}
	}
	out := e.buf.Bytes()
	e.buf = bytes.Buffer{}
	s.writers[i].Put(e)
	return out, nil
}

// decoder 复用读取器，归还时解除对输入的引用。
type decoder struct {
	src bytes.Reader
	dst bytes.Buffer
	r   io.ReadCloser
}

// Decode 读取整条流并验证校验值。透传的短数据仍与输入共享内存。
func (s *Stream) Decode(data []byte) ([]byte, error) {
	if s.zlib && len(data) < minZlib {
		return data, nil
	}
	d, _ := s.readers.Get().(*decoder)
	if d == nil {
		d = new(decoder)
	}
	d.src.Reset(data)
	var err error
	switch r := d.r.(type) {
	case *gzip.Reader:
		err = r.Reset(&d.src)
	case zlib.Resetter:
		err = r.Reset(&d.src, nil)
	default:
		if !s.zlib {
			d.r, err = gzip.NewReader(&d.src)
		} else {
			d.r, err = zlib.NewReader(&d.src)
		}
	}
	if err != nil {
		return nil, err
	}
	_, err = d.dst.ReadFrom(d.r)
	closeErr := d.r.Close()
	if err != nil {
		return nil, err
	}
	d.src.Reset(nil)
	if r, ok := d.r.(*gzip.Reader); ok {
		r.Header = gzip.Header{}
	}
	out := d.dst.Bytes()
	// 小结果复制后清空缓存。大结果把整块内存交给调用者。
	if d.dst.Cap() <= 1<<20 {
		out = bytes.Clone(out)
		clear(d.dst.Bytes())
		d.dst.Reset()
	} else {
		d.dst = bytes.Buffer{}
	}
	s.readers.Put(d)
	return out, closeErr
}
