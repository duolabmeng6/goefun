#!/usr/bin/env bash
# 独立磁盘模块要求 Go 1.25，根模块的 go test ./... 不会遍历它。
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOWORK=off GOFLAGS=-mod=readonly
mode=${1:-}
if [[ $# -gt 1 || ( -n "$mode" && "$mode" != --update-docs ) ]]; then
  echo '用法  bash scripts/check-fsdisk.sh [--update-docs]' >&2
  exit 2
fi
pinned=false
if [[ $(go env GOVERSION) == "go$(cat .go-version)" && $(go env GOOS)/$(go env GOARCH) == linux/amd64 ]]; then
  pinned=true
elif [[ -n "$mode" ]]; then
  echo '请在 Linux amd64 下使用仓库指定版本的 Go 更新手册' >&2
  exit 2
fi

go build -o "$tmp/doccheck" ./internal/cmd/doccheck
cd v3/storage/fsdisk
go mod tidy -diff
go mod verify
go vet ./...
# 只检查实际编译的依赖，上游自己的测试会在 go.sum 中记录额外驱动。
go list -deps -test -f '{{if .Module}}{{.Module.Path}}{{end}}' ./... | sort -u > "$tmp/modules"
if grep -Ev '^(github\.com/duolabmeng6/(go-filesystem|goefun/v3(/storage/fsdisk)?)|golang\.org/x/sys)$' "$tmp/modules"; then
  echo '磁盘扩展引入了额外的模块，请检查是否误引云服务驱动' >&2
  exit 1
fi

# 主库已回到 /v2。扩展锁定新版主库前，用临时工作区同时验证两边的源码。
(unset GOWORK && cd "$tmp" && go work init "$root" "$root/v3/storage/fsdisk" &&
  go work edit -replace="github.com/duolabmeng6/goefun/v3=$root")
GOWORK="$tmp/go.work" go list -deps -test ./... > /dev/null
export GOPROXY=off
for suite in Test Example; do
  if ! go test -count=1 -timeout=2m -covermode=atomic -coverprofile="$tmp/$suite.cover" \
      -json -run "^$suite" ./... > "$tmp/$suite.json"; then
    cat "$tmp/$suite.json" >&2
    exit 1
  fi
done
"$tmp/doccheck" -strict -v -tests "$tmp/Test.json" -cover "$tmp/Test.cover" \
  -events "$tmp/Example.json" -example-cover "$tmp/Example.cover" \
  -catalog "$tmp/examples.md" -knowledge "$tmp/knowledge.json" ./... | tee "$tmp/report"

# 教程以本地临时目录演示中文注册、列举和读取。
sed -n '/^~~~go$/,/^~~~$/p' "$root/docs/使用教程/文件系统扩展.md" | sed '1d;$d' > "$tmp/demo.go"
go run "$tmp/demo.go" > "$tmp/out"
printf '笔记/标题.txt 海边日记\n' > "$tmp/want"
diff -u "$tmp/want" "$tmp/out"

GOWORK="$tmp/go.work" go test -count=1 ./...

if [[ "$pinned" == true ]]; then
  # doccheck 以模块目录为起点，将链接与检索路径换算成仓库相对路径。
  sed -e 's|"领域包":"\."|"领域包":"storage/fsdisk"|g' \
      -e 's|"源码":"|"源码":"v3/storage/fsdisk/|g' "$tmp/knowledge.json" > "$tmp/文件系统扩展知识库.json"
  {
    echo '# 文件系统扩展示例'
    echo
    echo '见[文件与对象存储](../使用教程/文件与对象存储.md)及[函数知识库](文件系统扩展知识库.json)。进入 [v3/storage/fsdisk](../../v3/storage/fsdisk/) 执行 `go test -count=1 -v -run "^Example"`。本页由 [检查脚本](../../scripts/check-fsdisk.sh) 生成。'
    echo
    sed 's/^| \. |/| storage\/fsdisk |/' "$tmp/report"
    echo
    sed -n '/^| 示例源码/,$p' "$tmp/examples.md" | sed 's#](\.\./\.\./#](../../v3/storage/fsdisk/#g'
  } > "$tmp/文件系统扩展示例.md"
  for file in 文件系统扩展知识库.json 文件系统扩展示例.md; do
    if [[ -n "$mode" ]]; then
      cp "$tmp/$file" "$root/docs/函数手册/$file"
    else
      diff -u "$root/docs/函数手册/$file" "$tmp/$file"
    fi
  done
fi
