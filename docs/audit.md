# 模块审计与实施记录

## v2.0.0 验证范围

下方五阶段记录对应 [v1.6.8](https://github.com/duolabmeng6/goefun/tree/v1.6.8)。v2 将模块路径改为 `github.com/duolabmeng6/goefun/v2`，新增根包文档与示例。除模块路径外，原有 819 条导出声明及方法没有变化。Linux amd64 在 Go 1.20.14、1.26.12、1.27.5 各通过 99 项顶层检查，包含新增的根包示例。README 短信示例实际执行并比对输出。参见[版本与发布](releases.md)。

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

## 第二阶段 · 开发工具链与实现

开发版本由 .go-version 指定为 1.27.5。依据 [Go 发布记录](https://go.dev/doc/devel/release) 选择 1.27、1.26，另测 go.mod 声明的 1.20 最终补丁版本。SDK 均按 go.dev 提供的 SHA-256 校验。保留 go 1.20 指令以兼容下游，旧版本仅用于兼容性测试，生产请用受支持的补丁版本。

- dingding 改用 io.ReadAll，ecore 改用 os.CreateTemp 和 os.WriteFile，src/gabs 改用 os.ReadFile。保留旧权限参数与许可声明。go mod verify 通过。
- encrypt 仍调用 GoFrame v1 的加密与转换 API，ecore 等依赖 v2。缺少完整历史格式样本，暂保留两版。ecache 使用 GORM 的 CGO SQLite 驱动，model/esqlite 使用 glebarez 的纯 Go 驱动，二者在平台和构建要求上有差异。暂保留，避免更换驱动破坏已有数据库工作流。
- go vet 发现时钟和 Windows 测试在开头直接返回。将无限循环演示改为有超时的回调断言，Windows 按平台运行本地输出断言。PowerShell 输入改为启动前写好，消除输入缓冲区读写竞争。
- Go 1.26.12 下 go vet ./ecore ./dingding ./src/gabs 通过。go test -count=1 ./src/gabs 通过 71 项。ecore 的 Example、TestNew时钟、TestLegacyText 通过 23 项。上述选择内 0 失败、0 跳过，未在 Linux 执行 PowerShell。回退时可单独撤销 .go-version 与对应调用替换，保留第一阶段的接口检查。

Go 1.20.14 与 1.27.5 均通过 go build -mod=readonly ./... 和第一阶段测试。扩大检查后修复 edb 不可达返回、七牛配置私有字段无效标签、Gin 无用格式化、HTTP 测试缺代理认证参数、锁构造复制及子协程 Fatalf。全仓 go vet -mod=readonly ./...、src/sizedwaitgroup 测试和原始 API 对比通过。七牛私有字段原本不参与 JSON 解码，本轮未改变其可见性。

## 第三阶段 · 轻量文本入口

Go 1.26.12 执行 go test -count=1 -v ./etext，通过 3 项（含 19 组表格输入与 1 个示例）。ecore 选择 TestLegacyText、TestTextCompatibility、TestE取文本开头、TestE寻找文本、TestE倒找文本及 Example 开头用例，通过 30 项，合计 0 失败、0 跳过。新旧入口的合法输入结果一致。原有 813 条声明没有变化，只增加 etext 六个函数。go list -deps 实测 etext 外部模块为 0，ecore 仍为 11。仅切换文件位置无法减少旧入口的依赖。

旧版左右截取负长度、中间截取超过剩余长度或加法溢出时可能 panic。现分别返回空串、截到末尾，仅改变这些异常输入。负起点按 0、正向 1 起算、倒向 0 起算保持不变。回退时先还原 ecore/文本操作.go 的实现和依赖，再撤下新包与对应测试并重建索引。

## 第四阶段 · 手册与技能

按 [使用技能](../.agents/skills/goefun/SKILL.md) 手工走查需求“截取混排文本中的 Go，缺失时提示”。用 go doc ./etext E寻找文本 确认签名，从 docs/text.md 提取程序执行，输出两行 Go、未找到。Go 1.27.5 下 Example 1 项通过，0 失败、0 跳过。README 原示例把 error 当布尔值，已改为判断非空并编译通过，未请求公网。开发技能的入口见 [SKILL.md](../.agents/skills/goefun-development/SKILL.md)。

参考 Go 官方模块布局和代码评审指南。另下载审阅了 [ECC golang-patterns](https://github.com/affaan-m/everything-claude-code/blob/f3b439f4c137b8eaca6c733514e3b00314cdb05e/skills/golang-patterns/SKILL.md)（同提交根目录为 MIT 许可）。其通用示例包含全仓测试、go mod tidy 和批量格式化，本仓库有真实外部服务用例，故未执行其命令或安装第三方技能。仓内两份技能为本项目编写，未验证外部客户端自动发现。

Go 1.27 对类型别名的显示与 1.26 有差异，文档统一采用 Linux amd64、Go 1.27.5。两次生成后两份索引 SHA-256 一致。回退时可还原 README 和文档、移除本轮新增的技能目录，不影响 Go API。

## 第五阶段 · 验收与后续

在仓库根目录运行 `bash scripts/check.sh`。先用只读模式构建所有包、执行全仓 go vet 与 go mod verify，再关闭模块代理运行选定的本地测试。验证轻量依赖边界、手册程序输出及 README 示例编译。指定开发版本另在临时目录生成索引并与仓库比较。CI 见 [.github/workflows/check.yml](../.github/workflows/check.yml)。

| Linux amd64 | 构建、vet、模块校验 | 顶层测试与示例 | 索引比较 |
|---|---|---|---|
| Go 1.20.14 | 通过 | 98 通过，0 失败，0 跳过 | 不适用 |
| Go 1.26.12 | 通过 | 98 通过，0 失败，0 跳过 | 不适用 |
| Go 1.27.5 | 通过 | 98 通过，0 失败，0 跳过 | 通过 |

统计为 ecore 52、etext 3、src/gabs 39、src/sizedwaitgroup 4。若连同 gabs 子测试一起计数，共 130 项。Go 1.27.5 执行 `go test -cover -count=1 ./etext` 的语句覆盖率为 100%，范围仅为 etext。Go 1.26.12 在沙箱中提示模块元数据缓存只读，检查正常完成。复验时可使用可写的 GOCACHE 和 GOMODCACHE。

Windows 和 macOS 仅使用 Go 1.27.5 对 etext 执行 GOARCH=amd64、CGO_ENABLED=0 的 go test -c 交叉编译，均成功。[v1.6.8 原生 CI](https://github.com/duolabmeng6/goefun/actions/runs/50491913161) 后续已通过。未执行真实云服务、数据库、公网、进程或有文件副作用的集成用例。需指定独立测试资源、核对目标地址和文件路径，并按包与测试名称显式运行，例如仅在配置 PowerShell 的 Windows 上执行 `go test -count=1 ./ecore -run '^TestE运行_win$'`。默认测试不发送消息或使用真实凭据。

v1.6.8 共 40 个库包、819 条直接导出声明及方法，另有一个内部索引命令。回退自动验证可单独撤销工作流和脚本，无需改变库。

下一批建议按以下顺序推进，优先级基于仓内依赖和迁移风险，缺少仓外调用统计。

1. 从文件操作提取本地实现，隔离云存储 SDK，先补临时目录往返测试。
2. 对照 ecore、etool 与 ehttp 的网络工具，保留各自的错误语义后再共享实现。
3. 为双 SQLite 驱动和 GoFrame 依赖建立历史数据样本，再评估合并。追踪 src/chardet 的授权，补充原版易语言命令的对照证据。
