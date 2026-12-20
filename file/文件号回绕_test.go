package file

import (
	"bytes"
	"math"
	"testing"
)

// Test文件号回绕属性 验证超过 int 上限后跳过在用号码、回收空号，且新文件不继承旧内容。
func Test文件号回绕属性(t *testing.T) {
	文件表.Lock()
	if len(文件表.项) != 0 {
		文件表.Unlock()
		t.Fatal("测试开始时仍有打开的文件")
	}
	saved := 文件表.下一个
	文件表.下一个 = 0
	文件表.Unlock()
	设游标 := func(n int) {
		文件表.Lock()
		文件表.下一个 = n
		文件表.Unlock()
	}
	defer func() {
		E关闭所有文件()
		设游标(saved)
	}()

	const total = 129
	for i := 1; i <= total; i++ {
		if h := E打开内存文件(); h != i || !E写出字节集(h, []byte{byte(i)}) {
			t.Fatalf("准备文件号 %d，得到 %d", i, h)
		}
	}
	for hole := 1; hole <= total; hole++ {
		设游标(math.MaxInt - 1)
		last := E打开内存文件()
		if last != math.MaxInt {
			t.Fatalf("最大文件号得到 %d", last)
		}
		E关闭文件(hole)
		if got := E取文件长度(hole); got != -1 {
			t.Fatalf("关闭后文件号 %d 仍可读，长度 %d", hole, got)
		}
		if h := E打开内存文件(); h != hole || E取文件长度(h) != 0 {
			t.Fatalf("空号 %d，重新打开得到 %d，期望新的空文件", hole, h)
		}
		if !E写出字节集(hole, []byte{byte(hole), 42}) || E取文件长度(last) != 0 {
			t.Fatalf("回绕后写入文件号 %d 失败或影响了最大文件号", hole)
		}
		E关闭文件(last)
		for i := 1; i <= total; i++ {
			want := []byte{byte(i)}
			if i <= hole {
				want = append(want, 42)
			}
			if !E移动读写位置(i, 0) || !bytes.Equal(E读入字节集(i, 3), want) {
				t.Fatalf("回绕到 %d 后，文件号 %d 应能读到 %x", hole, i, want)
			}
		}
	}
}
