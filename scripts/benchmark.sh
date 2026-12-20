#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
baseline=5e9c0b2
pkg=core
count=${COUNT:-7}
duration=${BENCHTIME:-160ms}
[[ $count =~ ^[1-9][0-9]*$ ]] || { echo 'COUNT 需要正整数' >&2; exit 2; }
case "${BENCHSET:-core}" in
  core) pattern='^(Benchmark核心|Benchmark文本对照)' ;;
  array) pattern='^Benchmark数组抽样$' ;;
  orders) pattern='^Benchmark订单$' ;;
  offset) pattern='^Benchmark长文截取$'; baseline=a37d6a2 ;;
  replace) pattern='^Benchmark子文本替换$'; baseline=d970ddf ;;
  similar) pattern='^Benchmark相似文本$'; baseline=71feca2 ;;
  record) pattern='^Benchmark格式数据$'; baseline=b13e79d ;;
  fixed) pattern='^Benchmark定长文本$'; baseline=0c00417 ;;
  validate) pattern='^Benchmark长文校验$'; baseline=e2d56eb ;;
  slice) pattern='^Benchmark长片段$'; baseline=fddef27 ;;
  slice-base) pattern='^Benchmark长片段$' ;;
  charset) pattern='^Benchmark判码$'; baseline=0cb70ef; pkg=charset ;;
  *) echo 'BENCHSET 只能为 core、array、orders、offset、replace、similar、record、fixed、validate、slice、slice-base 或 charset' >&2; exit 2 ;;
esac
export GOPROXY=off GOMAXPROCS=1 GOWORK=off GOFLAGS=-mod=readonly
case "${PUREGO:-0}" in
  0) ;;
  1) export GOFLAGS="$GOFLAGS -tags=purego" ;;
  *) echo 'PUREGO 只能为 0 或 1' >&2; exit 2 ;;
esac

target=${1:-$(mktemp -d)}
mkdir -p "$target"
target=$(cd "$target" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git archive "$baseline" | tar -x -C "$tmp"
cp "$pkg"/*基准_test.go "$tmp/$pkg/"
(cd "$tmp" && go test -c -o before.test "./$pkg")
go test -c -o "$tmp/after.test" "./$pkg"
printf '基准结果目录 %s\n' "$target"
printf 'go: %s\nflags: %s\nbenchtime: %s\n' "$(go env GOVERSION)" "$GOFLAGS" "$duration" |
  tee "$target/before.txt" "$target/after.txt"

for ((i=1; i<=count; i++)); do
  for side in before after; do
    printf '第 %d/%d 次 %s\n' "$i" "$count" "$side"
    "$tmp/$side.test" -test.run '^$' -test.bench "$pattern" -test.benchtime "$duration" \
      -test.benchmem -test.cpu 1 -test.timeout 10m | tee -a "$target/$side.txt"
  done
done
python3 scripts/measure.py bench --count "$count" "$target/before.txt" "$target/after.txt"
