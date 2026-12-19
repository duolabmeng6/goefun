---
name: goefun-function
description: 新增、修改或审查 GoEfun 函数时，核实中文文档、Go 示例关联、输出与边界测试。
---

1. 读取 docs/开发规范/函数注释规范.md、使用示例规范.md 和单元测试规范.md。对照实际实现、接口签名、历史测试和调用者，列出索引、单位、错误及副作用。
2. 按真实函数名写中文首句。使用可解析的文档链接。不要添加命令对照、首次版本或重复签名。
3. 优先从外部测试包演示真实调用。依赖私有字段或需要替换远程服务时在同包测试中演示，并说明环境限制。函数用 Example函数名，方法用 Example类型名_方法名。使用稳定的 Output 断言。为不同输入、错误或副作用编写独立的 Test。
4. 先隔离文件、进程和网络，再执行 go test -count=1 -v。核对测试名称、输出和跳过项。用 go doc 核实说明，再运行 go run ./internal/cmd/doccheck -strict -v ./包路径 复查示例归属。静态清单不能代替执行记录。
5. 按 AGENTS.md 的工具链要求运行 bash scripts/check.sh --update-docs，按 docs/函数手册/检索说明.md 核查函数知识库中的领域包与核心入口，审阅示例链接、公开签名、依赖与逐包统计。最后运行 bash scripts/check.sh 确认单元测试和示例分别通过。
