// Command coreclient 在独立的调用方模块里交叉验证三种导入方式。
package main

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/array"
	"github.com/duolabmeng6/goefun/v3/core"
	"github.com/duolabmeng6/goefun/v3/datetime"
	"github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/text"
)

// main 从统一入口构造对象，用领域包接收类型并读取点导入写入的数据。
func main() {
	var items *array.StrArray = core.New文本型数组()
	items.E加入成员(text.E取文本左边("杭州东", 2))
	var day *core.E日期时间型 = datetime.E到时间("2024-02-29")
	h := file.E打开内存文件()
	defer core.E关闭文件(h)
	if !写入行(h, items.E取值(0)) || !core.E移到文件首(h) {
		panic("文件号不一致")
	}
	fmt.Println(file.E读入一行(h), day.E取月天数(), core.E取文本长度("Go语言"))
}
