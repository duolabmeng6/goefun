package file_test

import (
	"bytes"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 对照文件 对内存文件和临时磁盘文件执行相同断言。
func 对照文件(t *testing.T, check func(*testing.T, int)) {
	t.Helper()
	for _, kind := range []string{"内存", "磁盘"} {
		t.Run(kind, func(t *testing.T) {
			var h int
			if kind == "内存" {
				h = file.E打开内存文件()
			} else {
				h = file.E打开文件(filepath.Join(t.TempDir(), "内容.bin"), file.E改读)
			}
			testcheck.Requiref(t, h > 0, "文件号无效")
			defer file.E关闭文件(h)
			check(t, h)
		})
	}
}

// TestOpenModes 检查六种打开方式、默认值及拒绝无效参数时保留文件内容。
func TestOpenModes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "数据")
	for mode := file.E读入; mode <= file.E改读; mode++ {
		h := file.E打开文件(path, mode)
		testcheck.Requiref(t, (h == 0) == (mode <= file.E读写), "文件不存在，方式 %d 返回 %d", mode, h)
		file.E关闭文件(h)
		testcheck.NoError(t, os.WriteFile(path, []byte("abc"), 0600))
		h = file.E打开文件(path, mode)
		testcheck.Requiref(t, h > 0, "文件存在，方式 %d 打开失败", mode)
		read := mode == file.E读入 || mode == file.E读写 || mode == file.E改读
		testcheck.Checkf(t, (file.E取文件长度(h) == 0) == (mode == file.E重写), "方式 %d 截断规则错误", mode)
		testcheck.Checkf(t, (file.E读入文本(h) == "abc") == read, "方式 %d 读权限错误", mode)
		testcheck.Checkf(t, file.E移到文件首(h) && file.E写出文本(h, "z") == (mode != file.E读入), "方式 %d 写权限错误", mode)
		testcheck.Checkf(t, file.E插入文本(h, "x") == (read && mode != file.E读入), "方式 %d 插入权限错误", mode)
		file.E关闭文件(h)
		testcheck.NoError(t, os.Remove(path))
	}
	testcheck.Requiref(t, file.E打开文件(path) == 0 && file.E打开文件(filepath.Dir(path), file.E改读) == 0, "缺失路径或目录不应打开成功")
	for _, args := range [][]int{{0}, {7}, {4, 0}, {4, 5}, {4, 1, 0}} {
		testcheck.Requiref(t, file.E打开文件(path, args...) == 0 && !file.E文件是否存在(path), "无效选项 %v 产生副作用", args)
	}
}

// TestFilePositions 核对不同参考点、负距离、溢出以及越过文件尾写入的空隙。
func TestFilePositions(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		if !file.E写出字节集(h, []byte{1, 2}, []byte{3, 4}) || file.E取文件长度(h) != 4 || !file.E是否在文件尾(h) {
			t.Fatal("写入后位置应在末尾")
		}
		testcheck.Requiref(t, file.E移动读写位置(h, 2) && file.E移动读写位置(h, file.E现行位置, -1) && file.E取读写位置(h) == 1, "相对位置错误")
		for _, pos := range [][]int{{}, {-1}, {4, 1}, {1, 1, 2}, {file.E文件尾, -5}, {file.E现行位置, math.MaxInt}} {
			if file.E移动读写位置(h, pos...) || file.E取读写位置(h) != 1 {
				t.Errorf("无效参数 %v 改变位置", pos)
			}
		}
		testcheck.Requiref(t, file.E移动读写位置(h, file.E文件尾, 2) && file.E写出文本(h, "Z") && file.E移到文件首(h), "越过末尾写入失败")
		data := file.E读入字节集(h, math.MaxInt)
		if !bytes.Equal(data, []byte{1, 2, 3, 4, 0, 0, 'Z'}) {
			t.Fatalf("读取 %v", data)
		}
		testcheck.Requiref(t, file.E移动读写位置(h, 1) && file.E写出字节集(h, []byte{5}) && file.E移到文件首(h), "覆盖失败")
		if got := file.E读入字节集(h, 3); !bytes.Equal(got, []byte{1, 5, 3}) {
			t.Fatalf("覆盖结果 %v", got)
		}
		testcheck.Requiref(t, file.E移到文件尾(h) && file.E取读写位置(h) == 7, "定位到文件尾失败")
	})
}

// TestTextMarkers 分别判断物理末尾和文本结束标记，确认读取按字节计数。
func TestTextMarkers(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		testcheck.Requiref(t, file.E写出文本(h, "中A\x00B\x1aC", []byte("跳过"), 42, true, false) && file.E移到文件首(h), "准备失败")
		testcheck.Requiref(t, file.E读入文本(h, 3) == "中" && file.E读入文本(h, 1) == "A", "读取长度按字节计算")
		testcheck.Requiref(t, !file.E是否在文件尾(h) && file.E是否在文件尾(h, true) && file.E取读写位置(h) == 4, "检测结束标记不应改变位置")
		if file.E读入文本(h) != "" || file.E读入文本(h) != "B" || file.E读入文本(h) != "C42真假" || !file.E是否在文件尾(h, true) {
			t.Fatal("文本终止位置错误")
		}
		testcheck.Requiref(t, file.E移到文件首(h) && file.E读入文本(h, 0) == "" && file.E取读写位置(h) == 0, "零长度应无副作用")
		testcheck.Requiref(t, file.E读入文本(h, -1) == "" && file.E是否在文件尾(h), "无效读取未到文件尾")
		testcheck.Requiref(t, !file.E写出文本(h, []byte{1}, struct{}{}) && !file.E写出字节集(h), "不可转换内容不应被写入")
	})
	path := fixtureFile(t, "甲\x00乙\x1a")
	testcheck.Requiref(t, file.E读入文本(path) == "甲\x00乙\x1a" && file.E读入文本(path, 1) == "", "路径读取应保留原有字节")
}

