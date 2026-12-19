package ecore_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 以字节形式读取中文内容。
func ExampleE读入文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(len(ecore.E读入文件(文件名)))
	// Output:
	// 6
}

// 按原样读取留言。
func ExampleE读入文本() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读入文本(文件名))
	// Output:
	// 你好
}

// 判断工作目录是否为绝对路径。
func ExampleE取当前目录() {
	fmt.Println(filepath.IsAbs(ecore.E取当前目录()))
	// Output:
	// true
}

// 临时切换工作目录，结束时切回原目录。
func ExampleE置当前目录() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	原目录, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err := ecore.E置当前目录(目录); err != nil {
		panic(err)
	}
	defer os.Chdir(原目录)
	当前, err := os.Stat(".")
	if err != nil {
		panic(err)
	}
	目标, err := os.Stat(目录)
	if err != nil {
		panic(err)
	}
	fmt.Println(os.SameFile(当前, 目标))
	// Output:
	// true
}

// 在临时目录下新建一层目录。
func ExampleE创建目录() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	新目录 := filepath.Join(目录, "相册")
	if err := ecore.E创建目录(新目录); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(新目录))
	// Output:
	// true
}

// 一次创建相册和年份子目录。
func ExampleE创建目录多级() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	子目录 := filepath.Join(目录, "相册", "2026")
	if err := ecore.E创建目录多级(子目录); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(子目录))
	// Output:
	// true
}

// 删除刚创建的临时目录和其中的留言。
func ExampleE删除目录() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := ecore.E删除目录(目录); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(目录))
	// Output:
	// false
}

// 复制留言到同一目录下的新文件。
func ExampleE复制文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	目标 := filepath.Join(目录, "定稿.txt")
	if err := ecore.E复制文件(文件名, 目标); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(文件名), ecore.E读入文本(目标))
	// Output:
	// true 你好
}

// 把草稿改名为定稿。
func ExampleE文件更名() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	目标 := filepath.Join(目录, "定稿.txt")
	if err := ecore.E文件更名(文件名, 目标); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(文件名), ecore.E读入文本(目标))
	// Output:
	// false 你好
}

// 把文件移到新的位置。
func ExampleE移动文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	目标 := filepath.Join(目录, "定稿.txt")
	if err := ecore.E移动文件(文件名, 目标); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(文件名), ecore.E读入文本(目标))
	// Output:
	// false 你好
}

// 复制一个留言目录到同级目录。
func ExampleE复制目录() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	源 := filepath.Join(目录, "原稿")
	目标 := filepath.Join(目录, "备份")
	if err := os.Mkdir(源, 0700); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(源, "留言.txt"), []byte("备份内容"), 0600); err != nil {
		panic(err)
	}
	if err := ecore.E复制目录(源, 目标); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读入文本(filepath.Join(目标, "留言.txt")))
	// Output:
	// 备份内容
}

// 删除刚写入的留言文件。
func ExampleE删除文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := ecore.E删除文件(文件名); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(文件名))
	// Output:
	// false
}

// 用布尔返回值判断删除是否成功。
func ExampleE文件删除() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件删除(文件名))
	// Output:
	// true
}

// 在写入前后检查目标路径。
func ExampleE文件是否存在() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	fmt.Println(ecore.E文件是否存在(文件名))
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E文件是否存在(文件名))
	// Output:
	// false
	// true
}

// 按字节统计两个汉字的大小。
func ExampleE取文件尺寸() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E取文件尺寸(文件名))
	// Output:
	// 6
}

// 在系统临时目录创建文件，先关闭再删除。
func ExampleE取临时文件名() {
	文件, 路径, err := ecore.E取临时文件名("")
	if err != nil {
		panic(err)
	}
	defer os.Remove(文件.Name())
	defer 文件.Close()
	fmt.Println(路径 == 文件.Name(), ecore.E文件是否存在(路径))
	// Output:
	// true true
}

// 列出符合后缀条件的文件名。
func ExampleE文件枚举() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := os.Mkdir(filepath.Join(目录, "相册"), 0700); err != nil {
		panic(err)
	}
	var 列表 []string
	if err := ecore.E文件枚举(目录, ".txt|.jpg", &列表, false, false); err != nil {
		panic(err)
	}
	fmt.Println(列表)
	// Output:
	// [留言.txt]
}

// 只列出当前目录中的子目录。
func ExampleE目录枚举子目录() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := os.Mkdir(filepath.Join(目录, "相册"), 0700); err != nil {
		panic(err)
	}
	var 列表 []string
	if err := ecore.E目录枚举子目录(目录, &列表, false, false); err != nil {
		panic(err)
	}
	fmt.Println(列表)
	// Output:
	// [相册]
}

// 直接写入字符串并读回。
func ExampleE文件写出() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := ecore.E文件写出(文件名, "新留言"); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读入文本(文件名))
	// Output:
	// 新留言
}

// 查看追加后的换行符。
func ExampleE文件追加文本() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := ecore.E文件追加文本(文件名, "！"); err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", ecore.E读入文本(文件名))
	// Output:
	// "你好！\r\n"
}

// 保存修改后的内容。
func ExampleE文件保存() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("你好"), 0600); err != nil {
		panic(err)
	}
	if err := ecore.E文件保存(文件名, "新版"); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读入文本(文件名))
	// Output:
	// 新版
}

// 根据 PNG 文件头识别格式。
func ExampleE取文件Mime() {
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件名 := filepath.Join(目录, "留言.txt")
	if err := os.WriteFile(文件名, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E取文件Mime(文件名))
	// Output:
	// image/png
}
