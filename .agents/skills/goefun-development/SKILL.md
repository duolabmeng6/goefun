---
name: goefun-development
description: 维护 GoEfun、升级 Go、拆分支持库或审查兼容性时使用，覆盖公开接口、依赖边界、回归测试和文档。
---

先读 docs/项目现状.md 和 docs/技术资料/函数文档质量报告.md。历史背景见 docs/实施方案/0001-GoEfun现代化改造.md 和 docs/技术资料/代码审计报告.md。以 docs/函数手册/函数总索引.md 和外部调用者测试为现有接口依据。查阅 [Go 模块布局](https://go.dev/doc/modules/layout) 与 [Go 代码评审建议](https://go.dev/wiki/CodeReviewComments)。

- 在重构前用表驱动测试固定中文命令、签名、返回值、索引、空输入和异常边界。同一主版本内保留包路径、方法集和点导入用法。v3 仓库内的 GoEfun 导入应包含 /v3/。破坏性改动先讨论。
- 把纯逻辑放低层，由 core 转调。text 只用标准库，不引入 SDK、文件或网络初始化。外部服务使用显式配置，测试用本地替身。
- 保持 go.mod 最低版本可编译。格式化本次改动，分别验证受影响包和兼容入口。不要无选择地运行会联网或修改文件的集成用例。
- 在 Linux amd64 用 .go-version 指定的 Go 执行 bash scripts/check.sh --update-docs。逐行审查函数知识库、函数总索引、使用示例索引、模块依赖关系和函数文档质量报告。运行 bash scripts/check.sh，记录实际通过、失败和未覆盖项。
