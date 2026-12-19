# 模块审计与实施记录

## 第一阶段 · 基线

Linux amd64，提交 c0d5a2d，Go 1.26.12。原 39 个库包构建成功，默认测试被 5 个示例名称错误阻断。修正 4 个函数示例和 1 个方法示例并补上时间输出断言。运行 `go test -count=1 -v ./ecore -run '^(Example|TestLegacyText)'`，22 项通过，0 失败，0 跳过。其余测试未计入。回退可单独还原这两份示例文件及新增调用方测试，原有 vet 错误会重现。

[API 清单](API.md)记录改造前 813 条直接导出声明及方法，新增接口随代码更新。[生产依赖表](dependencies.md)给出每包测试文件数、仓内调用者、直接与传递模块。用 Go 编译器导出数据生成，限当前平台构建，未展开嵌入方法、常量值或仓外调用方。最近三次非合并提交集中补充注释，不能按文件修改次数推断接口变化。

## 取舍与测试范围

| 包 | 用途与决定 | 验证方式或风险 |
|---|---|---|
| ecore | 保留易语言兼容入口，先抽离纯文本实现 | 文本和明确列出的示例可离线运行。系统命令、环境、文件删除和写入另在隔离目录验证 |
| etool | 保留集合、标识符，网络工具与 ecore 对比后再合并实现 | 对照默认值和错误返回 |
| efile | 保留文件存储接口，将本地与 OSS、七牛实现列为下批拆分对象 | 临时目录与云账号分别测试 |
| ehttp、webContentParser | 保留 HTTP 和正文解析扩展 | 优先本地 HTTP 测试服务，公网请求另测 |
| ecache、edb、model/esqlite | 保留缓存、数据库与 SQLite 封装 | Redis、MySQL 需独立测试实例，SQLite 使用临时库 |
| egin、egin/Middleware、egin/errorx、egin/jsonconv、egin/jwt、egin/logger | 保留 Gin 适配、请求中间件、错误、序列化、令牌与日志边界 | 服务监听、配置与测试密钥需隔离 |
| elog、ejs、encrypt | 保留日志、脚本与加密兼容接口 | 日志落盘、脚本输入、历史格式各自验证 |
| dingding、model/eDingtalkBot、etranslation、model/etts | 作为机器人、翻译、语音服务扩展，两个钉钉入口分别审查协议 | 仅显式选择测试账号后联调，避免真实推送 |
| model/eThreadPool、model/idgenerator | 保留并发与 ID 工具 | 补并发竞争、时钟边界检查 |
| model/ebarcode、model/qrcodeTool | 保留条形码与二维码扩展 | 输出到临时目录并回读 |
| model/egzip、model/ezlib、model/ezip | 压缩格式各异，保留各自入口 | 内存往返和临时目录解包分开验证 |
| model/eini、model/ejson、model/eval、model/useragentparser | 保留配置、JSON、表达式与 UA 解析 | 固定样本，避免读取真实配置 |
| src/cable、src/rwmutex、src/sizedwaitgroup | 保留事件和同步工具，替换前核对上游差异 | 文件头或 LICENSE 分别指向 jahnestacado/cable、GoFrame、Rémy Mathieu，均标注 MIT |
| src/gabs、src/cookiejar | 保留动态 JSON 与 Cookie 实现 | Jeffail/gabs 的 MIT 声明及 Go Authors 的 BSD 条款须保留，已有本地调整 |
| src/chardet | 暂保留编码检测 | 仓内 README 未能确认完整来源和授权，后续追溯原始提交，未经核实不单独分发 |

本轮无公开接口列入删除清单。候选淘汰项仅为过时的内部调用。仓内无人调用的包也可能有外部使用者。
