package file_test

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
)

// 文件模型 只保存不可变字节串和位置，不使用文件实现中的搬移、读取或锁算法。
type 文件模型 struct {
	内容 string
	位置 int
}

// 截断 将上界限制到文件末尾。
func (m *文件模型) 截断(end int) int {
	if end > len(m.内容) {
		return len(m.内容)
	}
	return end
}

// 读文本 逐个消费字节，遇到行尾或文本标记立即停止。
func (m *文件模型) 读文本(line bool, limit int) string {
	m.位置 = m.截断(m.位置)
	start := m.位置
	end := m.截断(start + limit)
	for m.位置 < end {
		c := m.内容[m.位置]
		m.位置++
		if line && (c == '\r' || c == '\n') || !line && (c == 0 || c == 26) {
			s := m.内容[start : m.位置-1]
			if line && c == '\r' && m.位置 < end && m.内容[m.位置] == '\n' {
				m.位置++
			}
			return s
		}
	}
	return m.内容[start:m.位置]
}

// 核对状态 比较所有可观察状态，再完整回读并恢复位置，验证查询不会改变位置。
func (m *文件模型) 核对状态(t *testing.T, h, index int) {
	t.Helper()
	n, p := len(m.内容), m.位置
	eof := p >= n
	textEOF := eof || m.内容[p] == 0 || m.内容[p] == 26
	if file.E取文件长度(h) != n || file.E是否在文件尾(h) != eof || file.E是否在文件尾(h, true) != textEOF || file.E取读写位置(h) != p {
		t.Fatalf("第 %d 步 长度 %d/%d 位置 %d/%d 字节尾 %v/%v 文本尾 %v/%v", index, file.E取文件长度(h), n, file.E取读写位置(h), p, file.E是否在文件尾(h), eof, file.E是否在文件尾(h, true), textEOF)
	}
	if !file.E移到文件首(h) || string(file.E读入字节集(h, math.MaxInt)) != m.内容 || !file.E移动读写位置(h, p) {
		t.Fatalf("第 %d 步内容或恢复位置不符", index)
	}
}

// 核对操作流 每三字节表示一次操作、一个参数和一段数据的种子。每步都检查位置及文件内容。
func 核对操作流(t *testing.T, h int, ops []byte) {
	t.Helper()
	m := 文件模型{}
	for i := 0; i+2 < len(ops); i += 3 {
		action, arg, v := ops[i]%11, int(ops[i+1]), ops[i+2]
		p, n := m.位置, len(m.内容)
		length := arg % 16
		ok := true
		switch action {
		case 0, 1, 2:
			var data string
			switch v % 6 {
			case 0:
				data = "\r\n"
			case 1:
				data = "\r"
			case 2:
				data = "\n"
			case 3:
				data = "\x00中文\x1a"
			default:
				data = strings.Repeat(string([]byte{v}), length)
			}
			if action == 0 {
				ok = file.E写出字节集(h, []byte(data))
			} else if action == 1 {
				ok = file.E插入字节集(h, []byte(data))
			} else {
				ok = file.E写文本行(h, data)
				data += "\r\n"
			}
			if data != "" {
				if p > n {
					m.内容 += strings.Repeat("\x00", p-n)
				}
				tail := p
				if action != 1 {
					m.位置 += len(data)
					tail = m.截断(m.位置)
				}
				m.内容 = m.内容[:p] + data + m.内容[tail:]
			}
		case 3:
			ok = file.E删除数据(h, arg)
			if p < n {
				m.内容 = m.内容[:p] + m.内容[m.截断(p+arg):]
			}
		case 4, 5, 6:
			origin := []int{file.E文件首, file.E现行位置, file.E文件尾}[action-4]
			base := []int{0, p, n}[action-4]
			delta := int(int8(v))
			want := base+delta >= 0
			if want {
				m.位置 = base + delta
			}
			ok = file.E移动读写位置(h, origin, delta) == want
		case 7:
			m.位置 = m.截断(p + arg)
			ok = string(file.E读入字节集(h, arg)) == m.内容[m.截断(p):m.位置]
		case 8:
			ok = file.E读入文本(h, arg) == m.读文本(false, arg)
		case 9:
			ok = file.E读入一行(h) == m.读文本(true, n)
		case 10:
			ok = file.E移动读写位置(h, arg)
			m.位置 = arg
		}
		if !ok {
			t.Fatalf("第 %d 步 操作 %d 参数 %d 数据 %d 位置 %d 长度 %d", i/3, action, arg, v, p, n)
		}
		m.核对状态(t, h, i/3)
	}
}

