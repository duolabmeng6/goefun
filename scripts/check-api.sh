#!/usr/bin/env bash
# 对照性能基线检查导出接口。只允许维护者确认的 17 个翻译名称迁移。
set -euo pipefail
cd "$(dirname "$0")/.."
tool=$(command -v "${APIDIFF:-apidiff}") || { echo '请先按翻译服务迁移对照安装 apidiff' >&2; exit 1; }
if [[ $tool != /* ]]; then tool="$PWD/$tool"; fi
export GOWORK=off GOFLAGS=-mod=readonly LC_ALL=C
baseline=5e9c0b2
module=$(go list -m -f '{{.Path}}')
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
mkdir "$tmp/base"
git archive "$baseline" | tar xf - -C "$tmp/base"
(cd "$tmp/base" && "$tool" -m -w "$tmp/before" "$module")
"$tool" -m -w "$tmp/after" "$module"
"$tool" -m "$tmp/before" "$tmp/after" > "$tmp/api"
awk '/^Incompatible changes:/{selected=1; next} /^Compatible changes:/{selected=0} selected && /^- /' "$tmp/api" | sort > "$tmp/actual"
awk -F'`' '/^\| [0-9][0-9] \| /{print $2,$4}' docs/使用教程/翻译服务迁移对照.md > "$tmp/moves"
test "$(wc -l < "$tmp/moves")" -eq 17
while read -r old new; do
  [[ "$old" == translate.* && "${old#*.}" == "${new#*.}" ]]
  go doc "./translate/${new%%.*}" "${new#*.}" > /dev/null
  printf '%s\n' "- ./$old: removed"
done < "$tmp/moves" | sort > "$tmp/expected"
diff -u "$tmp/expected" "$tmp/actual"
go test -count=1 ./translate -run '^Test翻译迁移属性$'
echo "与 $baseline 相比，17 项接口迁移和全部新名称已核对"
