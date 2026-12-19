#!/usr/bin/env bash
# 在仓库根目录验证库，不调用云服务或外部数据库。
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOFLAGS="-mod=readonly"
go version
bash scripts/plan-release-test.sh
go build ./...
go vet ./...
go mod verify
export GOPROXY=off
go list -deps -f '{{if and (not .Standard) .DepOnly}}{{.ImportPath}}{{end}}' ./etext > "$tmp/deps"
if [[ -s "$tmp/deps" ]]; then
  echo "etext 引入了标准库之外的依赖" >&2
  cat "$tmp/deps" >&2
  exit 1
fi

# 只从已经审查过的本地测试文件中选取用例，避免执行网络或系统集成测试。
text_tests=$(sed -n 's/^func \(Test[^(]*\)(.*/\1/p' ecore/{文本操作,文件操作,写到文件示例,路径操作}_test.go | paste -sd '|' -)
test -n "$text_tests"
go test -count=1 -v ./ecore -run "^(Example.*|TestTextCompatibility|TestNew时钟|$text_tests)$" > "$tmp/core.log" || { cat "$tmp/core.log"; exit 1; }
go test -count=1 -v . ./etext ./internal/cmd/doccheck ./src/gabs ./src/sizedwaitgroup > "$tmp/other.log" || { cat "$tmp/other.log"; exit 1; }
go run ./internal/cmd/doccheck -strict ./etext
for name in TestE写到文件 ExampleE写到文件 TestTextCompatibility ExampleE取十六进制文本 ExampleE取八进制文本 ExampleE十六进制 ExampleE二进制 ExampleE日期时间型_E到友好时间; do
  grep -q "^--- PASS: $name " "$tmp/core.log"
done
grep -q '^--- PASS: TestLegacyText ' "$tmp/other.log"
test "$(grep -c '^--- PASS: Example ' "$tmp/other.log")" -ge 2
grep -hE '^(ok[[:space:]]|--- SKIP:)' "$tmp"/*.log
printf '通过顶层用例数 '
grep -h '^--- PASS:' "$tmp"/*.log | wc -l

sed -n '/^~~~go$/,/^~~~$/p' docs/使用教程/文本处理.md | sed '1d;$d' > "$tmp/example.go"
go run "$tmp/example.go" > "$tmp/out"
printf 'Go\n未找到\n' > "$tmp/want"
diff -u "$tmp/want" "$tmp/out"
sed -n '/^```go$/,/^```$/p' README.MD | sed '1d;$d' > "$tmp/readme.go"
sed -n '/^```text$/,/^```$/p' README.MD | sed '1d;$d' > "$tmp/readme.want"
test -s "$tmp/readme.want"
go run "$tmp/readme.go" > "$tmp/readme.out"
diff -u "$tmp/readme.want" "$tmp/readme.out"

if [[ $(go env GOVERSION) == "go$(cat .go-version)" && $(go env GOOS) == linux && $(go env GOARCH) == amd64 ]]; then
  go run ./internal/cmd/index -out "$tmp"
  diff -u docs/函数手册/函数总索引.md "$tmp/函数手册/函数总索引.md"
  diff -u docs/技术资料/模块依赖关系.md "$tmp/技术资料/模块依赖关系.md"
else
  echo "索引一致性只在 Linux amd64 和 .go-version 指定版本校验"
fi