// Test文件状态属性 在内存文件和真实临时文件中执行相同的固定随机序列。
func Test文件状态属性(t *testing.T) {
	for _, seed := range []int64{0, 7, 261219, 20261219} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			ops := make([]byte, 3*192)
			rand.New(rand.NewSource(seed)).Read(ops)
			对照文件(t, func(t *testing.T, h int) { 核对操作流(t, h, ops) })
		})
	}
}

// Test磁盘长度属性 外部扩展或截断文件后，长度和文件尾判断应跟随已打开的文件，查询不改变位置。
func Test磁盘长度属性(t *testing.T) {
	path := fixtureFile(t, "abcd")
	h := file.E打开文件(path, file.E读入)
	defer file.E关闭文件(h)
	const pos = 2
	if h == 0 || !file.E移动读写位置(h, pos) {
		t.Fatal("打开或定位失败")
	}
	original := path
	// Windows 打开文件时没有共享删除权限，不能在关闭前更名。
	if runtime.GOOS != "windows" {
		original += ".old"
		if err := os.Rename(path, original); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("other"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range []int{4097, pos, pos - 1, 0, pos + 1} {
		if err := os.Truncate(original, int64(size)); err != nil {
			t.Fatal(err)
		}
		n, eof := file.E取文件长度(h), file.E是否在文件尾(h)
		if p := file.E取读写位置(h); n != size || eof != (pos >= size) || p != pos {
			t.Fatalf("外部调整为 %d 字节，长度 %d，文件尾 %v，位置 %d，期望位置 %d", size, n, eof, p, pos)
		}
	}
}

// Fuzz文件编辑 用同一参考模型探索定位、标记、空洞、插入和删除的交错顺序。
func Fuzz文件编辑(f *testing.F) {
	f.Add([]byte{0, 9, 3, 4, 0, 0, 8, 8, 7, 9, 0, 0})
	f.Add([]byte{10, 255, 0, 1, 7, 65, 5, 0, 253, 3, 5, 0, 6, 0, 0})
	f.Fuzz(func(t *testing.T, ops []byte) {
		if len(ops) > 1536 {
			return
		}
		h := file.E打开内存文件()
		defer file.E关闭文件(h)
		核对操作流(t, h, ops)
	})
}

// Test共享组合属性 枚举全部 576 种打开及共享组合，后打开的文件号也必须尊重先前权限。
func Test共享组合属性(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared")
	// 直接从可读、可写两种能力判断，不复用实现的位掩码。
	canRead := func(mode int) bool { return mode == 1 || mode == 3 || mode == 6 }
	canWrite := func(mode int) bool { return mode != 1 }
	allows := func(share, mode int) bool {
		return (!canRead(mode) || share == 1 || share == 3) && (!canWrite(mode) || share == 1 || share == 2)
	}
	for a := 1; a <= 6; a++ {
		for sa := 1; sa <= 4; sa++ {
			for b := 1; b <= 6; b++ {
				for sb := 1; sb <= 4; sb++ {
					if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
						t.Fatal(err)
					}
					x := file.E打开文件(path, a, sa)
					if x == 0 {
						t.Fatalf("首次打开 %d %d", a, sa)
					}
					y := file.E打开文件(path, b, sb)
					file.E关闭文件(y)
					file.E关闭文件(x)
					possible := allows(sa, b) && allows(sb, a)
					if (y > 0) != possible {
						t.Fatalf("先开 (%d,%d) 后开 (%d,%d)，期望成功 %v", a, sa, b, sb, possible)
					}
					want := "old"
					if a == file.E重写 || b == file.E重写 && possible {
						want = ""
					}
					if data, err := os.ReadFile(path); err != nil || string(data) != want {
						t.Fatalf("重写时机 %d %d %d %d 数据 %q 错误 %v", a, sa, b, sb, data, err)
					}
				}
			}
		}
	}
}

// Test格式记录属性 每种前缀截断都必须读失败，位置和所有目标不变。完整记录可按原顺序还原。
func Test格式记录属性(t *testing.T) {
	for _, s := range []string{"", "甲", "a\r\nb", "\xff"} {
		raw := []byte{0, 255, 26, 13, 10}
		h := file.E打开内存文件()
		if !file.E写出数据(h, int32(-9), s, raw, true, [2]uint16{3, 4}) || !file.E移到文件首(h) {
			t.Fatal("编码失败")
		}
		record := file.E读入字节集(h, math.MaxInt)
		file.E关闭文件(h)
		for n := 0; n <= len(record); n++ {
			id := file.E打开内存文件()
			if !file.E写出字节集(id, record[:n]) || !file.E移到文件首(id) {
				t.Fatal("准备前缀失败")
			}
			i, str, b, flag, a := int32(7), "old", []byte{8}, false, [2]uint16{6, 5}
			ok := file.E读入数据(id, &i, &str, &b, &flag, &a)
			p := file.E取读写位置(id)
			file.E关闭文件(id)
			if n == len(record) {
				if !ok || p != n || i != -9 || str != s || !bytes.Equal(b, raw) || !flag || a != [2]uint16{3, 4} {
					t.Fatalf("还原失败 %q", s)
				}
			} else if ok || p != 0 || i != 7 || str != "old" || !bytes.Equal(b, []byte{8}) || flag || a != [2]uint16{6, 5} {
				t.Fatalf("前缀长度 %d 发生部分提交", n)
			}
		}
	}
}

// Test时间格式范围属性 成功写入的日期必须可读，允许浮点天数造成的微小舍入。
func Test时间格式范围属性(t *testing.T) {
	for _, year := range []int{0, 1, 1899, 1970, 2026, 9999, 10000} {
		for _, month := range []time.Month{time.January, time.December} {
			v := time.Date(year, month, 1, 3, 4, 5, 123456789, time.UTC)
			h := file.E打开内存文件()
			written := file.E写出数据(h, v)
			n := file.E取文件长度(h)
			file.E移到文件首(h)
			var decoded time.Time
			read := file.E读入数据(h, &decoded)
			file.E关闭文件(h)
			valid := year >= 1 && year <= 9999
			if written != valid || read != valid || !valid && n != 0 || valid && decoded.Sub(v).Abs() > 50*time.Microsecond {
				t.Fatalf("日期 %v 写入 %v 读取 %v 长度 %d 结果 %v", v, written, read, n, decoded)
			}
		}
	}
}

// Test边界与锁属性 每次读取都要遵守其他文件号的最新写入和区域锁。锁前的终止标记可以正常结束，
// 跨入锁的读取必须失败。CR 后的 LF 若被锁住，位置停在 LF 前。
func Test边界与锁属性(t *testing.T) {
	t.Run("预读后覆盖和加锁", func(t *testing.T) {
		const data = "a\nb\ncd"
		path := fixtureFile(t, data)
		reader, writer := file.E打开文件(path, file.E读入), file.E打开文件(path)
		defer file.E关闭文件(reader)
		defer file.E关闭文件(writer)
		if reader == 0 || writer == 0 {
			t.Fatal("打开文件失败")
		}
		first := file.E读入一行(reader)
		if !file.E写出文本(writer, "x\ny") {
			t.Fatal("覆盖前两行失败")
		}
		second := file.E读入一行(reader)
		if pos := file.E取读写位置(reader); first != "a" || second != "y" || pos != 4 {
			t.Fatalf("覆盖前后读到 %q、%q，位置 %d，期望 a、y 和位置 4", first, second, pos)
		}
		if !file.E锁住文件(writer, len(data)-1, 1) {
			t.Fatal("锁住末字节失败")
		}
		last := file.E读入一行(reader)
		if pos := file.E取读写位置(reader); last != "" || pos != len(data) {
			t.Fatalf("跨锁读到 %q，位置 %d，期望空串和位置 %d", last, pos, len(data))
		}
	})
	for _, size := range []int{0, 1, 4094, 4095, 4096, 8191} {
		for _, marker := range []string{"\r", "\n", "\r\n", "\x00", "\x1a", ""} {
			prefix := strings.Repeat("x", size)
			path := fixtureFile(t, prefix+marker+"end")
			first, second := file.E打开文件(path), file.E打开文件(path)
			locked := size + len(marker)
			if marker == "\r\n" {
				locked--
			}
			if first == 0 || second == 0 || !file.E锁住文件(first, locked, 1) {
				file.E关闭文件(first)
				file.E关闭文件(second)
				t.Fatalf("准备失败 %d %q", size, marker)
			}
			var got string
			if marker == "\x00" || marker == "\x1a" {
				got = file.E读入文本(second)
			} else {
				got = file.E读入一行(second)
			}
			pos := file.E取读写位置(second)
			file.E关闭文件(first)
			file.E关闭文件(second)
			want := prefix
			if marker == "" {
				want = ""
				locked = size + 3
			}
			if got != want || pos != locked {
				t.Fatalf("长度 %d 标记 %q 读到 %d 字节，位置 %d 期望 %d", size, marker, len(got), pos, locked)
			}
		}
	}
}

// Test大块编辑属性 在搬移块边界两侧插入、删除，再核对返回值不会别名到内部存储。
func Test大块编辑属性(t *testing.T) {
	for _, size := range []int{65535, 65536, 65537, 131073} {
		data := bytes.Repeat([]byte{0, 1, 2, 3, 4}, 1+size/5)[:size]
		对照文件(t, func(t *testing.T, h int) {
			original := append([]byte(nil), data...)
			if !file.E写出字节集(h, original) {
				t.Fatal("写入失败")
			}
			original[0] = 10
			if !file.E移动读写位置(h, 1) || !file.E插入字节集(h, []byte{4}, []byte{5, 6}) || file.E取读写位置(h) != 1 {
				t.Fatal("插入失败")
			}
			if !file.E移到文件首(h) {
				t.Fatal("定位失败")
			}
			read := file.E读入字节集(h, size+3)
			if len(read) != size+3 || read[0] != 0 || !bytes.Equal(read[1:4], []byte{4, 5, 6}) || !bytes.Equal(read[4:], data[1:]) {
				t.Fatalf("搬移有误 %d", size)
			}
			read[0] = 9
			if !file.E移动读写位置(h, 1) || !file.E删除数据(h, 3) || !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, math.MaxInt), data) {
				t.Fatalf("插入删除后未复原 %d", size)
			}
			// 在同一文件号内连续搬移、写入长行和短行，覆盖 64 KiB 缓冲区边界。
			text := strings.Repeat("X", size-2)
			if !file.E移到文件首(h) || !file.E插入文本行(h, text) || !file.E写文本行(h, "0386") {
				t.Fatalf("插入长行或覆盖短行失败 %d", size)
			}
			want := "0386\r\n" + text[6:] + "\r\n" + string(data)
			if file.E取读写位置(h) != 6 || !file.E移到文件首(h) || string(file.E读入字节集(h, math.MaxInt)) != want {
				t.Fatalf("混合写入后出现残留或错位 %d", size)
			}
		})
	}
}

