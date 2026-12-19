package ssh

import (
	"bytes"
	"errors"
	"io"
	"math"
	"math/big"
	"testing"
	"testing/iotest"
)

// testSink 对写入和关闭分别注入结果，以区分拷贝完成和落盘成功。
type testSink struct {
	data               bytes.Buffer
	short, closed      bool
	writeErr, closeErr error
}

// Write 保存实际收到的字节，按用例返回短写或错误。
func (s *testSink) Write(p []byte) (int, error) {
	if s.writeErr != nil {
		return 0, s.writeErr
	}
	if s.short {
		p = p[:len(p)-1]
	}
	return s.data.Write(p)
}

// Close 记录关闭动作并返回写入后错误。
func (s *testSink) Close() error { s.closed = true; return s.closeErr }

// idle 模拟一次既未读到数据也无错误的源。
type idle struct{}

// Read 不消耗输入，确保传输循环能终止。
func (idle) Read([]byte) (int, error) { return 0, nil }

// Test传输失败属性 末次读同时包含数据和 EOF 时必须保留数据，任一步失败都要关闭而且不能报告完成。
func Test传输失败属性(t *testing.T) {
	stream := func() io.Reader { return iotest.DataErrReader(bytes.NewBufferString("abc")) }
	fault := errors.New("传输错误")
	for _, tc := range []struct {
		name string
		src  io.Reader
		size int64
		dst  *testSink
		want error
	}{
		{"正常", stream(), 3, &testSink{}, nil},
		{"短写", stream(), 3, &testSink{short: true}, io.ErrShortWrite},
		{"写错误", stream(), 3, &testSink{writeErr: fault}, fault},
		{"关闭错误", stream(), 3, &testSink{closeErr: fault}, fault},
		{"读错误", io.MultiReader(bytes.NewBufferString("abc"), iotest.ErrReader(fault)), 3, &testSink{}, fault},
		{"无进展", idle{}, 3, &testSink{}, io.ErrNoProgress},
		{"增长", stream(), 2, &testSink{}, errors.New("变长")},
		{"缩短", stream(), 4, &testSink{}, errors.New("变短")},
	} {
		done := 0
		err := transfer(tc.dst, tc.src, tc.size, func(p int) {
			if p == 100 {
				done++
				if !tc.dst.closed {
					t.Fatal("关闭前报告成功")
				}
			}
		})
		if !tc.dst.closed || (err == nil) != (tc.want == nil) || tc.size == 3 && !errors.Is(err, tc.want) {
			t.Errorf("%s 关闭 %t，错误 %v", tc.name, tc.dst.closed, err)
		}
		if err == nil && (done != 1 || tc.dst.data.String() != "abc") || err != nil && done != 0 {
			t.Errorf("%s 完成 %d 次，写入 %q", tc.name, done, tc.dst.data.String())
		}
	}
}

// Test传输百分比属性 对照任意精度算术，覆盖接近最大文件长度的舍入边界。
func Test传输百分比属性(t *testing.T) {
	for _, size := range []int64{1, 2, 99, 100, 101, 1024, 1 << 53, 1<<60 + 1, math.MaxInt64} {
		for i := int64(0); i < size && i < 1024; i++ {
			for _, copied := range []int64{i, size - 1 - i, size / 1024 * i} {
				numerator := new(big.Int).Mul(big.NewInt(copied), big.NewInt(100))
				want := numerator.Quo(numerator, big.NewInt(size)).Int64()
				if got := progress(copied, size); got != int(want) || got < 0 || got >= 100 {
					t.Fatalf("%d/%d 得到 %d，期望 %d", copied, size, got, want)
				}
			}
		}
	}
}
