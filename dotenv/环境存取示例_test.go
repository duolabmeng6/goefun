package dotenv_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/dotenv"
)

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
	fmt.Println(dotenv.E加载环境变量_从文件(文件), os.Getenv(key))
	// Output:
	// true 杭州
}

// 只解析配置，不改变当前进程的环境。
func ExampleE加载环境变量_从内容到map() {
	配置, err := dotenv.E加载环境变量_从内容到map("CITY=杭州\nPORT=8000")
	if err != nil {
		panic(err)
	}
	fmt.Println(配置["CITY"], 配置["PORT"])
	// Output:
	// 杭州 8000
}
