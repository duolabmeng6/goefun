# 易语言命令迁移手册 · 文本

按命令查下表，按 Go 包查 [etext](API.md#etext-etext) 和 [ecore](API.md#ecore-ecore)。项目内可运行 `go doc ./etext E倒找文本`。导入 `github.com/duolabmeng6/goefun/v2/etext` 后即可使用下列六个函数。ecore 也提供这些函数，不要同时点导入两个包。

下表依据 GoEfun c0d5a2d 的实现、测试和本轮边界修复。左列是对应的易语言命令名，原版易语言的编码单位、可选参数和位置规则均待对照核实，不保证与原版逐项等价。Go 调用需传齐所有参数。

| 命令 | Go 调用示例 | 结果 | 单位与边界 |
|---|---|---|---|
| 取文本长度 | E取文本长度("甲Go") | 3 | int64 码点数，空串为 0 |
| 取文本左边 | E取文本左边("甲Go", 2) | 甲G | 数目为 int64，非正返回空串，超长取全文 |
| 取文本右边 | E取文本右边("甲Go", 2) | Go | 同左边，从末端取 |
| 取文本中间 | E取文本中间("甲Go", 1, 2) | Go | 起点、数目均为 int64。0 起算，负起点按 0，超长截尾，起点超过末尾或数目非正返回空串 |
| 寻找文本 | E寻找文本("甲Go乙Go", "go", 1, true) | 2 | int 起点与结果从 1 计数，起点小于 1 按 1 处理，找不到返回 -1 |
| 倒找文本 | E倒找文本("甲Go乙Go", "Go", 0, false) | 4 | 在前 N 个码点内倒找，N 不在 1 到全文长度之间时查全文。返回 0 起算的 int 偏移，找不到返回 -1 |

两种查找最后一个参数为 true 时先对两段文本用 strings.ToLower 转小写。子文本为空时，正向查找可匹配到末尾后一位，超过该位置返回 -1。倒找空串返回搜索范围长度。码点与屏幕上的字符可能不同，例如 a 加组合重音占两个码点。无效 UTF-8 按 Go 的 rune 解码规则处理。

## 示例：找到 Go 后截取原文，缺失时输出“未找到”

正向查找成功后减 1 才能截取，倒找成功后直接用返回值。先检查 -1，否则负起点被当作 0，可能取到错误内容。

~~~go
package main

import (
    "fmt"
    "github.com/duolabmeng6/goefun/v2/etext"
)

func main() {
    for _, s := range []string{"欢迎使用Go语言", "没有匹配"} {
        pos := etext.E寻找文本(s, "Go", 1, false)
        if pos == -1 {
            fmt.Println("未找到")
            continue
        }
        fmt.Println(etext.E取文本中间(s, int64(pos-1), 2))
    }
}
~~~

运行 `go test -count=1 -v ./etext -run '^Example$'` 验证上述输出。[旧项目点导入样例](../ecore/compat_test.go)与[包名前缀样例](../ecore/qualified_test.go)覆盖两种用法。

升级提示：过去左右截取负数、中间截取超过剩余长度可能 panic。现在分别返回空串和剩余内容。依赖 recover 判断输入错误的调用方应显式校验参数。
