# GoEfun 易函数

[![GoEfun 最新版本](https://img.shields.io/github/v/release/duolabmeng6/goefun?label=GoEfun&color=007d9c)](https://github.com/duolabmeng6/goefun/releases/latest)
[![最低 Go 版本](https://img.shields.io/github/go-mod/go-version/duolabmeng6/goefun)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/duolabmeng6/goefun/v2.svg)](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2)
[![Go checks](https://github.com/duolabmeng6/goefun/actions/workflows/check.yml/badge.svg?branch=master)](https://github.com/duolabmeng6/goefun/actions/workflows/check.yml)
[![MIT License](https://img.shields.io/github/license/duolabmeng6/goefun)](LICENSE)

**用熟悉的易语言命令写 Go。** 从短信里提取取件码，逐行整理一份清单，或把旧程序里的文本处理逻辑迁到 Go。GoEfun 提供中文函数名、可运行的例子和按任务组织的包。命令开头的 `E` 让中文标识符符合 Go 的导出规则。

[快速开始](#快速开始) · [文档导航](docs/文档导航.md) · [中文函数索引](docs/函数手册/函数总索引.md) · [可运行示例](docs/函数手册/使用示例索引.md) · [易语言迁移手册](docs/使用教程/文本处理.md) · [v2 Go 包文档](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2#section-directories) · [版本记录](CHANGELOG.md)

## 快速开始

| 版本 | 安装命令 | 文档 |
| --- | --- | --- |
| 稳定版 [v2.0.1](https://github.com/duolabmeng6/goefun/releases/tag/v2.0.1) | `go get github.com/duolabmeng6/goefun/v2/ecore@v2.0.1` | [v2 手册](https://github.com/duolabmeng6/goefun/blob/v2.0.1/README.MD) · [Go Reference](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2@v2.0.1/ecore) |
| 开发版 v2.1.0-dev | `go get github.com/duolabmeng6/goefun/v2/core@master` | [开发版函数索引](docs/函数手册/函数总索引.md) · [迁移指南](docs/使用教程/从旧版迁移到新版核心库.md) |

**下面的程序使用主分支的 `/v2/core`。** `core` 只依赖 Go 标准库和仓内的基础包。也可以直接导入 `text`、`file`、`datetime` 等领域包。第三方服务按需导入，见[模块划分](docs/项目介绍/模块划分.md)。

安装 [Go](https://go.dev/dl/) 1.27.5 或更高版本。在空目录中初始化示例项目并安装核心包。

```sh
go mod init example.com/goefun-demo
go get github.com/duolabmeng6/goefun/v2/core@master
```

把下面的代码保存为 `main.go`。试着从一条取件短信中提取门店和取件码。

```go
package main

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/core"
)

func main() {
	短信 := "【青禾书店】您的取件码为 0386，请于今日领取。"
	门店 := core.E文本取出中间文本(短信, "【", "】")
	取件码 := core.E文本取出中间文本(短信, "取件码为 ", "，")
	fmt.Printf("%s · 取件码 %s\n", 门店, 取件码)
}
```

运行 `go run .`，输出如下。

```text
青禾书店 · 取件码 0386
```

想去掉调用处的 `core.` 前缀，可以把导入改为 `. "github.com/duolabmeng6/goefun/v2/core"`，然后直接写 `E文本取出中间文本(短信, "【", "】")`。一个文件里只点导入一个中文命令包，避免重名。

## 按任务查文档

| 想做什么 | Go 包 | 常用入口 |
| --- | --- | --- |
| 查找和截取中英文混排文本 | [text](text/) | `E取文本长度`、`E取文本左边`、`E寻找文本` |
| 处理日期、读写本地文件 | [core](core/) | `E取现行时间`、`E写到文件` |
| 汉字转拼音、提取首字母 | [pinyin](pinyin/) | `E取拼音`、`E取首拼` |
| 在 UTF-8 与 GBK 之间转换 | [encoding](encoding/) | `E文本编码转换`、`E编码_gbk到utf8` |
| [逐行读取、定位、插入与删除](docs/使用教程/文件读写.md) | [file](file/) | `E打开文件`、`E读入一行`、`E插入文本` |
| 发送 HTTP 请求，读取响应状态 | [httpclient](httpclient/) | `NewHttp`、`Get`、`E取状态码` |
| 操作键值表和队列 | [keyvalue](keyvalue/)、[queue](queue/) | `New存取键值表`、`New存取队列` |
| 解析 JSON、YAML 和 TOML | [jsondoc](jsondoc/) | `NewEJson`、`E加载`、`E取值` |
| 压缩和解压文件 | [zipfile](zipfile/) | `Zip压缩到文件`、`Zip解压从文件` |
| 读写 SQLite 数据库 | [database/sqlite](database/sqlite/) | `NewESqlite`、`E打开数据库`、`E执行查询SQL` |

> **文本位置怎么数？** `E寻找文本` 从 1 开始计数，`E取文本中间` 从 0 开始计数。查找成功后先减 1 再截取。详见[查找与截取示例](docs/使用教程/文本处理.md)。

## 运行一个示例

想知道写入已存在的文件会发生什么？打开 [`E写到文件` 的示例和测试](core/写到文件示例_test.go)，或在克隆后的仓库根目录运行以下命令。

```sh
go doc ./core E写到文件
go test -count=1 -v ./core -run '^(Example|Test)E写到文件$'
```

示例把“你好，GoEfun！”写入临时文件，再读回比对。测试还会核对创建父目录、覆盖旧内容、写入空文件和写入失败。运行后应能看到 `ExampleE写到文件` 和 `TestE写到文件` 各自的 `PASS` 记录。

在[使用示例索引](docs/函数手册/使用示例索引.md)里按包和场景查找其他用法。索引链接到当前分支的源码，[pkg.go.dev](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2) 展示已发布的 v2。

## 版本迁移

新版按职责组织包。常用中文命令集中在 `core`，文件读写覆盖 [25 条易语言风格的命令](docs/使用教程/文件读写.md)。[缓存管理器](docs/使用教程/缓存.md)支持默认后端和按名选择。[语音合成](docs/使用教程/语音合成.md)可为不同角色选择智谱 GLM、小米 MiMo、通义 Qwen、MiniMax 或 CosyVoice，支持保存音频和流式输出。

[文件系统扩展](docs/使用教程/文件系统扩展.md)将 go-filesystem 的本地、WebDAV、S3 和 OSS 磁盘接入同一套中文文件命令。扩展单独安装，普通本地文件可直接使用 `storage/local`。

- [从旧版迁移到新版核心库](docs/使用教程/从旧版迁移到新版核心库.md)列出原包、新导入路径、移出核心的 11 个函数，以及日期、文本和文件操作的差异。
- [翻译服务迁移对照](docs/使用教程/翻译服务迁移对照.md)逐项列出 14 个构造函数和 3 个类型。
- 主分支与 v2.0.1 共用 `/v2`，包布局不兼容。`@master` 会解析为对应提交的伪版本。详见[安装与升级](docs/使用教程/安装与升级.md)。

## 给开发者与 AI 的检索入口

在[函数知识库](docs/函数手册/函数知识库.json)中搜索中文命令，可以找到声明、接收者、所属领域包、核心别名与通过测试的示例。按[检索说明](docs/函数手册/检索说明.md)筛选结果，再用 `go doc` 确认边界与错误处理。

- [基础函数性能实测](docs/技术资料/基础函数性能.md)对照数组抽样、文本处理和文件读写等 223 个场景，列出默认与纯 Go 构建的耗时和分配变化。可按[函数与输入规模](docs/技术资料/基准实测/基础函数分项.md)查找单项结果，或查看[1,024 条订单的处理耗时](docs/技术资料/基础函数性能.md#处理-1024-条订单)。
- [历史缺陷回归](docs/技术资料/历史缺陷与属性回归.md)和[不变量与反例](docs/技术资料/不变量与反例.md)记录边界行为与测试依据。
- 生产环境接入 SSH、SFTP 等扩展前，请先核对[依赖安全与 Go 版本](docs/技术资料/依赖安全与Go版本.md)。

## 参与开发

欢迎[提交问题或建议](https://github.com/duolabmeng6/goefun/issues)。报告兼容性问题时，请附上 Go 版本、最小示例、预期输出和实际输出。

在仓库根目录运行 `go test ./text` 验证文本操作，运行 `bash scripts/check.sh` 检查构建、静态分析、离线测试和文档示例。开发工具链版本见 [`.go-version`](.go-version)。

- [函数文档与测试报告](docs/技术资料/函数文档质量报告.md) · [已知行为](docs/技术资料/已知行为与待修复项.md) · [依赖清单](docs/技术资料/模块依赖关系.md) · [版本与发布](docs/开发规范/版本发布规范.md)
- AI 编程助手可参考[使用指南](.agents/skills/goefun/SKILL.md)和[开发指南](.agents/skills/goefun-development/SKILL.md)。

## 许可证

仓库提供 [MIT 许可证](LICENSE)。内嵌代码的来源、原有许可与尚待核实的字符集检测代码见[内嵌源码与许可](docs/技术资料/内嵌源码与许可.md)。
