package barcode_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	bar "github.com/boombuler/barcode"
	"github.com/duolabmeng6/goefun/v2/barcode"
)

// Benchmark打印标签 轮流编码不同单号，分别验证内存输出和覆盖保存的最终文件。
func Benchmark打印标签(b *testing.B) {
	for _, tc := range []struct {
		name     string
		makeCode func(string) (bar.Barcode, error)
		w, h     int
	}{
		{"原始", barcode.E生成Code128, 0, 0},
		{"货架", barcode.E生成Code128, 284, 72},
		{"快递", barcode.E生成Code128, 680, 138},
		{"矩阵", barcode.E生成矩阵条码, 167, 167},
	} {
		var labels [2]barcode.E条码
		var expected [2]bytes.Buffer
		for i, id := range []string{"00386", "10789"} {
			code, err := tc.makeCode(id)
			if err != nil {
				b.Fatal(err)
			}
			labels[i].E条码 = code
			if tc.w > 0 {
				if _, err = labels[i].E置尺寸(tc.w, tc.h); err != nil {
					b.Fatal(err)
				}
			}
			if err = png.Encode(&expected[i], labels[i].E条码); err != nil {
				b.Fatal(err)
			}
		}
		b.Run(tc.name+"/内存", func(b *testing.B) {
			var data []byte
			var err error
			i := 0
			for b.Loop() {
				i ^= 1
				data, err = labels[i].E到字节数组()
				if err != nil {
					b.Fatal(err)
				}
			}
			if !bytes.Equal(data, expected[i].Bytes()) {
				b.Fatal("内存标签不符")
			}
		})
		b.Run(tc.name+"/文件", func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "最新单号.png")
			i := 0
			for b.Loop() {
				i ^= 1
				if err := labels[i].E保存文件(path); err != nil {
					b.Fatal(err)
				}
			}
			if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, expected[i].Bytes()) {
				b.Fatal("文件标签不符", err)
			}
		})
	}
}
