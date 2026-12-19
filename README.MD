# GoEfun 易函数

[![GoEfun 最新版本](https://img.shields.io/github/v/release/duolabmeng6/goefun?label=GoEfun&color=007d9c)](https://github.com/duolabmeng6/goefun/releases/latest)
[![最低 Go 版本](https://img.shields.io/github/go-mod/go-version/duolabmeng6/goefun)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/duolabmeng6/goefun/v2.svg)](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2)
[![Go checks](https://github.com/duolabmeng6/goefun/actions/workflows/check.yml/badge.svg?branch=master)](https://github.com/duolabmeng6/goefun/actions/workflows/check.yml)
[![MIT License](https://img.shields.io/github/license/duolabmeng6/goefun)](LICENSE)

**用熟悉的易语言命令写 Go。** GoEfun 是一套中文函数库，涵盖文本处理、时间换算、文件读写、HTTP 请求和数据解析。函数名保留中文，前缀 `E` 让 Go 可以跨包调用，例如 `E取文本左边`、`E分割文本`、`E取现行时间`。

[快速开始](#快速开始) · [文档导航](docs/文档导航.md) · [中文函数索引](docs/函数手册/函数总索引.md) · [可运行示例](docs/函数手册/使用示例索引.md) · [易语言迁移手册](docs/使用教程/文本处理.md) · [Go 包文档](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2#section-directories) · [版本记录](CHANGELOG.md)

## 快速开始

安装 [Go](https://go.dev/dl/) 1.20 或更高版本。在空目录中初始化示例项目并安装核心包。

```sh
go mod init example.com/goefun-demo
go get github.com/duolabmeng6/goefun/v2/ecore@latest
```

把下面的代码保存为 `main.go`。试着从一条取件短信中提取门店和取件码。

```go
package main

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

func main() {
	短信 := "【青禾书店】您的取件码为 0386，请于今日领取。"
	门店 := ecore.E文本取出中间文本(短信, "【", "】")
	取件码 := ecore.E文本取出中间文本(短信, "取件码为 ", "，")
	fmt.Printf("%s · 取件码 %s\n", 门店, 取件码)
}
```

运行 `go run .`，输出如下。

```text
青禾书店 · 取件码 0386
```

[查看函数说明](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/ecore#E文本取出中间文本)，或在项目目录运行 `go doc github.com/duolabmeng6/goefun/v2/ecore E文本取出中间文本`。

## 按任务查文档

| 想做什么 | Go 包 | 常用入口 |
| --- | --- | --- |
| 查找和截取中英文混排文本 | [etext](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/etext#pkg-index) | `E取文本长度`、`E取文本左边`、`E寻找文本` |
| 转拼音、处理日期、读写本地文件 | [ecore](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/ecore#pkg-index) | `E取拼音`、`E取现行时间`、`E写到文件` |
| 发送 HTTP 请求，读取响应状态 | [ehttp](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/ehttp#pkg-index) | `NewHttp`、`Get`、`E取状态码` |
| 操作键值表和队列 | [etool](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/etool#pkg-index) | `New存取键值表`、`New存取队列` |
| 解析 JSON、YAML 和 TOML | [model/ejson](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/model/ejson#pkg-index) | `NewEJson`、`E加载`、`E取值` |
| 压缩和解压文件 | [model/ezip](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/model/ezip#pkg-index) | `Zip压缩到文件`、`Zip解压从文件` |
| 读写 SQLite 数据库 | [model/esqlite](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/model/esqlite#pkg-index) | `NewESqlite`、`E打开数据库`、`E执行查询SQL` |

> **文本位置怎么数？** `E寻找文本` 从 1 开始计数，`E取文本中间` 从 0 开始计数。查找成功后先减 1 再截取。详见[查找与截取示例](docs/使用教程/文本处理.md)。

## 运行一个示例

想知道写入已存在的文件会发生什么？打开 [`E写到文件` 的示例和测试](ecore/写到文件示例_test.go)，或在克隆后的仓库根目录运行以下命令。

```sh
go doc ./ecore E写到文件
go test -count=1 -v ./ecore -run '^(Example|Test)E写到文件$'
```

示例把“你好，GoEfun！”写入临时文件，再读回比对。测试还会核对创建父目录、覆盖旧内容、写入空文件和写入失败。运行后应能看到 `ExampleE写到文件` 和 `TestE写到文件` 各自的 `PASS` 记录。

在[使用示例索引](docs/函数手册/使用示例索引.md)里按包和场景查找其他用法。索引链接到当前分支的源码，[pkg.go.dev](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2/ecore#E写到文件) 展示已发布版本。

## 从 v1 升级到 v2

GoEfun 遵循 [Go 主版本规则](https://go.dev/doc/modules/major-version)。使用 [v1.6.8](https://pkg.go.dev/github.com/duolabmeng6/goefun@v1.6.8) 的项目可以保持原有依赖。升级时，把项目中所有 GoEfun 导入路径的 `goefun/` 改为 `goefun/v2/`，包括测试文件。

```diff
- "github.com/duolabmeng6/goefun/ecore"
+ "github.com/duolabmeng6/goefun/v2/ecore"
```

运行 `go mod tidy` 和 `go test ./...` 验证升级。v1 和 v2 的同名类型来自不同包，跨包传递结构体时要一并更新相关导入。

## 参与开发

欢迎[提交问题或建议](https://github.com/duolabmeng6/goefun/issues)。报告兼容性问题时，请附上 Go 版本、最小示例、预期输出和实际输出。

在仓库根目录运行 `go test ./etext` 验证文本操作，运行 `bash scripts/check.sh` 检查构建、静态分析、离线测试和文档示例。开发工具链版本见 [`.go-version`](.go-version)。

- [函数文档与测试报告](docs/技术资料/函数文档质量报告.md) · [已知行为](docs/技术资料/已知行为与待修复项.md) · [依赖清单](docs/技术资料/模块依赖关系.md) · [版本与发布](docs/开发规范/版本发布规范.md)
- AI 编程助手可参考[使用指南](.agents/skills/goefun/SKILL.md)和[开发指南](.agents/skills/goefun-development/SKILL.md)。

## 许可证

本项目采用 [MIT 许可证](LICENSE)。
