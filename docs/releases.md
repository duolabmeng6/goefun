# GoEfun 版本与发布

[CHANGELOG.md](../CHANGELOG.md) 中第一个二级标题决定下一次稳定发布的版本号，标题下的正文会成为 GitHub Release 的说明。开发工具链版本由 [`.go-version`](../.go-version) 指定，最低 Go 版本由 [`go.mod`](../go.mod) 指定。

## 选择版本

以下各行均以 `v2.0.0` 为起点。每次只递增一位，低位清零。

| 变更 | 下个版本 | 用户操作 |
| --- | --- | --- |
| 调整 README、测试或 CI，尚不准备发版 | 不改版本标题 | 无 |
| 修复错误，保持已约定的 API 和行为 | `v2.0.1` | 更新 v2 依赖 |
| 增加兼容的函数或子包 | `v2.1.0` | 按需更新 v2 依赖 |
| 删除接口、修改签名或引入不兼容行为 | `v3.0.0` | 先讨论迁移方案，改用 `/v3` 并核对类型 |

旧标签保留原内容。任何已经发布的版本都不移动标签或覆盖源码。其他项目可以继续使用 v1，或按 [v2 迁移步骤](../README.MD#从-v1-升级到-v2) 升级。

## 发一个版本

1. 在 `CHANGELOG.md` 开头新增二级标题，例如 `## v2.0.1`。标题只放版本号。下方说明用户可见的变化、兼容性和升级方式，保留历史记录。
2. 在完整 Git 仓库运行下列命令。发布计划只读检查标签，输出 `publish` 表示下次推送将发版，`skip` 表示普通提交，`verify` 表示当前提交已有该标签。预览不会创建标签。
3. 将审核过的改动推到 `master`。无需手工打标签。

```sh
git fetch --tags origin
bash scripts/plan-release.sh
bash scripts/check.sh
```

[Go checks](../.github/workflows/check.yml) 在 Linux 检查三个 Go 版本，并在 Windows、macOS 运行文本测试。所有检查成功后，只有本仓库的 `master` 推送可调用[发布工作流](../.github/workflows/auto_tag.yml)。发布任务使用 GitHub 自带的令牌，写权限只授予该任务。它会核对主分支提交、创建标签和正式 Release，再验证标签目标并请求 Go 官方模块代理收录。

## 验证与故障处理

以 `v2.0.0` 为例，在项目外的临时目录检查公开版本。发布后 [Go 代理](https://proxy.golang.org/github.com/duolabmeng6/goefun/v2/@latest) 与 [pkg.go.dev](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2) 的缓存可能分时更新，可先打开[指定版本文档](https://pkg.go.dev/github.com/duolabmeng6/goefun/v2@v2.0.0)。

```sh
go list -m github.com/duolabmeng6/goefun/v2@v2.0.0
go list -m github.com/duolabmeng6/goefun/v2@latest
```

- 检查失败时，先修复失败项。若主分支在等待期间有新提交，使用最新一次通过检查的提交发布。
- 已发布但索引请求失败时，在 [GitHub Actions](https://github.com/duolabmeng6/goefun/actions/workflows/check.yml) 重跑该提交的失败任务。已有标签和 Release 会被复核，不会重新打标签。
- 版本回退、跳号、缺少说明、主版本与模块路径不符或历史标签不在当前提交历史中，均会阻止发布。先核对远端标签及发布记录，保留原标签，修正后再提交。
