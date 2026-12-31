package console

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// E标准输出 将全部参数作为一个切片写到标准输出，带方括号和末尾换行。
func E标准输出(欲写入的数据 ...interface{}) {
	fmt.Print(欲写入的数据, "\n")
}

// input 在同一输入流的连续调用间保留预读的后续行。
var input struct {
	sync.Mutex
	file   *os.File
	reader *bufio.Reader
}

// E标准输入 等待并读取一行，去掉末尾换行符和行尾的单个回车。
//
// 多次调用按顺序消费同一输入流，末行不需要换行。空行和没有读到数据均返回空串。
// 函数会预读后续内容，读取期间请勿混用其他读取方式或移动文件位置。
// 换用新的 [os.Stdin] 后丢弃原来预读的内容。
func E标准输入() string {
	input.Lock()
	defer input.Unlock()
	if input.reader == nil {
		input.reader = bufio.NewReaderSize(nil, 64<<10)
	}
	if input.file != os.Stdin || input.file == nil {
		input.file = os.Stdin
		input.reader.Reset(input.file)
	}
	line, _ := input.reader.ReadString('\n')
	if input.reader.Buffered() == 0 {
		input.reader.Reset(nil)
		input.file = nil
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}
