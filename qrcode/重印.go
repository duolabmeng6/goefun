package qrcode

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image/color"
	"math"
	"strings"
	"sync"

	qrgen "github.com/skip2/go-qrcode"
)

// stamp 首次使用时生成一次矩阵。共享只读结果，避免各次重印相互修改。
type stamp struct{ grid func() [][]bool }

// newStamp 保持创建时的内容、版本和纠错级别，绘制时再取配色和边框。
func newStamp(code *qrgen.QRCode, err error) (*E二维码类, error) {
	if err != nil {
		return nil, err
	}
	return &E二维码类{E内容: code.Content, E纠错级别: code.Level, qrCode: &stamp{grid: sync.OnceValue(code.Bitmap)}}, nil
}

// grid 返回只读方阵。标准留白占四格，标签自带留白时按需去掉。
func (qr *E二维码类) grid() [][]bool {
	if qr == nil || qr.qrCode == nil {
		return nil
	}
	rows := qr.qrCode.grid()
	if !qr.E禁用边框 {
		return rows
	}
	n := len(rows) - 8
	inside := make([][]bool, n)
	for i := range inside {
		inside[i] = rows[i+4][4 : 4+n]
	}
	return inside
}

// terminal 用全块或半块绘制。普通模式每两列对应一格，小图每行表示两行模块。
func terminal(grid [][]bool, small, reverse bool) string {
	step, cells := 1, [4]string{"  ", "  ", "██", "██"}
	if small {
		step, cells = 2, [4]string{" ", "▄", "▀", "█"}
	}
	var out strings.Builder
	out.Grow(len(grid) * len(grid) * 5 / step)
	for y := 0; y < len(grid); y += step {
		for x, v := range grid[y] {
			at := 0
			if v == reverse {
				at = 2
			}
			if small && y+1 < len(grid) && grid[y+1][x] == reverse {
				at++
			}
			out.WriteString(cells[at])
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// printer 独占一个 zlib 压缩工作区，不持有调用方的输出切片、二维码或颜色对象。
type printer struct {
	bytes.Buffer
	z *zlib.Writer
}

var printers = sync.Pool{New: func() any {
	job := new(printer)
	job.z, _ = zlib.NewWriterLevel(&job.Buffer, zlib.BestCompression)
	return job
}}

// paint 单比特调色板每行首字节为零，表示不滤波。只需为每行模块生成一次位串。
func paint(rows [][]bool, n int, paper, ink color.Color) ([]byte, error) {
	if len(rows) == 0 {
		return nil, errors.New("请先创建二维码")
	}
	if n > math.MaxInt32 || n < -math.MaxInt32/len(rows) {
		return nil, errors.New("二维码边长超过 PNG 上限")
	}
	if paper == nil {
		paper = color.White
	}
	if ink == nil {
		ink = color.Black
	}
	if n < 0 {
		n = -n * len(rows)
	}
	n = max(n, len(rows))
	job := printers.Get().(*printer)
	job.z.Reset(&job.Buffer)
	// 40 版含留白最多 185 格，横纵坐标共用一张字节表。沿用原绘图库的浮点取整顺序。
	step := float64(len(rows)) / float64(n)
	axis := make([]byte, n)
	for i := range axis {
		axis[i] = byte(float64(i) * step)
	}
	prev := -1
	// 行首的过滤字节始终为零。剩余字节向上取整，避免在 32 位上计算 n+7。
	row := make([]byte, 2+(n-1)/8)
	black := byte(color.Palette{paper, ink}.Index(ink))
	for _, at := range axis {
		if prev != int(at) {
			prev = int(at)
			src := rows[at]
			// 每个字节从最高位开始装入八个像素，最后一个字节的低位补零。
			var b byte
			for x, a := range axis {
				b <<= 1
				if src[a] {
					b |= black
				}
				if x%8 == 7 {
					row[1+x/8] = b
				}
			}
			if spare := n % 8; spare != 0 {
				row[len(row)-1] = b << (8 - spare)
			}
		}
		if _, err := job.z.Write(row); err != nil {
			return nil, err
		}
	}
	if err := job.z.Close(); err != nil {
		return nil, err
	}
	data := job.png(n, paper, ink)
	if job.Cap() <= 64<<10 {
		job.Reset()
		printers.Put(job)
	}
	return data, nil
}

// png 以一位索引色写 PNG。按 32 KiB 分块，与标准库的输出格式保持一致。
func (job *printer) png(n int, paper, ink color.Color) []byte {
	out := make([]byte, 0, job.Len()+90)
	out = append(out, "\x89PNG\r\n\x1a\n"...)
	chunk := func(key string, data []byte) {
		out = binary.BigEndian.AppendUint32(out, uint32(len(data)))
		pos := len(out)
		out = append(out, key...)
		out = append(out, data...)
		out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[pos:]))
	}
	var head [13]byte
	binary.BigEndian.PutUint32(head[:], uint32(n))
	binary.BigEndian.PutUint32(head[4:], uint32(n))
	head[8], head[9] = 1, 3
	chunk("IHDR", head[:])
	// 调色板先背景后前景。透明度表可以省略末尾完全不透明的颜色。
	a := color.NRGBAModel.Convert(paper).(color.NRGBA)
	b := color.NRGBAModel.Convert(ink).(color.NRGBA)
	chunk("PLTE", []byte{a.R, a.G, a.B, b.R, b.G, b.B})
	if b.A != 255 {
		chunk("tRNS", []byte{a.A, b.A})
	} else if a.A != 255 {
		chunk("tRNS", []byte{a.A})
	}
	for job.Len() > 0 {
		chunk("IDAT", job.Next(32768))
	}
	chunk("IEND", nil)
	return out
}
