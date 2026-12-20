#!/usr/bin/env bash
# 在仓库根目录验证库，不调用云服务或外部数据库。
set -euo pipefail
cd "$(dirname "$0")/.."
# 这两个目录不随 Go 模块下载，不能把实现或测试放进来。
excluded=$(find docs scripts -type f \( -name '*.go' -o -name '*.s' -o -name '*.h' \) -print)
if [[ -n $excluded ]]; then
  printf '发现不会随库分发的源码\n%s\n' "$excluded" >&2
  exit 1
fi
update=false
if [[ $# == 1 && $1 == --update-docs ]]; then
  update=true
elif [[ $# != 0 ]]; then
  echo '用法  bash scripts/check.sh [--update-docs]' >&2
  exit 2
fi
pinned=false
if [[ $(go env GOVERSION) == "go$(cat .go-version)" && $(go env GOOS) == linux && $(go env GOARCH) == amd64 ]]; then
  pinned=true
elif [[ $update == true ]]; then
  echo '请使用 Linux amd64 和 .go-version 指定的 Go 更新文档' >&2
  exit 2
fi
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOFLAGS="-mod=readonly"
go version
bash scripts/plan-release-test.sh
go run ./internal/cmd/coregen -check
go build ./...
go vet ./...
if [[ $pinned == true ]]; then
  CGO_ENABLED=0 GOARCH=386 go vet ./...
fi
go mod verify
export GOPROXY=off
bash scripts/check-core.sh
bash scripts/check-deps.sh
go test -run '^$' -bench '^Benchmark' \
  -cpu=1 -benchtime=1x ./core > "$tmp/bench" || { cat "$tmp/bench" >&2; exit 1; }
test "$(grep -c '^Benchmark' "$tmp/bench")" -eq 223 || { cat "$tmp/bench" >&2; exit 1; }
if [[ $pinned == true ]] && command -v python3 >/dev/null; then
  python3 -B scripts/measure_test.py
fi

# 日常检查重放模糊测试的种子样本，持续探索由开发时单独运行。
go test -count=1 -run '^Fuzz' ./array ./convert ./text ./file ./charset ./jsondata
# 向量可用的机器也要用相同的长文本输入验证纯 Go 路径。
(
  export GOFLAGS="$GOFLAGS -tags=purego"
  go test -count=1 -run '^Test' -coverprofile="$tmp/pure.cover" ./text ./internal/utf8scan
  go run ./internal/cmd/doccheck -strict -v -cover "$tmp/pure.cover" ./text ./internal/utf8scan
)

# 分开收集执行记录，避免示例的调用被当成单元测试证据。
for suite in Test Example; do
  if ! go test -count=1 -timeout=3m -covermode=atomic -coverprofile="$tmp/$suite.cover" \
    -json -run "^$suite" ./... > "$tmp/$suite.json"; then
    cat "$tmp/$suite.json" >&2
    exit 1
  fi
done
go run ./internal/cmd/doccheck -strict -v \
  -tests "$tmp/Test.json" -cover "$tmp/Test.cover" \
  -events "$tmp/Example.json" -example-cover "$tmp/Example.cover" \
  -catalog "$tmp/使用示例索引.md" -knowledge "$tmp/函数知识库.json" ./... | tee "$tmp/report"
go tool cover -func="$tmp/Test.cover" | tail -1

# 保留根包、迁移入口和历史上易与 Go 示例命名冲突的回归检查。
for name in TestE写到文件 TestTextCompatibility TestLegacyText ExampleE写到文件 ExampleE取十六进制文本 ExampleE取八进制文本 ExampleE十六进制 ExampleE二进制 ExampleE日期时间型_E到友好时间; do
  suite=Example
  if [[ $name == Test* ]]; then suite=Test; fi
  grep -q "\"Action\":\"pass\".*\"Test\":\"$name\"" "$tmp/$suite.json" || { echo "缺少通过记录 $name" >&2; exit 1; }
done
test "$(grep -c '"Action":"pass".*"Test":"Example"' "$tmp/Example.json")" -ge 2

sed -n '/^~~~go$/,/^~~~$/p' docs/使用教程/文本处理.md | sed '1d;$d' > "$tmp/example.go"
go run "$tmp/example.go" > "$tmp/out"
printf 'Go\n未找到\n' > "$tmp/want"
diff -u "$tmp/want" "$tmp/out"
sed -n '/^~~~go$/,/^~~~$/p' docs/使用教程/文件读写.md | sed '1d;$d' > "$tmp/file.go"
go run "$tmp/file.go" > "$tmp/file.out"
printf '购物单\n苹果\n橘子\n' > "$tmp/file.want"
diff -u "$tmp/file.want" "$tmp/file.out"
sed -n '/^~~~go$/,/^~~~$/p' docs/使用教程/缓存.md | sed '1d;$d' > "$tmp/cache.go"
go run "$tmp/cache.go" > "$tmp/cache.out"
printf '中文\n' > "$tmp/cache.want"
diff -u "$tmp/cache.want" "$tmp/cache.out"
sed -n '/^```go$/,/^```$/p' README.MD | sed '1d;$d' > "$tmp/readme.go"
sed -n '/^```text$/,/^```$/p' README.MD | sed '1d;$d' > "$tmp/readme.want"
test -s "$tmp/readme.want"
go run "$tmp/readme.go" > "$tmp/readme.out"
diff -u "$tmp/readme.want" "$tmp/readme.out"

if [[ $pinned == true ]]; then
  go run ./internal/cmd/index -out "$tmp"
  mv "$tmp/使用示例索引.md" "$tmp/函数知识库.json" "$tmp/函数手册/"
  report=技术资料/函数文档质量报告.md
  awk '{print} /^<!-- doccheck -->$/ {found=1; exit} END {if (!found) exit 1}' "docs/$report" > "$tmp/$report"
  printf '\n' >> "$tmp/$report"
  cat "$tmp/report" >> "$tmp/$report"
  for file in 函数手册/函数总索引.md 函数手册/使用示例索引.md 函数手册/函数知识库.json 技术资料/模块依赖关系.md "$report"; do
    if [[ $update == true ]]; then
      cp "$tmp/$file" "docs/$file"
    else
      diff -u "docs/$file" "$tmp/$file"
    fi
  done
else
  echo "索引一致性只在 Linux amd64 和 .go-version 指定版本校验"
fi
if command -v "${Z3:-z3}" >/dev/null; then
  bash scripts/check-proofs.sh
else
  echo "当前环境未安装 Z3，形式模型另行运行 bash scripts/check-proofs.sh"
fi