// Test日期舍入边界属性 验证时区换日以及舍入后超出上界时不会留下半条记录。
func Test日期舍入边界属性(t *testing.T) {
	for _, dt := range []time.Time{
		time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
		time.Date(1, 1, 1, 0, 0, 0, 0, time.FixedZone("东八区", 8*3600)),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		h := file.E打开内存文件()
		ok := file.E写出数据(h, int32(3), dt)
		n, p := file.E取文件长度(h), file.E取读写位置(h)
		file.E关闭文件(h)
		if ok || n != 0 || p != 0 {
			t.Fatalf("时间 %v 产生无效记录 %d/%d", dt, n, p)
		}
	}
}

// Test插入还原前提 对所有小文件长度验证模型中的还原前提。超过末尾时保留补齐的零字节。
func Test插入还原前提(t *testing.T) {
	for n := 0; n <= 8; n++ {
		for p := 0; p <= 10; p++ {
			for k := 1; k <= 4; k++ {
				h := file.E打开内存文件()
				data := strings.Repeat("a", n)
				ok := file.E写出文本(h, data) && file.E移动读写位置(h, p) && file.E插入文本(h, strings.Repeat("b", k)) && file.E删除数据(h, k)
				position := file.E取读写位置(h)
				file.E移到文件首(h)
				got := string(file.E读入字节集(h, math.MaxInt))
				file.E关闭文件(h)
				if p > n {
					data += strings.Repeat("\x00", p-n)
				}
				if !ok || position != p || got != data {
					t.Fatalf("文件长度 %d 位置 %d 插入长度 %d，结果 %q 位置 %d", n, p, k, got, position)
				}
			}
		}
	}
}

