# GoEfun 协作约定

- 先读 [项目现状](docs/项目现状.md)、[决策索引](docs/决策记录/决策索引.md)和相关实施方案。以实际代码和测试核对历史记录。
- 保留中文命令、参数、位置规则、公开类型和 /v2 包路径。破坏性改动、删除接口、重大架构调整先讨论。etext 只依赖标准库。
- 编写函数时按[函数注释](docs/开发规范/函数注释规范.md)、[示例](docs/开发规范/使用示例规范.md)和[单元测试](docs/开发规范/单元测试规范.md)执行。核对边界与错误，避免使用真实账号、外部数据或用户文件。
- 在仓库根目录执行 `bash scripts/check.sh`。在 Linux amd64 使用 .go-version 指定版本执行 `bash scripts/check.sh --update-docs` 更新[接口索引](docs/函数手册/函数总索引.md)、[依赖清单](docs/技术资料/模块依赖关系.md)、[示例索引](docs/函数手册/使用示例索引.md)和[质量报告](docs/技术资料/函数文档质量报告.md)。审阅差异并复验。
- docs 中使用中文目录和文档名。需求、结论、方案和验证分别记录，入口见[文档导航](docs/文档导航.md)。按阶段提交，发布遵循[版本发布规范](docs/开发规范/版本发布规范.md)。
- [函数维护技能](.agents/skills/goefun-function/SKILL.md)和[项目记录技能](.agents/skills/project-memory/SKILL.md)提供具体步骤。
