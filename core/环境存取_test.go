package core_test

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// TestE取命令行 核对程序名和参数都按原顺序返回。
func TestE取命令行(t *testing.T) {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	if got, want := core.E取命令行(), []string{"demo", "-city", "杭州"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE取运行目录 验证返回路径为绝对路径且使用斜线。
func TestE取运行目录(t *testing.T) {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	want, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got := core.E取运行目录(); got != filepath.ToSlash(want) {
		t.Fatalf("目录 %q，期望 %q", got, want)
	}
}

// TestE取运行源文件路径 比较调用者文件所在目录。
func TestE取运行源文件路径(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法读取当前文件名")
	}
	if got := core.E取运行源文件路径(); got != filepath.Dir(file) {
		t.Fatalf("目录 %q，文件 %q", got, file)
	}
}

// TestGetModuleName 核对调用目录的最后一段。
func TestGetModuleName(t *testing.T) {
	got := core.GetModuleName()
	if filepath.Base(got) != "core" {
		t.Fatalf("调用目录 %q", got)
	}
}

// TestE写环境变量 验证非法名称和合法赋值。
func TestE写环境变量(t *testing.T) {
	const key = "GOEFUN_TEST_KEY"
	t.Setenv(key, "")
	if core.E写环境变量("x=y", "bad") {
		t.Fatal("环境变量名不能包含等号")
	}
	if !core.E写环境变量(key, "新值") || os.Getenv(key) != "新值" {
		t.Fatal("赋值失败")
	}
}

// TestE读环境变量 核对单个默认值和多个参数时均采用第一个值。
func TestE读环境变量(t *testing.T) {
	const key = "GOEFUN_TEST_KEY"
	t.Setenv(key, "")
	if got := core.E读环境变量(key, "缺省"); got != "缺省" {
		t.Errorf("得到 %v，期望 %v", got, "缺省")
	}
	if got := core.E读环境变量(key, "缺省", nil); got != "缺省" {
		t.Errorf("得到 %v，期望 %v", got, "缺省")
	}
}

// TestEnv 核对变量为空时采用默认值。
func TestEnv(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "")
	if got := core.Env("GOEFUN_TEST_KEY", "fallback"); got != "fallback" {
		t.Errorf("得到 %v，期望 %v", got, "fallback")
	}
}

// TestE设置命令行 检查默认值以及选项注册。
func TestE设置命令行(t *testing.T) {
	原选项 := flag.CommandLine
	defer func() { flag.CommandLine = 原选项 }()
	flag.CommandLine = flag.NewFlagSet("demo", flag.ContinueOnError)
	var city string
	core.E设置命令行("city", "上海", "城市", &city)
	if city != "上海" || flag.Lookup("city") == nil {
		t.Fatal("未注册城市选项")
	}
}

// TestE命令行解析 检查命令行覆盖默认值。
func TestE命令行解析(t *testing.T) {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	原选项 := flag.CommandLine
	defer func() { flag.CommandLine = 原选项 }()
	flag.CommandLine = flag.NewFlagSet("demo", flag.ContinueOnError)
	var city string
	core.E设置命令行("city", "上海", "城市", &city)
	core.E命令行解析()
	if got := city; got != "杭州" {
		t.Errorf("得到 %v，期望 %v", got, "杭州")
	}
}
