package gzip_test

import (
	"bytes"
	stdgzip "compress/gzip"
	stdzlib "compress/zlib"
	"io"
	"math/rand"
	"testing"

	"github.com/duolabmeng6/goefun/v2/gzip"
	"github.com/duolabmeng6/goefun/v2/zlib"
)

// Benchmark打包订单 比较短收据、批量 CSV、二进制内容的压缩、还原和不同级别。
func Benchmark打包订单(b *testing.B) {
	raw := make([]byte, 1<<16)
	rand.New(rand.NewSource(386)).Read(raw)
	ticket := []byte("0386,青禾书店,0.00,已签收\r\n")
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"短票据", ticket}, {"整批CSV", bytes.Repeat(ticket, 2048)}, {"二进制", raw},
	} {
		for _, mode := range []struct {
			name           string
			encode, decode func([]byte) ([]byte, error)
		}{
			{"gzip", func(data []byte) ([]byte, error) { return gzip.Gzip压缩数据(data) }, gzip.Gzip解压数据},
			{"zlib", zlib.Zlib压缩数据, zlib.Zlib解压数据},
		} {
			var ref bytes.Buffer
			var w io.WriteCloser
			if mode.name == "gzip" {
				w = stdgzip.NewWriter(&ref)
			} else {
				w = stdzlib.NewWriter(&ref)
			}
			if _, err := w.Write(tc.data); err != nil {
				b.Fatal(err)
			}
			if err := w.Close(); err != nil {
				b.Fatal(err)
			}
			stream := ref.Bytes()
			for _, op := range []string{"压缩", "还原"} {
				b.Run(tc.name+"/"+mode.name+"/"+op, func(b *testing.B) {
					do, in, want := mode.encode, tc.data, stream
					if op == "还原" {
						do, in, want = mode.decode, stream, tc.data
					}
					var out []byte
					var err error
					for b.Loop() {
						out, err = do(in)
						if err != nil {
							b.Fatal(err)
						}
					}
					if !bytes.Equal(out, want) {
						b.Fatal("字节不符")
					}
				})
			}
		}
	}
	for _, level := range []struct {
		name  string
		level int
	}{{"快速", 1}, {"紧凑", 9}, {"原样", 0}, {"只编码", -2}} {
		b.Run("gzip级别/"+level.name, func(b *testing.B) {
			var data []byte
			var err error
			for b.Loop() {
				data, err = gzip.Gzip压缩数据(ticket, level.level)
				if err != nil {
					b.Fatal(err)
				}
			}
			if plain, err := gzip.Gzip解压数据(data); err != nil || !bytes.Equal(plain, ticket) {
				b.Fatal("压缩内容不符", err)
			}
		})
	}
}
