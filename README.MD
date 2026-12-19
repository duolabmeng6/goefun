# GoEfun 易函数

GoEfun 为易语言开发者、Go 项目和 AI 编程助手提供中文函数。旧代码可继续使用 ecore。新项目仅需查找和截取文本时，可直接使用只依赖标准库的 etext。

- [按易语言命令查文本用法](docs/text.md) · [按 Go 包查公开接口](docs/API.md)
- [模块审计与验证范围](docs/audit.md) · [生产依赖](docs/dependencies.md)
- [使用技能](.agents/skills/goefun/SKILL.md) · [开发技能](.agents/skills/goefun-development/SKILL.md)

开发版本见 .go-version，最低 Go 1.20。在仓库根目录运行 `go test ./etext` 快速验证。安装依赖后运行 `bash scripts/check.sh` 检查构建、静态分析和选定的离线测试。公网、数据库、云服务和本机系统集成用例需独立准备，验证范围见审计记录。

## 使用方法

完整的离线示例见[文本手册](docs/text.md)。以下传统点导入示例涉及公网请求，服务可用性由第三方决定。

### 引入模块

```go
package main

import (
	. "github.com/duolabmeng6/goefun/ecore"
	. "github.com/duolabmeng6/goefun/ehttp"
	. "github.com/duolabmeng6/goefun/etool"
)

func main() {
	E调试输出("欢迎使用 go-efun")
	http := NewHttp()
	返回文本, err := http.Get("https://example.com/")
	if err != nil {
		E调试输出("访问失败", err)
		return
	}
	E调试输出(返回文本)

	data := New存取键值表()
	data.Set("aaa", "111")
	data.Set("bbb", "222")
	data.Set("ccc", "333")
	data.SetArray("list", "a")
	data.SetArray("list", "b")
	data.SetArray("list", "c")

	E调试输出(data.ToJson(true))

	E调试输出(E取md5从文本("1234567"))

	E调试输出(E取现行时间().E时间到文本("Y-m-d H:i:s"))

}


```

# 文档

https://pkg.go.dev/github.com/duolabmeng6/goefun#section-sourcefiles

# 赞赏

如果觉得不错，可以请作者喝杯咖啡

![赞赏](swskm.jpg)