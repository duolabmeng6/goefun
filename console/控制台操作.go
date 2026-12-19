package console

import (
	"bufio"
	"fmt"
	"os"
)

// E标准输出 将全部参数作为一个切片写到标准输出，带方括号和末尾换行。
func E标准输出(欲写入的数据 ...interface{}) {
	fmt.Print(欲写入的数据, "\n")
}

// E标准输入 从标准输入扫描一行并去掉行尾换行。
//
// 每次调用都会创建新的扫描器，没有输入时会等待，遇到输入结束或扫描失败可能返回空串。
func E标准输入() string {
	input := bufio.NewScanner(os.Stdin)
	input.Scan()
	return input.Text()
}