// TestLines 逐个验证 CRLF、单独的 CR 或 LF、空行、跨缓冲区和无换行的末行。
func TestLines(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		long := strings.Repeat("a", 4095)
		if !file.E写文本行(h, long, "", 7, []byte("忽略")) || !file.E写出文本(h, "甲\r乙\n尾") || !file.E移到文件首(h) {
			t.Fatal("准备失败")
		}
		want := long + "\r\n\r\n7\r\n甲\r乙\n尾"
		if got := file.E读入文本(h); got != want {
			t.Errorf("换行布局不符，长度 %d", len(got))
		}
		file.E移到文件首(h)
		for i, line := range []string{long, "", "7", "甲", "乙", "尾"} {
			if file.E是否在文件尾(h) || file.E读入一行(h) != line {
				t.Fatalf("第 %d 行未匹配", i+1)
			}
		}
		testcheck.Requiref(t, file.E是否在文件尾(h) && file.E读入一行(h) == "", "末行读取后未到结尾")
	})
}

// TestEditFile 验证跨块移动时原字节未被覆盖，插入与删除后位置保持不变。
func TestEditFile(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		tail := strings.Repeat("0123456789", 17001)
		testcheck.Requiref(t, file.E写出文本(h, "A", tail) && file.E移动读写位置(h, 1), "准备失败")
		if !file.E插入文本行(h, "行一", "行二") || !file.E插入文本(h, "B", 23) || !file.E插入字节集(h, []byte("D"), []byte("C")) {
			t.Fatal("插入失败")
		}
		head := "DCB23行一\r\n行二\r\n"
		testcheck.Requiref(t, file.E取读写位置(h) == 1 && file.E读入文本(h) == head+tail, "插入破坏了位置或后续数据")
		if !file.E移动读写位置(h, 1) || !file.E删除数据(h, len(head)) || file.E取读写位置(h) != 1 || file.E读入文本(h) != tail {
			t.Fatal("删除时后续内容出错")
		}
		if !file.E移动读写位置(h, 1) || file.E删除数据(h, -1) || !file.E删除数据(h, math.MaxInt) || file.E取文件长度(h) != 1 || !file.E是否在文件尾(h) {
			t.Fatal("删除字节数的边界错误")
		}
	})
}

// TestBinaryRecords 检查固定字节布局、混合类型和预分配数组与切片的往返。
func TestBinaryRecords(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		if !file.E写出数据(h, int(-1), uint16(258), "A", []byte{0, 26}, true, [2]int8{-1, 1}) || !file.E移到文件首(h) {
			t.Fatal("写入二进制失败")
		}
		if got := hex.EncodeToString(file.E读入字节集(h, 100)); got != "ffffffff0201410002000000001a01000000ff01" {
			t.Fatalf("错误字节序 %s", got)
		}
		when := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
		values := []any{int(-8), uint(4), byte(255), int8(-2), int16(-3), uint16(6), int32(-7), uint32(9), int64(-22), uint64(47), float32(1.25), float64(-4.5), false, true, when, "甲", []byte{1, 0, 26}, [2]string{"甲", "乙"}, []int{4, 5}, [2][2]int16{{1, 2}, {3, 4}}}
		start := file.E取读写位置(h)
		testcheck.Requiref(t, file.E写出数据(h, values...) && file.E移动读写位置(h, start), "混合写入失败")
		ptrs := make([]any, len(values))
		for i, v := range values {
			ptrs[i] = reflect.New(reflect.TypeOf(v)).Interface()
		}
		ptrs[len(ptrs)-2] = &[]int{0, 0}
		testcheck.Requiref(t, file.E读入数据(h, ptrs...) && file.E是否在文件尾(h), "读入数据失败")
		for i, want := range values {
			got := reflect.ValueOf(ptrs[i]).Elem().Interface()
			if !reflect.DeepEqual(got, want) {
				t.Errorf("第%d项得到 %#v，期望 %#v", i, got, want)
			}
		}
	})
}

