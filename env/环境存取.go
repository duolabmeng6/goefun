package env

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// E取命令行 返回当前进程的 [os.Args]，首项通常为程序名。修改返回的切片也会改变进程参数。
func E取命令行() []string {
	return os.Args
}

// E取运行目录 将命令行首项的目录转为绝对路径，并把反斜线替换为正斜线。
//
// 仅有程序名时使用当前工作目录。结果不解析符号链接，也不搜索 PATH。
func E取运行目录() string {
	dir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		fmt.Println(err)
	}
	return strings.Replace(dir, "\\", "/", -1)
}

// E取运行源文件路径 返回调用者源文件所在的目录。路径受编译时的路径裁剪影响。
func E取运行源文件路径() string {
	return filepath.Dir(调用文件())
}

// E读环境变量 读取当前进程中的环境变量，未设置和空值按相同规则处理。
//
// 省略默认值时返回空串，否则将第一个默认值转换为文本。
func E读环境变量(环境变量名称 string, 默认值 ...interface{}) string {
	var def string
	if len(默认值) > 0 {
		def = convert.E到文本(默认值[0])
	}
	e := os.Getenv(环境变量名称)
	if e == "" {
		return def
	} else {
		return e
	}
}

// E写环境变量 设置当前进程的环境变量，返回操作是否成功。子进程可继承修改后的环境。
func E写环境变量(环境变量名称 string, 欲写入内容 string) bool {
	err := os.Setenv(环境变量名称, 欲写入内容)
	return err == nil
}

// Env 读取当前进程中的环境变量。
//
// 变量为空或缺失时返回默认值，详见 [E读环境变量]。
func Env(环境变量名称 string, 默认值 string) string {
	v := E读环境变量(环境变量名称, 默认值)
	return v
}

// E设置命令行 在默认参数集合中注册字符串选项，并将默认值写入非空的 value 指针。重复注册同名选项会 panic。
func E设置命令行(name string, defaultvalue string, help string, value *string) {
	flag.StringVar(value, name, defaultvalue, help)
}

// E命令行解析 使用默认参数集合解析程序名后的参数。错误处理取决于该集合的配置，默认可能退出进程。
func E命令行解析() {
	flag.Parse()
}

// GetModuleName 从调用者的源文件路径推导目录名称。
//
// 路径含有 src 时取其后的目录段，否则保留整个目录路径。使用斜线连接，不读取 go.mod。
func GetModuleName() string {
	return extractModuleName(getModulePath(调用文件()))
}

// getModulePath 将文件名转为绝对路径后取所在目录，无法获取绝对路径时会 panic。
func getModulePath(filename string) string {
	absPath, err := filepath.Abs(filename)
	if err != nil {
		panic(err)
	}

	modulePath := filepath.Dir(absPath)
	return modulePath
}

// extractModuleName 取第一个非末尾 src 之后的目录段，未找到时将完整路径统一为斜线分隔。
func extractModuleName(modulePath string) string {
	// 模块路径形如 "/go/src/github.com/username/project/module"
	// 提取出模块名称为 "github.com/username/project/module"
	parts := strings.Split(modulePath, string(filepath.Separator))
	startIndex := 0
	for i, part := range parts {
		if part == "src" && i+1 < len(parts) {
			startIndex = i + 1
			break
		}
	}

	moduleName := strings.Join(parts[startIndex:], "/")
	return moduleName
}

// 调用文件 跳过统一入口的转调帧，从调用栈中取实际调用方的源文件。
func 调用文件() string {
	var pcs [4]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if !strings.HasPrefix(frame.Function, "github.com/duolabmeng6/goefun/v2/core.") || !more {
			return frame.File
		}
	}
}
