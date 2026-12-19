package ecore

import (
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

// E取运行源文件路径 返回调用者源文件所在的目录。路径受编译时的路径裁剪影响，无法读取调用者信息时会 panic。
func E取运行源文件路径() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		panic("无法获取当前文件路径")
	}
	// 获取当前源文件所在的目录
	dir := filepath.Dir(filename)
	return dir
}

// E读环境变量 读取当前进程中的环境变量，未设置和空值按相同规则处理。
//
// 当前实现只有在提供至少两个可选参数时才采用第一个作为默认值。只给一个默认值时，缺失项仍返回空串。
func E读环境变量(环境变量名称 string, 默认值 ...interface{}) string {
	var def string
	if len(默认值) > 1 {
		def = E到文本(默认值[0])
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

// E加载环境变量_从文件 从 dotenv 文件加载当前进程未设置的环境变量。读取或解析失败时输出调试信息并返回 false。
func E加载环境变量_从文件(filepath string) bool {
	err := godotenv.Load(filepath)
	if err != nil {
		E调试输出("加载环境变量文件失败文件路径为:"+filepath, "错误信息为", err)
		return false
	}
	return true
}

// E加载环境变量_从内容到map 解析 dotenv 文本并返回键值映射和解析错误，不修改进程环境。
func E加载环境变量_从内容到map(s string) (map[string]string, error) {
	myEnv, err := godotenv.Unmarshal(s)
	return myEnv, err
}

// Env 读取当前进程中的环境变量。
//
// 当前实现向 [E读环境变量] 传入一个默认值，变量为空或缺失时仍返回空串。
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
// 路径含有 src 时取其后的目录段，否则保留整个目录路径。使用斜线连接，不读取 go.mod。获取调用位置失败时会 panic。
func GetModuleName() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		panic("Failed to get current file path")
	}

	modulePath := getModulePath(filename)
	moduleName := extractModuleName(modulePath)

	return moduleName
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
