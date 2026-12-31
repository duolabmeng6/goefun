package ini_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/ini"
)

// 创建不区分大小写的配置。
func ExampleNew配置项() {
	cfg := ini.New配置项("[APP]\nCity=杭州", false)
	fmt.Println(cfg.E读配置项("app", "city", "未设置"))
	// Output:
	// 杭州
}

// 加载前启用忽略大小写的选项。
func ExampleE配置项_E设置节名不区分大小写() {
	var cfg ini.E配置项
	cfg.E设置节名不区分大小写()
	if !cfg.E加载配置项从内存("[APP]\nPORT=9001") {
		panic("加载失败")
	}
	fmt.Println(cfg.E读配置项("app", "port", ""))
	// Output:
	// 9001
}

// 从临时文件载入端口号。
func ExampleE配置项_E加载配置项从文件() {
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "app.ini")
	if err := os.WriteFile(file, []byte("[app]\nport=8000"), 0600); err != nil {
		panic(err)
	}
	var cfg ini.E配置项
	if !cfg.E加载配置项从文件(file) {
		panic("加载失败")
	}
	fmt.Println(cfg.E读配置项("app", "port", ""))
	// Output:
	// 8000
}

// 由内存中的 INI 字符串载入配置。
func ExampleE配置项_E加载配置项从内存() {
	var cfg ini.E配置项
	if !cfg.E加载配置项从内存("[app]\nname=示例") {
		panic("加载失败")
	}
	fmt.Println(cfg.E读配置项("app", "name", ""))
	// Output:
	// 示例
}

// 用默认端口处理缺失项。
func ExampleE配置项_E读配置项() {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	fmt.Println(cfg.E读配置项("app", "tls", "443"))
	fmt.Println(cfg.E取项名("app"))
	// Output:
	// 443
	// [city port]
}

// 只让北店免运费，其他店保留总店设置。
func ExampleE配置项_E写配置项() {
	cfg := ini.New配置项("[shop]\n运费=500", true)
	cfg.E写配置项("shop.北", "运费", "0")
	fmt.Println(cfg.E读配置项("shop.北", "运费", ""))
	fmt.Println(cfg.E读配置项("shop.南", "运费", ""))
	// Output:
	// 0
	// 500
}

// 保存配置后用另一个对象读回。
func ExampleE配置项_E写到文件() {
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "app.ini")
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	cfg.E写到文件(file)
	var loaded ini.E配置项
	if !loaded.E加载配置项从文件(file) {
		panic("保存后无法读回")
	}
	fmt.Println(loaded.E读配置项("app", "city", ""))
	// Output:
	// 杭州
}

// 查看显式声明的配置节。
func ExampleE配置项_E取节名() {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	fmt.Println(cfg.E取节名())
	// Output:
	// [app]
}

// 列出一个节中的配置键。
func ExampleE配置项_E取项名() {
	cfg := ini.New配置项("[app]\ncity=杭州\nport=9001", true)
	fmt.Println(cfg.E取项名("app"))
	// Output:
	// [city port]
}
