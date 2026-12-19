# 版本记录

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