// Test内存文本隔离属性 首次写入不借用外部字节，读取后从任意位置编辑也不改变旧文本。
func Test内存文本隔离属性(t *testing.T) {
	for _, n := range []int{0, 1, 2, 63, 4095, 4096, 4097, 16383, 16384, 16385, 65537} {
		for _, separator := range []string{"\n", "\r", "\r\n", "\x00", "\x1a"} {
			for _, edit := range []string{"覆盖", "插入", "删除", "追加", "留空"} {
				func() {
					h := file.E打开内存文件()
					defer file.E关闭文件(h)
					want := strings.Repeat("a", n)
					orig := want + separator + "末行"
					src := []byte(orig)
					if !file.E写出字节集(h, src) || !file.E移到文件首(h) {
						t.Fatal("初始化失败")
					}
					for i := range src {
						src[i] = 'z'
					}
					var line string
					if separator == "\x00" || separator == "\x1a" {
						line = file.E读入文本(h)
					} else {
						line = file.E读入一行(h)
					}
					if line != want || file.E取读写位置(h) != n+len(separator) {
						t.Fatalf("写入数据受输入切片影响，长度 %d，分隔符 %q", n, separator)
					}
					p := n / 2
					if edit == "追加" {
						p = len(orig)
					}
					if edit == "留空" {
						p = len(orig) + 3
					}
					if !file.E移动读写位置(h, p) {
						t.Fatal("移动失败")
					}
					var ok bool
					var changed string
					switch edit {
					case "覆盖":
						ok = file.E写出文本(h, "x")
						changed = orig[:p] + "x" + orig[p+1:]
					case "插入":
						ok = file.E插入文本(h, "甲")
						changed = orig[:p] + "甲" + orig[p:]
					case "删除":
						ok = file.E删除数据(h, 1)
						changed = orig[:p] + orig[p+1:]
					default:
						ok = file.E写出文本(h, "z")
						changed = orig + strings.Repeat("\x00", p-len(orig)) + "z"
					}
					if !ok || !file.E移到文件首(h) || string(file.E读入字节集(h, math.MaxInt)) != changed || line != want {
						t.Fatalf("编辑 %s，长度 %d，分隔符 %q", edit, n, separator)
					}
					file.E关闭文件(h)
					if line != want || file.E取文件长度(h) != -1 {
						t.Fatal("关闭改变了已读取内容或未注销文件号")
					}
				}()
			}
		}
	}
}