// TestInvalidRecord 确认坏记录不会部分更新变量，伪造的长度字段也不会触发巨额分配。
func TestInvalidRecord(t *testing.T) {
	h := file.E打开内存文件()
	defer file.E关闭文件(h)
	type 自定义 int
	for _, v := range []any{nil, struct{}{}, &h, "a\x00b", 自定义(2), []struct{}{{}}} {
		testcheck.Requiref(t, !file.E写出数据(h, 1, v) && file.E取文件长度(h) == 0, "接受了不支持的数据 %T", v)
	}
	testcheck.Requiref(t, file.E写出字节集(h, []byte{1, 0xff, 0xff, 0xff, 0x7f}) && file.E移到文件首(h), "准备失败")
	a := byte(8)
	body := []byte("原内容")
	text := "旧"
	for _, v := range []any{&body, &text, &struct{}{}, nil, 3, (*int)(nil)} {
		if file.E读入数据(h, &a, v) || a != 8 || string(body) != "原内容" || text != "旧" || file.E取读写位置(h) != 0 {
			t.Fatalf("读入 %T 失败未回滚", v)
		}
	}
}

// TestSharing 使用同一文件的多个文件号检查双向共享限制，拒绝的重写不得清空文件。
func TestSharing(t *testing.T) {
	path := fixtureFile(t, "abcdef")
	for _, tc := range []struct {
		deny        int
		read, write bool
	}{{file.E无限制, true, true}, {file.E禁止读, false, true}, {file.E禁止写, true, false}, {file.E禁止读写, false, false}} {
		a := file.E打开文件(path, file.E读写, tc.deny)
		testcheck.Requiref(t, a != 0, "主文件打开失败")
		b := file.E打开文件(path, file.E读入)
		c := file.E打开文件(path, file.E写出)
		testcheck.Checkf(t, (b != 0) == tc.read && (c != 0) == tc.write, "共享方式 %d 错误", tc.deny)
		testcheck.Requiref(t, file.E打开文件(path, file.E读入, file.E禁止写) == 0, "新限制与已开文件冲突")
		testcheck.Requiref(t, tc.write || file.E打开文件(path, file.E重写) == 0, "受限的重写修改了文件")
		file.E关闭文件(a)
		file.E关闭文件(b)
		file.E关闭文件(c)
		testcheck.Requiref(t, file.E读入文本(path) == "abcdef", "共享冲突改动了原文件")
	}
}

// TestRegionLocks 检查相邻区间、交叉读写、超时、精确解锁和关闭后的释放。
func TestRegionLocks(t *testing.T) {
	path := fixtureFile(t, "abcdef")
	a, b := file.E打开文件(path), file.E打开文件(path)
	defer file.E关闭文件(a)
	defer file.E关闭文件(b)
	if !file.E锁住文件(a, 2, 2) || file.E锁住文件(a, 2, 2) || file.E锁住文件(b, 3, 1, 1) || !file.E锁住文件(b, 4, 2) {
		t.Fatal("区域锁的边界错误")
	}
	if file.E读入文本(b, 2) != "ab" || file.E写出文本(b, "z") || file.E插入文本(b, "X") || file.E删除数据(b, 1) || len(file.E读入字节集(b, 1)) != 0 {
		t.Fatal("锁住的字节仍可访问")
	}
	if file.E解锁文件(a, 2, 1) || file.E解锁文件(b, 2, 2) || !file.E解锁文件(a, 2, 2) || file.E解锁文件(a, 2, 2) {
		t.Fatal("解锁必须精确匹配")
	}
	testcheck.Requiref(t, file.E锁住文件(a, 1, 2) && file.E打开文件(path, file.E重写) == 0, "锁住期间不应重写")
	done := make(chan bool, 1)
	go func() { done <- file.E锁住文件(b, 1, 2, -1) }()
	file.E关闭文件(a)
	select {
	case ok := <-done:
		testcheck.Requiref(t, ok, "关闭应释放锁")
	case <-time.After(3 * time.Second):
		t.Fatal("等待区域锁超时")
	}
	testcheck.Requiref(t, file.E移到文件首(b) && file.E读入文本(b) == "abcdef", "持有者应能读取文件")
	if file.E锁住文件(b, -1, 1) || file.E锁住文件(b, 0, 0) || file.E锁住文件(b, math.MaxInt, 2) || file.E锁住文件(b, 0, 1, -2) {
		t.Fatal("未拒绝无效区域")
	}
}

// TestConcurrentFiles 并发写入同一文件号时不能丢记录，关闭所有文件后旧编号立即失效。
func TestConcurrentFiles(t *testing.T) {
	a, b := file.E打开内存文件(), file.E打开内存文件()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				testcheck.Checkf(t, file.E写出文本(a, "行"), "并发写入失败")
			}
		}()
	}
	wg.Wait()
	testcheck.Requiref(t, file.E取文件长度(a) == 400*len("行") && file.E取文件长度(b) == 0, "位置更新丢失或串文件")
	file.E关闭所有文件()
	for _, h := range []int{a, b, 0, -1} {
		file.E关闭文件(h)
		if file.E取文件长度(h) != -1 || file.E取读写位置(h) != -1 || file.E锁住文件(h, 0, 1, -1) || file.E解锁文件(h, 0, 1) || file.E是否在文件尾(h) || file.E移到文件尾(h) || file.E读入一行(h) != "" || file.E写出文本(h, "x") || file.E读入数据(h, &a) {
			t.Fatalf("无效文件号 %d 仍可用", h)
		}
	}
}
