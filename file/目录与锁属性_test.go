package file_test

import (
	"bytes"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Test复制长度属性 覆盖空文件、块边界和不同目标长度，要求复制后内容完全一致且源文件保留。
func Test复制长度属性(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "源"), filepath.Join(dir, "目标")
	sizes := []int{0, 1, 31, 512, 4095, 4096, 4097, 65537}
	for _, n := range sizes {
		content := bytes.Repeat([]byte{byte(n)}, n)
		if err := os.WriteFile(src, content, 0600); err != nil {
			t.Fatal(err)
		}
		for _, m := range sizes {
			if err := os.WriteFile(dst, bytes.Repeat([]byte{0xff}, m), 0600); err != nil {
				t.Fatal(err)
			}
			if err := file.E复制文件(src, dst); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(dst); err != nil || !bytes.Equal(got, content) {
				t.Fatalf("%d 覆盖 %d 得到 %d 字节，错误 %v", n, m, len(got), err)
			}
		}
		if file.E复制文件(src, src) == nil {
			t.Fatal("允许覆盖源文件自身")
		}
		if got, err := os.ReadFile(src); err != nil || !bytes.Equal(got, content) {
			t.Fatal("源文件已更改")
		}
	}
	if err := file.E复制文件(dir, filepath.Join(dir, "无效")); err == nil {
		t.Fatal("将目录作为普通文件复制")
	}
	if _, err := os.Stat(filepath.Join(dir, "无效")); !os.IsNotExist(err) {
		t.Fatal("无效源文件导致创建了目标文件")
	}
	t.Run("硬链接", func(t *testing.T) {
		alias := filepath.Join(dir, "别名")
		if err := os.Link(src, alias); err != nil {
			t.Skipf("当前文件系统不支持硬链接 %v", err)
		}
		before, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if file.E复制文件(src, alias) == nil {
			t.Fatal("允许覆盖同一文件的硬链接")
		}
		if got, err := os.ReadFile(src); err != nil || !bytes.Equal(got, before) {
			t.Fatal("源文件被截断")
		}
	})
}

