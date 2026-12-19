#!/usr/bin/env bash
# 使用同一份外部调用基准测试基线与当前工作区，保留每次测量，避免只选最快结果。
set -euo pipefail
cd "$(dirname "$0")/.."
baseline=5e9c0b2
target=${1:-$(mktemp -d)}
mkdir -p "$target"
target=$(cd "$target" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git archive "$baseline" | tar -x -C "$tmp"
case "${BENCHSET:-core}" in
  core) pattern='^(Benchmark核心|Benchmark文本对照)' ; file=基准_test.go ;;
  array) pattern='^Benchmark数组抽样$' ; file=数组抽样基准_test.go ;;
  *) echo 'BENCHSET 只能为 core 或 array' >&2; exit 2 ;;
esac
cp "core/$file" "$tmp/core/"
export GOPROXY=off GOMAXPROCS=1 GOWORK=off GOFLAGS=-mod=readonly
case "${PUREGO:-0}" in
  0) ;;
  1) export GOFLAGS="$GOFLAGS -tags=purego" ;;
  *) echo 'PUREGO 只能为 0 或 1' >&2; exit 2 ;;
esac
printf '编译标记 %s\n' "$GOFLAGS"
printf '基准结果目录 %s\n' "$target"
go version
run_benchmarks() {
    (cd "$1"
     go test -run '^$' -bench "$pattern" -benchtime="${BENCHTIME:-160ms}" \
       -count="${COUNT:-7}" -benchmem -cpu=1 ./core) | tee "$target/$2.txt"
}
run_benchmarks "$tmp" before
run_benchmarks . after