// Test关闭与读取属性 同时开始读、写、关闭，观察结果只能属于关闭前或关闭后，不得混入其他实例。
func Test关闭与读取属性(t *testing.T) {
	for i := 0; i < 100; i++ {
		h := file.E打开内存文件()
		if !file.E写出文本(h, "abc") || !file.E移到文件首(h) {
			t.Fatal("初始化失败")
		}
		start := make(chan struct{})
		line := make(chan string, 1)
		done := make(chan bool, 1)
		go func() { <-start; line <- file.E读入一行(h) }()
		go func() { <-start; done <- file.E插入文本(h, "X") }()
		close(start)
		file.E关闭文件(h)
		read, wrote := <-line, <-done
		if read != "" && read != "abc" && !(read == "Xabc" && wrote) {
			t.Fatalf("读到 %q，插入 %v", read, wrote)
		}
		if file.E读入一行(h) != "" || file.E写出文本(h, "Y") || file.E取读写位置(h) != -1 {
			t.Fatal("旧文件号仍能操作")
		}
	}
}

// Test磁盘读行切口 交替读不同长度的行，在下一行的预读边界两侧检查 CR、LF 和 CRLF，逐次核对读写位置。
func Test磁盘读行切口(t *testing.T) {
	var data strings.Builder
	type record struct {
		line string
		end  int
	}
	var rows []record
	appendLine := func(line, sep string) {
		data.WriteString(line)
		data.WriteString(sep)
		rows = append(rows, record{line, data.Len()})
	}
	for _, n := range []int{0, 1, 61, 62, 63, 71, 511, 2046, 2047, 8191} {
		for _, delta := range []int{-2, -1, 0, 1, 2, 4095, 4096} {
			for _, sep := range []string{"\r", "\n", "\r\n"} {
				appendLine(strings.Repeat("x", n), "\r\n")
				size := min(4096, max(128, 2*(n+2))) + delta
				appendLine(strings.Repeat("!", size-5)+"\x00\x1a\xe4\xb8\xff", sep)
			}
		}
	}
	appendLine(strings.Repeat("甲", 400000), "\r\n")
	appendLine("末行", "")
	path := fixtureFile(t, data.String())
	h := file.E打开文件(path, file.E读入)
	if h == 0 {
		t.Fatal("打开失败")
	}
	defer file.E关闭文件(h)
	for i, row := range rows {
		got := file.E读入一行(h)
		if pos := file.E取读写位置(h); got != row.line || pos != row.end {
			t.Fatalf("行 %d，读到 %d 字节、位置 %d，期望 %d、%d", i, len(got), pos, len(row.line), row.end)
		}
	}
	if !file.E是否在文件尾(h) {
		t.Fatal("读完末行后未到文件尾")
	}
}

// Test短行后截断追加 在同一个文件号上重新读取已经预读过的位置，外部更新必须立即可见。
func Test短行后截断追加(t *testing.T) {
	path := fixtureFile(t, "首行\n"+strings.Repeat("旧", 4096))
	h := file.E打开文件(path, file.E读入)
	if h == 0 {
		t.Fatal("打开失败")
	}
	defer file.E关闭文件(h)
	if file.E读入一行(h) != "首行" {
		t.Fatal("首行读取失败")
	}
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	if file.E读入一行(h) != "" || file.E取读写位置(h) != 0 {
		t.Fatal("截断后应回到文件尾")
	}
	if err := os.WriteFile(path, []byte("新行\n末行"), 0600); err != nil {
		t.Fatal(err)
	}
	if file.E读入一行(h) != "新行" || file.E读入一行(h) != "末行" {
		t.Fatal("追加后仍读到旧数据")
	}
}
