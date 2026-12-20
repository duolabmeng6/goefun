#!/usr/bin/env bash
# 从独立应用验证 PostgreSQL 后端。驱动只装入临时模块，数据库仅监听随机回环端口。
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
id=
cleanup_postgres() {
  if [[ -n $id ]]; then docker rm -f "$id" >/dev/null; fi
  rm -rf -- "$tmp"
}
trap cleanup_postgres EXIT
cp testdata/postgres/*.go "$tmp/"
cd "$tmp"
export GOWORK=off
go mod init example.org/goefun-postgres-client
go mod edit -go=1.21 -require=github.com/duolabmeng6/goefun/v3@v3.0.0 \
  "-replace=github.com/duolabmeng6/goefun/v3=$root" -require=github.com/lib/pq@v1.12.3
go mod download github.com/lib/pq
export POSTGRES_PASSWORD
POSTGRES_PASSWORD=$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')
id=$(docker run -d --rm --tmpfs /var/lib/postgresql/data:rw -p 127.0.0.1::5432 \
  -e POSTGRES_USER=goefun -e POSTGRES_DB=goefun_ci -e POSTGRES_PASSWORD postgres:16-alpine)
docker exec "$id" sh -ec '
 for i in $(seq 1 60); do
   if pg_isready -q -h 127.0.0.1 -U goefun -d goefun_ci; then postgres --version; exit 0; fi
   sleep 1
 done
 exit 1'
export GOEFUN_TEST_POSTGRES
GOEFUN_TEST_POSTGRES=$(docker port "$id" 5432/tcp)
GOPROXY=off go test -mod=readonly -count=1 -timeout=90s -v .

# 用同一个独立模块执行教程中的完整示例。
mkdir demo
sed -n '/^```go$/,/^```$/p' "$root/docs/使用教程/缓存.md" | sed '1d;$d' > demo/main.go
export GOEFUN_POSTGRES_DSN="postgres://goefun:$POSTGRES_PASSWORD@$GOEFUN_TEST_POSTGRES/goefun_ci?sslmode=disable&connect_timeout=5"
GOPROXY=off go run -mod=readonly ./demo > output
printf '已发货\n' > expected
diff -u expected output
echo 'PostgreSQL 教程示例通过'
