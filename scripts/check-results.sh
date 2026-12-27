#!/usr/bin/env bash
# 同一个公开接口调用程序分别构建基线、当前版本和当前版本的纯 Go 实现。
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
baseline=81f987158f2dce44ce29aff6ca8cc0bc56b5c963
git cat-file -e "$baseline^{commit}" 2>/dev/null || {
  echo "本地历史中缺少对照提交 $baseline" >&2
  exit 1
}
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
mkdir "$tmp/src"
git archive "$baseline" | tar -x -C "$tmp/src"
export GOPROXY=off GOWORK=off GOFLAGS=-mod=readonly GOMODCACHE="$tmp/modules"
for mode in before after pure; do
  src=$root
  options=()
  case "$mode" in
    before) src=$tmp/src ;;
    pure) options=(-tags purego) ;;
  esac
  (cd "$src" && go build "${options[@]}" -o "$tmp/$mode" "$root/testdata/results/main.go")
  "$tmp/$mode" > "$tmp/$mode.txt"
  test -s "$tmp/$mode.txt"
  if [[ $mode != before ]]; then
    cmp "$tmp/before.txt" "$tmp/$mode.txt"
  fi
done
awk '{count[$1]++} END {for (k in count) print k, count[k]}' "$tmp/before.txt" | LC_ALL=C sort
printf '三版各 %s 条记录，输出逐字节一致\n' "$(awk 'END {print NR}' "$tmp/before.txt")"
