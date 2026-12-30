package file_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test单字段数值属性 在内存和磁盘分别验证所有允许直接读写的类型，含非对齐起点与跨块记录。
func Test单字段数值属性(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		核对单字段(t, h, []int8{-128, -1, 0, 127})
		核对单字段(t, h, []int16{math.MinInt16, math.MaxInt16, -1, 13})
		核对单字段(t, h, []uint16{0, 1, 0x0102, math.MaxUint16})
		核对单字段(t, h, []int32{math.MinInt32, -77, 0, math.MaxInt32})
		核对单字段(t, h, []uint32{0, 1, 0x01020304, math.MaxUint32})
		核对单字段(t, h, []int64{math.MinInt64, 0, math.MaxInt64})
		核对单字段(t, h, []uint64{0, 1, 0x0102030405060708, math.MaxUint64})
		核对单字段(t, h, []float32{0, math.Float32frombits(0x80000000), math.Float32frombits(0x7fc00421), math.Float32frombits(1), float32(math.Inf(-1))})
		核对单字段(t, h, []float64{0, math.Copysign(0, -1), math.Float64frombits(0x7ff8000000001234), math.SmallestNonzeroFloat64, math.Inf(1)})
		核对单字段(t, h, []int32(nil))
		large := make([]uint64, 8193)
		for i := range large {
			large[i] = uint64(i) * 0x1010101010101
		}
		核对单字段(t, h, large)
	})
}

// 核对单字段 使用标准库逐值编码，检查成功时读写双方的底层数组都不与文件或新结果共享。
func 核对单字段[T comparable](t *testing.T, h int, src []T) {
	t.Helper()
	var expected bytes.Buffer
	for _, v := range src {
		testcheck.NoError(t, binary.Write(&expected, binary.LittleEndian, v))
	}
	testcheck.Requiref(t, file.E写出字节集(h, []byte{0xab}), "写入前导字节失败")
	start := file.E取读写位置(h)
	end := start + expected.Len()
	if !file.E写出数据(h, src) || file.E取读写位置(h) != end {
		t.Fatalf("%T 写入位置错误", src)
	}
	clear(src)
	if !file.E移动读写位置(h, start) || !bytes.Equal(file.E读入字节集(h, expected.Len()), expected.Bytes()) {
		t.Fatalf("%T 编码或输入隔离错误", src)
	}
	dst := make([]T, len(src), len(src)+3)
	old := dst[:cap(dst)]
	if !file.E移动读写位置(h, start) || !file.E读入数据(h, &dst) || dst == nil || len(dst) != len(src) || cap(dst) != len(src) || file.E取读写位置(h) != end {
		t.Fatalf("%T 读取错误", src)
	}
	var got bytes.Buffer
	if err := binary.Write(&got, binary.LittleEndian, dst); err != nil || !bytes.Equal(got.Bytes(), expected.Bytes()) {
		t.Fatalf("%T 位模式错误", src)
	}
	if len(dst) > 0 && &old[0] == &dst[0] {
		t.Fatalf("%T 重用了原切片", src)
	}
	var zero T
	for _, v := range old {
		if v != zero {
			t.Fatalf("%T 改写了原切片", src)
		}
	}
	clear(dst)
	if !file.E移动读写位置(h, start) || !bytes.Equal(file.E读入字节集(h, expected.Len()), expected.Bytes()) {
		t.Fatalf("%T 结果影响了文件", src)
	}
	tooLong := make([]T, len(src)+1)
	saved := &tooLong[0]
	var nilTarget *[]T
	if !file.E移动读写位置(h, start) || file.E读入数据(h, &tooLong) || &tooLong[0] != saved || file.E读入数据(h, nilTarget) || file.E取读写位置(h) != start {
		t.Fatalf("%T 失败后没有回滚", src)
	}
	testcheck.Requiref(t, file.E移动读写位置(h, end), "移到记录末尾失败")
}

// Test单字段字节集属性 对照长度前缀和标准库读入结果，覆盖首次写入与编辑后的内存文件。
func Test单字段字节集属性(t *testing.T) {
	for _, n := range []int{0, 1, 480, 481, 511, 512, 513, 4096, 65537} {
		func() {
			h := file.E打开内存文件()
			defer file.E关闭文件(h)
			b := bytes.Repeat([]byte{0xa5}, n)
			ref, err := io.ReadAll(io.LimitReader(bytes.NewReader(b), int64(n)))
			testcheck.NoError(t, err)
			for pass := 0; pass < 2; pass++ {
				testcheck.Requiref(t, file.E移到文件首(h) && file.E写出数据(h, b) && file.E移到文件首(h), "准备文件失败")
				var dst []byte
				if !file.E读入数据(h, &dst) || dst == nil || !bytes.Equal(dst, ref) || cap(dst) != cap(ref) || file.E取读写位置(h) != n+4 {
					t.Fatalf("长度 %d 轮次 %d 读取不符", n, pass)
				}
				clear(dst)
				if !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, n+4), append(binary.LittleEndian.AppendUint32(nil, uint32(n)), b...)) {
					t.Fatalf("长度 %d 文件内容变化", n)
				}
			}
			old := []byte{1, 2, 3}
			dst := old
			if !file.E移到文件首(h) || !file.E写出数据(h, int32(n+1)) || !file.E移到文件首(h) || file.E读入数据(h, &dst) || &dst[0] != &old[0] || file.E取读写位置(h) != 0 {
				t.Fatalf("长度 %d 截断后没有回滚", n)
			}
		}()
	}
}

// Test单字段区域锁 记录跨过 64 KiB 时，首部、中间和末尾的锁均应阻止整个字段读写。
func Test单字段区域锁(t *testing.T) {
	path := fixtureFile(t, "")
	a, b := file.E打开文件(path), file.E打开文件(path)
	defer file.E关闭文件(a)
	defer file.E关闭文件(b)
	src := make([]uint32, 16385)
	for i := range src {
		src[i] = uint32(i + 1)
	}
	testcheck.Requiref(t, file.E写出数据(a, src), "无法准备跨块数据")
	for _, offset := range []int{0, 1023, 65535, 65536, len(src)*4 - 1} {
		testcheck.Requiref(t, file.E锁住文件(a, offset, 1), "位置 %d 加锁失败", offset)
		old := make([]uint32, len(src))
		dst := old
		if file.E读入数据(b, &dst) || &dst[0] != &old[0] || file.E写出数据(b, old) || file.E取读写位置(b) != 0 {
			t.Fatalf("锁在 %d 时读写未回滚", offset)
		}
		for i, x := range old {
			if x != 0 {
				t.Fatalf("锁在 %d 时第 %d 项已被改写", offset, i)
			}
		}
		testcheck.Requiref(t, file.E解锁文件(a, offset, 1), "位置 %d 解锁失败", offset)
	}
	dst := make([]uint32, len(src))
	testcheck.Requiref(t, file.E读入数据(b, &dst), "解锁后无法读取")
	for i, x := range src {
		if dst[i] != x {
			t.Fatalf("第 %d 项发生变化", i)
		}
	}
}
