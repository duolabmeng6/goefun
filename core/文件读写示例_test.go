package core_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/core"
)

// 创建临时文件，写入留言，再从文件首读回。
func ExampleE打开文件() {
	目录, err := os.MkdirTemp("", "留言-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	号 := core.E打开文件(filepath.Join(目录, "内容.txt"), core.E改读)
	if 号 == 0 {
		panic("无法打开文件")
	}
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "你好") || !core.E移到文件首(号) {
		panic("写入失败")
	}
	fmt.Println(core.E读入文本(号))
	// Output:
	// 你好
}

// 在内存中写入编号，按字节计算大小。
func ExampleE打开内存文件() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	fmt.Println(core.E写出文本(号, "A", 42), core.E取文件长度(号))
	// Output:
	// true 3
}

// 关闭文件号后再次查询其位置。
func ExampleE关闭文件() {
	号 := core.E打开内存文件()
	core.E关闭文件(号)
	fmt.Println(core.E取读写位置(号))
	// Output:
	// -1
}

// 在独立程序退出前一次关闭两个内存文件。
func ExampleE关闭所有文件() {
	甲 := core.E打开内存文件()
	乙 := core.E打开内存文件()
	core.E关闭所有文件()
	fmt.Println(core.E取文件长度(甲), core.E取文件长度(乙))
	// Output:
	// -1 -1
}

// 锁定前四个字节，重复加锁会失败。
func ExampleE锁住文件() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	fmt.Println(core.E锁住文件(号, 0, 4), core.E锁住文件(号, 0, 4))
	fmt.Println(core.E解锁文件(号, 0, 4))
	// Output:
	// true false
	// true
}

// 解锁时必须使用相同的位置和长度。
func ExampleE解锁文件() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E锁住文件(号, 2, 5) {
		panic("加锁失败")
	}
	fmt.Println(core.E解锁文件(号, 2, 4), core.E解锁文件(号, 2, 5))
	// Output:
	// false true
}

// 从文件尾向前移动两个字节。
func ExampleE移动读写位置() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "编号42") || !core.E移动读写位置(号, core.E文件尾, -2) {
		panic("定位失败")
	}
	fmt.Println(core.E读入文本(号))
	// Output:
	// 42
}

// 将位置移回第一个字节。
func ExampleE移到文件首() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "留言") {
		panic("写入失败")
	}
	fmt.Println(core.E移到文件首(号), core.E取读写位置(号))
	// Output:
	// true 0
}

// 在原有文字后追加一段。
func ExampleE移到文件尾() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "你好") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	if !core.E移到文件尾(号) || !core.E写出文本(号, "！") || !core.E移到文件首(号) {
		panic("追加失败")
	}
	fmt.Println(core.E读入文本(号))
	// Output:
	// 你好！
}

// 分两次读取，末段短于请求长度。
func ExampleE读入字节集() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出字节集(号, []byte{1, 0, 3}) || !core.E移到文件首(号) {
		panic("准备失败")
	}
	fmt.Println(core.E读入字节集(号, 2), core.E读入字节集(号, 2))
	// Output:
	// [1 0] [3]
}

// 连续写入两段二进制数据。
func ExampleE写出字节集() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出字节集(号, []byte{0, 26}, []byte{255}) || !core.E移到文件首(号) {
		panic("写入失败")
	}
	fmt.Println(core.E读入字节集(号, 3))
	// Output:
	// [0 26 255]
}

// 按字节数读取前缀，省略长度时读完余下文本。
func ExampleE读入文本_handle() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "Go语言") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	fmt.Println(core.E读入文本(号, 2), core.E读入文本(号))
	// Output:
	// Go 语言
}

// 拼接文本与数字，无需预先转换成字符串。
func ExampleE写出文本() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "数量", 3, "件") || !core.E移到文件首(号) {
		panic("写入失败")
	}
	fmt.Println(core.E读入文本(号))
	// Output:
	// 数量3件
}

// 逐行读到文件尾，保留中间的空行。
func ExampleE读入一行() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "甲\n\n乙") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	for !core.E是否在文件尾(号) {
		fmt.Printf("%q\n", core.E读入一行(号))
	}
	// Output:
	// "甲"
	// ""
	// "乙"
}

// 每个参数各占一行，行尾是回车和换行。
func ExampleE写文本行() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写文本行(号, "甲", "乙") || !core.E移到文件首(号) {
		panic("写入失败")
	}
	fmt.Printf("%q\n", core.E读入文本(号))
	// Output:
	// "甲\r\n乙\r\n"
}

// 按写入顺序将商品名和数量读入两个变量。
func ExampleE读入数据() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出数据(号, "铅笔", 12) || !core.E移到文件首(号) {
		panic("准备失败")
	}
	var 名称 string
	var 数量 int
	if !core.E读入数据(号, &名称, &数量) {
		panic("读取失败")
	}
	fmt.Println(名称, 数量)
	// Output:
	// 铅笔 12
}

// 观察小端短整数、零结尾文本和带长度字节集的布局。
func ExampleE写出数据() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出数据(号, uint16(258), "A", []byte{9, 8}) || !core.E移到文件首(号) {
		panic("写入失败")
	}
	fmt.Println(core.E读入字节集(号, core.E取文件长度(号)))
	// Output:
	// [2 1 65 0 2 0 0 0 9 8]
}

// 比较实际文件尾和文本终止标记。
func ExampleE是否在文件尾() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出字节集(号, []byte{26, 65}) || !core.E移到文件首(号) {
		panic("准备失败")
	}
	fmt.Println(core.E是否在文件尾(号), core.E是否在文件尾(号, true))
	// Output:
	// false true
}

// 查看写入一个汉字后的 UTF-8 字节位置。
func ExampleE取读写位置() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "中") {
		panic("写入失败")
	}
	fmt.Println(core.E取读写位置(号))
	// Output:
	// 3
}

// 读写位置移回开头后长度保持不变。
func ExampleE取文件长度() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "Go中") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	fmt.Println(core.E取文件长度(号))
	// Output:
	// 5
}

// 在两个字节之间插入缺少的元素。
func ExampleE插入字节集() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出字节集(号, []byte{1, 4}) || !core.E移动读写位置(号, 1) {
		panic("准备失败")
	}
	if !core.E插入字节集(号, []byte{2, 3}) || !core.E移到文件首(号) {
		panic("插入失败")
	}
	fmt.Println(core.E读入字节集(号, 4))
	// Output:
	// [1 2 3 4]
}

// 在前缀之后插入编号，位置停在插入点。
func ExampleE插入文本() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "A号") || !core.E移动读写位置(号, 1) {
		panic("准备失败")
	}
	if !core.E插入文本(号, 12) {
		panic("插入失败")
	}
	fmt.Println(core.E取读写位置(号), core.E读入文本(号))
	// Output:
	// 1 12号
}

// 在正文之前插入两行标题。
func ExampleE插入文本行() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "正文") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	if !core.E插入文本行(号, "标题", "作者") {
		panic("插入失败")
	}
	fmt.Println(core.E读入一行(号), core.E读入一行(号), core.E读入一行(号))
	// Output:
	// 标题 作者 正文
}

// 删除开头的三个字节并读回剩余文字。
func ExampleE删除数据() {
	号 := core.E打开内存文件()
	defer core.E关闭文件(号)
	if !core.E写出文本(号, "ID:杭州") || !core.E移到文件首(号) {
		panic("准备失败")
	}
	if !core.E删除数据(号, 3) {
		panic("删除失败")
	}
	fmt.Println(core.E读入文本(号))
	// Output:
	// 杭州
}
