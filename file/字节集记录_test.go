package file_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test字节集记录容量 用同一份连续记录核对短字节集的容量。每次读完修改新切片，不得影响下一次读取。
func Test字节集记录容量(t *testing.T) {
	const limit = 1024
	body := make([]byte, limit)
	for i := range body {
		body[i] = byte(i*211 + 5)
	}
	var raw []byte
	for n := 0; n <= limit; n++ {
		raw = binary.LittleEndian.AppendUint32(raw, uint32(n))
		raw = append(raw, body[:n]...)
	}
	h := file.E打开内存文件()
	testcheck.Requiref(t, h > 0, "创建内存文件失败")
	defer file.E关闭文件(h)
	testcheck.Requiref(t, file.E写出字节集(h, raw), "准备记录失败")
	for pass := range 2 {
		testcheck.Requiref(t, pass != 1 || (file.E移到文件首(h) && file.E写出字节集(h, raw[:1])), "改写失败")
		testcheck.Requiref(t, file.E移到文件首(h), "定位失败")
		pos := 0
		for n := 0; n <= limit; n++ {
			ref, err := io.ReadAll(io.LimitReader(bytes.NewReader(body), int64(n)))
			testcheck.NoError(t, err)
			old := []byte{1, 2, 3}
			out := old
			pos += 4 + n
			if !file.E读入数据(h, &out) || out == nil || !bytes.Equal(ref, out) || cap(ref) != cap(out) || file.E取读写位置(h) != pos {
				t.Fatalf("改写次数 %d，长度 %d，实得长度 %d 容量 %d，期望容量 %d", pass, n, len(out), cap(out), cap(ref))
			}
			// 调用方可以把切片重新切到容量。未使用的尾部也必须和原读取结果一致。
			if !bytes.Equal(out[n:cap(out)], ref[n:cap(ref)]) {
				t.Fatalf("长度 %d，未使用的尾部字节发生变化", n)
			}
			clear(out[:cap(out)])
			testcheck.Requiref(t, bytes.Equal(old, []byte{1, 2, 3}), "覆盖了目标的旧切片")
		}
		testcheck.Requiref(t, file.E移到文件首(h) && bytes.Equal(file.E读入字节集(h, len(raw)), raw), "修改结果影响文件内容")
	}
}
