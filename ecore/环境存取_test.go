package ecore_test

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// E加载环境变量 使用同一组配置检查文件加载和纯文本解析的不同副作用。
var E加载环境变量 = struct {
	从文件     func(string) bool
	从内容到map func(string) (map[string]string, error)
}{ecore.E加载环境变量_从文件, ecore.E加载环境变量_从内容到map}

// TestE取命令行 核对程序名和参数都按原顺序返回。
func TestE取命令行(t *testing.T) {
	原参数 := os.Args
	defer func() { os.Args = 原参数 }()
	os.Args = []string{"demo", "-city", "杭州"}
	if got, want := ecore.E取命令行(), []string{"demo", "-city", "杭州"}; !reflect.DeepEqual(got, want) {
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
	if got := ecore.E取运行目录(); got != filepath.ToSlash(want) {
		t.Fatalf("目录 %q，期望 %q", got, want)
	}
}

// TestE取运行源文件路径 比较调用者文件所在目录。
func TestE取运行源文件路径(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法读取当前文件名")
	}
	if got := ecore.E取运行源文件路径(); got != filepath.Dir(file) {
		t.Fatalf("目录 %q，文件 %q", got, file)
	}
}

// TestGetModuleName 核对调用目录的最后一段。
func TestGetModuleName(t *testing.T) {
	got := ecore.GetModuleName()
	if filepath.Base(got) != "ecore" {
		t.Fatalf("调用目录 %q", got)
	}
}

// TestE写环境变量 验证非法名称和合法赋值。
func TestE写环境变量(t *testing.T) {
	const key = "GOEFUN_TEST_KEY"
	t.Setenv(key, "")
	if ecore.E写环境变量("x=y", "bad") {
		t.Fatal("环境变量名不能包含等号")
	}
	if !ecore.E写环境变量(key, "新值") || os.Getenv(key) != "新值" {
		t.Fatal("赋值失败")
	}
}

// TestE读环境变量 区分单个默认参数和多个默认参数。
func TestE读环境变量(t *testing.T) {
	const key = "GOEFUN_TEST_KEY"
	t.Setenv(key, "")
	if got := ecore.E读环境变量(key, "缺省"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.E读环境变量(key, "缺省", nil); got != "缺省" {
		t.Errorf("得到 %v，期望 %v", got, "缺省")
	}
}

// TestEnv 记录变量为空时默认值未生效的行为。
func TestEnv(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "")
	if got := ecore.Env("GOEFUN_TEST_KEY", "fallback"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE加载环境变量_从文件 确认 dotenv 文件不会覆盖已有值。
func TestE加载环境变量_从文件(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "原值")
	file := filepath.Join(t.TempDir(), "app.env")
	if err := os.WriteFile(file, []byte("GOEFUN_TEST_KEY=新值"), 0600); err != nil {
		t.Fatal(err)
	}
	if !E加载环境变量.从文件(file) || os.Getenv("GOEFUN_TEST_KEY") != "原值" {
		t.Fatal("已存在的变量被覆盖")
	}
}

// TestE加载环境变量_从内容到map 验证解析结果与进程环境相互独立。
func TestE加载环境变量_从内容到map(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "原值")
	m, err := E加载环境变量.从内容到map("GOEFUN_TEST_KEY=新值")
	if err != nil || m["GOEFUN_TEST_KEY"] != "新值" || os.Getenv("GOEFUN_TEST_KEY") != "原值" {
		t.Fatalf("配置 %v，错误 %v", m, err)
	}
}

// TestE设置命令行 检查默认值以及选项注册。
func TestE设置命令行(t *testing.T) {
	原选项 := flag.CommandLine
	defer func() { flag.CommandLine = 原选项 }()
	flag.CommandLine = flag.NewFlagSet("demo", flag.ContinueOnError)
	var city string
	ecore.E设置命令行("city", "上海", "城市", &city)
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
	ecore.E设置命令行("city", "上海", "城市", &city)
	ecore.E命令行解析()
	if got := city; got != "杭州" {
		t.Errorf("得到 %v，期望 %v", got, "杭州")
	}
}
