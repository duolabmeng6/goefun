package main

import . "github.com/duolabmeng6/goefun/v2/core"

// 写入行 在单独的源文件中使用易语言风格的点导入命令。
func 写入行(号 int, 城市 string) bool {
	return E写文本行(号, E取文本左边(城市, 2))
}
