package dotenv

import "github.com/joho/godotenv"

// E加载环境变量_从文件 从 dotenv 文件加载当前进程未设置的环境变量。读取或解析失败时返回 false。
func E加载环境变量_从文件(filepath string) bool {
	return godotenv.Load(filepath) == nil
}

// E加载环境变量_从内容到map 解析 dotenv 文本并返回键值映射和解析错误，不修改进程环境。
func E加载环境变量_从内容到map(s string) (map[string]string, error) {
	return godotenv.Unmarshal(s)
}
