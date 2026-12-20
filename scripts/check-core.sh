#!/usr/bin/env bash
# 从外部项目验证普通导入、点导入和领域包。清空缓存范围仅限本次临时目录。
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOWORK=off GOPROXY=off GOMODCACHE="$tmp/empty" GOFLAGS="-mod=readonly"
go build ./core
go build ./voice ./voice/glm ./voice/mimo ./voice/qwen ./voice/minimax ./voice/cosyvoice
go build ./cache ./internal/sqlcache ./cache/memory ./cache/file ./cache/postgres ./queue ./keyvalue ./digest ./storage ./storage/local ./translate ./translate/system ./translate/openai ./jsondata ./cookiejar
# 同时验证扩展的测试代码不依赖外部模块。
go test -run '^$' ./value ./encrypt ./zipfile ./dotenv ./identifier ./snowflake \
  ./translate/aliyun ./translate/tencent ./translate/volcengine
# Go 1.24 起可以直接使用标准库的口令派生函数。
if [[ " $(go list -f '{{join context.ReleaseTags " "}}' runtime) " == *" go1.24 "* ]]; then
  go test -run '^$' ./file/secure
fi
go list -deps -f '{{if and (not .Standard) (not .Module.Main)}}{{.ImportPath}}{{end}}' ./core > "$tmp/deps"
if [[ -s "$tmp/deps" ]]; then
  echo "核心支持库引入了第三方依赖" >&2
  cat "$tmp/deps" >&2
  exit 1
fi
mkdir "$tmp/client"
cp testdata/coreclient/*.go "$tmp/client"
cd "$tmp/client"
go mod init example.org/goefun-client
go mod edit -go=1.20 -require=github.com/duolabmeng6/goefun/v2@v2.0.0 \
  "-replace=github.com/duolabmeng6/goefun/v2=$root"
go run . > "$tmp/out"
printf '杭州 29 4\n' > "$tmp/want"
diff -u "$tmp/want" "$tmp/out"
test ! -s go.sum

# 同一个外部模块再验证目录注册和嵌套文件读写。
sed -n '/^~~~go$/,/^~~~$/p' "$root/docs/使用教程/文件与对象存储.md" | sed '1d;$d' > "$tmp/client/storage.go"
go run storage.go > "$tmp/storage.out"
printf '海边日记\n' > "$tmp/storage.want"
diff -u "$tmp/storage.want" "$tmp/storage.out"
test ! -s go.sum

# 只识别语言与注册本机翻译，无需云服务依赖。
sed -n '/^~~~go$/,/^~~~$/p' "$root/docs/使用教程/翻译.md" | sed '1d;$d' > "$tmp/client/translate.go"
go run translate.go > "$tmp/translate.out"
printf 'zh_CN\n[本机]\ntrue\n' > "$tmp/translate.want"
diff -u "$tmp/translate.want" "$tmp/translate.out"
test ! -s go.sum

# 用独立模块执行缓存教程，连 go mod tidy 扫描的依赖测试也不应需要数据库驱动。
mkdir "$tmp/localcache"
cd "$tmp/localcache"
go mod init example.org/goefun-local-cache
go mod edit -go=1.20 -require=github.com/duolabmeng6/goefun/v2@v2.0.0 \
  "-replace=github.com/duolabmeng6/goefun/v2=$root"
sed -n '/^~~~go$/,/^~~~$/p' "$root/docs/使用教程/缓存.md" | sed '1d;$d' > cache.go
go mod tidy
go run cache.go > "$tmp/cache.out"
printf '英文\nfalse\n中文\n' > "$tmp/cache.want"
diff -u "$tmp/cache.want" "$tmp/cache.out"
test ! -s go.sum

# 在空模块缓存中核对语音角色切换，不需要任何厂商驱动或账号。
mkdir "$tmp/voice"
cd "$tmp/voice"
go mod init example.org/goefun-voice
go mod edit -go=1.20 -require=github.com/duolabmeng6/goefun/v2@v2.0.0 \
  "-replace=github.com/duolabmeng6/goefun/v2=$root"
sed -n '/^~~~go$/,/^~~~$/p' "$root/docs/使用教程/语音合成.md" | sed '1d;$d' > main.go
go mod tidy
go run . > "$tmp/voice.out"
printf '欢迎回来。 [2 0] 旁白\n' > "$tmp/voice.want"
diff -u "$tmp/voice.want" "$tmp/voice.out"
test ! -s go.sum
