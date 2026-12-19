package ecore_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 跳过程序名，读取示例中的选项。
func ExampleE取命令行() {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	fmt.Println(ecore.E取命令行()[1:])
	// Output:
	// [-city 杭州]
}

// 将程序路径中的目录转成绝对路径。
func ExampleE取运行目录() {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"bin/demo"}
	fmt.Println(filepath.Base(ecore.E取运行目录()))
	// Output:
	// bin
}

// 取得调用者源文件所在的目录。
func ExampleE取运行源文件路径() {
	fmt.Println(ecore.E取运行源文件路径() != "")
	// Output:
	// true
}

// 检查是否取得调用方的目录信息。
func ExampleGetModuleName() {
	fmt.Println(ecore.GetModuleName() != "")
	// Output:
	// true
}

// 写入临时环境变量，结束时恢复原值。
func ExampleE写环境变量() {
	const key = "GOEFUN_SAMPLE_CITY"
	旧值, 存在 := os.LookupEnv(key)
	defer func() {
		if 存在 {
			os.Setenv(key, 旧值)
		} else {
			os.Unsetenv(key)
		}
	}()
	fmt.Println(ecore.E写环境变量(key, "杭州"), os.Getenv(key))
	// Output:
	// true 杭州
}

// 读取本次示例设置的城市。
func ExampleE读环境变量() {
	const key = "GOEFUN_SAMPLE_CITY"
	旧值, 存在 := os.LookupEnv(key)
	defer func() {
		if 存在 {
			os.Setenv(key, 旧值)
		} else {
			os.Unsetenv(key)
		}
	}()
	if err := os.Setenv(key, "杭州"); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E读环境变量(key))
	// Output:
	// 杭州
}

// 读取已设置的城市名称。
func ExampleEnv() {
	const key = "GOEFUN_SAMPLE_CITY"
	旧值, 存在 := os.LookupEnv(key)
	defer func() {
		if 存在 {
			os.Setenv(key, 旧值)
		} else {
			os.Unsetenv(key)
		}
	}()
	if err := os.Setenv(key, "杭州"); err != nil {
		panic(err)
	}
	fmt.Println(ecore.Env(key, "未知"))
	// Output:
	// 杭州
}

// 从临时配置文件载入未设置的环境变量。
func ExampleE加载环境变量_从文件() {
	const key = "GOEFUN_SAMPLE_CITY"
	旧值, 存在 := os.LookupEnv(key)
	defer func() {
		if 存在 {
			os.Setenv(key, 旧值)
		} else {
			os.Unsetenv(key)
		}
	}()
	if err := os.Unsetenv(key); err != nil {
		panic(err)
	}
	目录, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(目录)
	文件 := filepath.Join(目录, "app.env")
	if err := os.WriteFile(文件, []byte(key+"=杭州"), 0600); err != nil {
		panic(err)
	}
	fmt.Println(ecore.E加载环境变量_从文件(文件), os.Getenv(key))
	// Output:
	// true 杭州
}

// 只解析配置，不改变当前进程的环境。
func ExampleE加载环境变量_从内容到map() {
	配置, err := ecore.E加载环境变量_从内容到map("CITY=杭州\nPORT=8000")
	if err != nil {
		panic(err)
	}
	fmt.Println(配置["CITY"], 配置["PORT"])
	// Output:
	// 杭州 8000
}

// 注册字符串选项，先读取默认值。
func ExampleE设置命令行() {
	原选项 := flag.CommandLine
	defer func() { flag.CommandLine = 原选项 }()
	flag.CommandLine = flag.NewFlagSet("demo", flag.ContinueOnError)
	var city string
	ecore.E设置命令行("city", "上海", "城市", &city)
	fmt.Println(city)
	// Output:
	// 上海
}

// 解析命令行中的城市参数。
func ExampleE命令行解析() {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	原选项 := flag.CommandLine
	defer func() { flag.CommandLine = 原选项 }()
	flag.CommandLine = flag.NewFlagSet("demo", flag.ContinueOnError)
	var city string
	ecore.E设置命令行("city", "上海", "城市", &city)
	ecore.E命令行解析()
	fmt.Println(city)
	// Output:
	// 杭州
}
