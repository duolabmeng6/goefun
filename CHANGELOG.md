# 版本记录

## v2.1.0-dev

主分支沿用 `github.com/duolabmeng6/goefun/v2`，统一入口为 `core`。**本次重组不兼容 v2.0.1 的包布局**，请按[迁移指南](docs/使用教程/从旧版迁移到新版核心库.md)调整导入。开发标记不创建正式标签。

- 主模块要求 Go 1.27.5 或更高版本。更新 SSH、SFTP、网络和文本依赖，详见[依赖检查](docs/技术资料/依赖安全与Go版本.md)。
- 新增[文件读写命令](docs/使用教程/文件读写.md)，支持内存文件、读写位置、区域锁、格式数据和独立的加密文件格式。
- 按领域拆分基础命令及第三方扩展，详见[迁移指南](docs/使用教程/从旧版迁移到新版核心库.md)与[翻译接口对照](docs/使用教程/翻译服务迁移对照.md)。
- 优化文本查找、计数、逐行读取和数组抽样。提供[实测记录](docs/技术资料/核心性能与代码量.md)、[回归用例](docs/技术资料/历史缺陷与属性回归.md)与可复验的数学模型。
- 提供[函数知识库](docs/函数手册/检索说明.md)，按包路径与接收者定位签名、实现及可运行的 Go 示例。
- 修复缓存、数据库、日志、HTTP 及 SSH 的一批边界问题。部署前请查看[依赖安全与 Go 版本](docs/技术资料/依赖安全与Go版本.md)。

## v2.0.1

### 中文函数文档与可运行示例

现在可以在 Go 文档里直接查看 707 个公开函数和方法的用法。试试 [E写到文件](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2@v2.0.1/ecore#example-E写到文件)，了解如何创建目录、覆盖旧文件并读回中文内容。

- 全仓补齐中文注释，说明参数、返回值、边界条件和副作用。
- [使用示例索引](https://github.com/duolabmeng6/goefun/blob/v2.0.1/docs/函数手册/使用示例索引.md)按包和场景列出 739 个示例，标明哪些需要在仓库内运行。
- 729 个顶层单元测试和 739 个示例分别执行，持续集成检查文档关联和实际输出。

从 v2.0.0 升级无需修改导入路径或调用代码。最低 Go 版本仍为 1.20。

```sh
go get github.com/duolabmeng6/goefun/v2@v2.0.1
```

[Go 文档](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2@v2.0.1) · [验证范围](https://github.com/duolabmeng6/goefun/blob/v2.0.1/docs/技术资料/函数文档质量报告.md) · [与 v2.0.0 比较](https://github.com/duolabmeng6/goefun/compare/v2.0.0...v2.0.1)

## v2.0.0

### 升级到 GoEfun v2

Go 模块路径变更为 `github.com/duolabmeng6/goefun/v2`。将原有导入路径中的 `goefun/` 替换为 `goefun/v2/`，再运行 `go mod tidy` 和项目测试。使用 v1 的项目可继续固定在 `v1.6.8`。

```sh
go get github.com/duolabmeng6/goefun/v2/ecore@v2.0.0
```

- 提供中文快速开始、取件短信示例和按任务分类的 Go 文档。
- 在模块首页加入包说明和可运行的查找截取示例。原有中文函数名称和参数保持不变。
- 开发工具链使用 Go 1.27.5，最低 Go 版本为 1.20。
- 发布前检查 Linux 下的构建、静态分析和离线用例，以及 Windows、macOS 上的文本测试。

[Go 文档](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2@v2.0.0) · [中文函数索引](https://github.com/duolabmeng6/goefun/blob/v2.0.0/docs/API.md) · [与 v1.6.8 比较](https://github.com/duolabmeng6/goefun/compare/v1.6.8...v2.0.0)

## v1.6.8

新增仅依赖标准库的 `etext` 包、中文文本手册和 AI 编程指南。保留 `ecore` 的六个同名入口，并处理截取长度越界。

[历史标签](https://github.com/duolabmeng6/goefun/tags) · [v1 文档](https://pkg.go.dev/github.com/duolabmeng6/goefun@v1.6.8)