// Test目录复制与枚举属性 核对目录相对层级、遍历顺序、多个后缀的空段、重复复制与自包含路径。
func Test目录复制与枚举属性(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "数据")
	dst := filepath.Join(dir, "数据副本")
	for _, name := range []string{"a/a.txt", "a/b/b.jpg", "b/b.TXT", "c.txt", "d.jpg", "e"} {
		if err := file.E写到文件(filepath.Join(src, name), []byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.E写到文件(filepath.Join(dst, "a/a.txt"), bytes.Repeat([]byte{1}, 300)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := file.E复制目录(src, dst); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(dst, "a/a.txt")); err != nil || string(got) != "a/a.txt" {
		t.Fatalf("嵌套副本 %q %v", got, err)
	}
	for _, pattern := range []string{"", " | ", ".txt|.jpg", "|.txt| |.jpg|"} {
		for _, recursive := range []bool{false, true} {
			got := []string{"已有"}
			if err := file.E文件枚举(dst, pattern, &got, false, recursive); err != nil {
				t.Fatal(err)
			}
			all := pattern == "" || pattern == " | "
			want := []string{"已有"}
			if recursive {
				want = append(want, "a.txt", "b.jpg")
				if all {
					want = append(want, "b.TXT")
				}
			}
			want = append(want, "c.txt", "d.jpg")
			if all {
				want = append(want, "e")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("后缀 %q 递归 %v 得到 %v，期望 %v", pattern, recursive, got, want)
			}
		}
	}
	if file.E文件枚举(src, "", nil, false, true) == nil || file.E目录枚举子目录(src, nil, true, true) == nil {
		t.Fatal("空结果指针")
	}
	for _, target := range []string{src, filepath.Join(src, "a"), filepath.Join(src, "a", "新增", "子目录")} {
		if err := file.E复制目录(src, target); err == nil {
			t.Fatalf("允许向源目录内复制 %s", target)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "a", "新增")); !os.IsNotExist(err) {
		t.Fatal("拒绝复制前已创建目录")
	}
	t.Run("目录别名", func(t *testing.T) {
		alias := filepath.Join(dir, "链接")
		if err := os.Symlink(filepath.Join(src, "a"), alias); err != nil {
			t.Skipf("当前环境不支持符号链接 %v", err)
		}
		if file.E复制目录(src, filepath.Join(alias, "递归")) == nil {
			t.Fatal("经别名复制到子目录")
		}
		if _, err := os.Stat(filepath.Join(src, "a", "递归")); !os.IsNotExist(err) {
			t.Fatal("实际创建了目标目录")
		}
	})
}

// Test临时文件属性 核对返回路径和已打开的文件身份，创建失败时不得返回部分结果。
func Test临时文件属性(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for i := 0; i < 32; i++ {
		f, name, err := file.E取临时文件名(dir)
		if err != nil || f == nil {
			t.Fatal("未生成文件", err)
		}
		opened, statErr := f.Stat()
		closed := f.Close()
		onDisk, err := os.Stat(name)
		if err != nil || statErr != nil || closed != nil || !os.SameFile(onDisk, opened) || names[name] || name != f.Name() || filepath.Dir(name) != dir {
			t.Fatalf("文件名或身份异常 %q", name)
		}
		names[name] = true
		if invalid, unused, err := file.E取临时文件名(filepath.Join(dir, strconv.Itoa(i), "不存在")); err == nil || invalid != nil || unused != "" {
			t.Fatal("失败返回了部分结果")
		}
	}
}

// Test位置极值属性 用任意精度整数复核机器字溢出，失败不得改变上次读写位置。
func Test位置极值属性(t *testing.T) {
	h := file.E打开内存文件()
	defer file.E关闭文件(h)
	if h == 0 || !file.E写出文本(h, "01234567") {
		t.Fatal("初始化失败")
	}
	limits := []int{math.MinInt, math.MinInt + 1, -9, -8, -1, 0, 1, 7, 8, 9, math.MaxInt - 1, math.MaxInt}
	for _, pos := range []int{0, 1, 8, 9, math.MaxInt - 1, math.MaxInt} {
		for origin, base := range map[int]int{file.E文件首: 0, file.E现行位置: pos, file.E文件尾: 8} {
			for _, delta := range limits {
				if !file.E移动读写位置(h, pos) {
					t.Fatal("初始定位失败")
				}
				next := new(big.Int).Add(big.NewInt(int64(base)), big.NewInt(int64(delta)))
				ok := next.Sign() >= 0 && next.BitLen() < strconv.IntSize
				want := pos
				if ok {
					want = int(next.Int64())
				}
				if got := file.E移动读写位置(h, origin, delta); got != ok || file.E取读写位置(h) != want {
					t.Fatalf("位置 %d 基准 %d 增量 %d，预期结果 %v 位置 %d", pos, base, delta, ok, want)
				}
			}
		}
	}
}

// Test区域互斥属性 穷举八字节内所有非空区间对，用逐字节占用表判断是否允许第二个文件号加锁。
func Test区域互斥属性(t *testing.T) {
	path := filepath.Join(t.TempDir(), "范围")
	if err := os.WriteFile(path, make([]byte, 8), 0600); err != nil {
		t.Fatal(err)
	}
	a, b := file.E打开文件(path), file.E打开文件(path)
	defer file.E关闭文件(a)
	defer file.E关闭文件(b)
	if a == 0 || b == 0 {
		t.Fatal("共享打开失败")
	}
	for i := 0; i < 8; i++ {
		for j := i + 1; j <= 8; j++ {
			if !file.E锁住文件(a, i, j-i) {
				t.Fatalf("初次加锁失败 [%d,%d)", i, j)
			}
			var used [8]bool
			for pos := i; pos < j; pos++ {
				used[pos] = true
			}
			for start := 0; start < 8; start++ {
				for end := start + 1; end <= 8; end++ {
					free := true
					for pos := start; pos < end; pos++ {
						free = free && !used[pos]
					}
					if got := file.E锁住文件(b, start, end-start); got != free {
						t.Fatalf("锁 [%d,%d) 与 [%d,%d) 得到 %v", i, j, start, end, got)
					}
					if free && !file.E解锁文件(b, start, end-start) {
						t.Fatal("释放第二个锁失败")
					}
				}
			}
			if !file.E解锁文件(a, i, j-i) {
				t.Fatal("释放第一个锁失败")
			}
		}
	}
}

// Test文件名分解属性 验证带点的目录与多重后缀按最后一个文件名分解，末尾斜线保留目录名中的点。
func Test文件名分解属性(t *testing.T) {
	for _, dir := range []string{"", "/", "路径/", "v1.2/子目录/", "a.b.c/"} {
		for _, base := range []string{"a", "a.b", "a.b.c", ".env", "..名字", "你好😀", ".归档.zip", "末尾.", "..tar.gz", "全角．号"} {
			filePath := dir + base
			i := strings.LastIndexByte(base, '.')
			if i < 0 {
				i = len(base)
			}
			for _, ext := range []string{file.E路径取扩展名(filePath), file.E文件取扩展名(filePath)} {
				if ext != base[i:] || file.E文件取文件名(filePath, false)+ext != base || file.E文件取文件名(filePath, true) != base {
					t.Fatalf("%q 不能按末个点分解，扩展名 %q", filePath, ext)
				}
			}
			if file.E文件取扩展名(filePath+"/") != "" || file.E文件取文件名(filePath+"/", false) != base {
				t.Fatalf("目录 %q 不应删除后缀", filePath)
			}
		}
	}
}
