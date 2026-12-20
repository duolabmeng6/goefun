#!/usr/bin/env bash
# 每个性质先确认前提有解，再要求反例不可满足。已知反例必须可满足。
set -euo pipefail
cd "$(dirname "$0")/.."
solver=${Z3:-z3}
"$solver" -version
"$solver" -T:60 docs/技术资料/不变量证明.smt2 | awk '
function fail(msg) { print msg " " $0 > "/dev/stderr"; failed=1; exit 1 }
/^[PC][0-9][0-9]+$/ {
  if (pending || seen[$0]++) fail("缺少前一条结果或重复编号")
  name=$0
  pending=substr(name,1,1)=="P" ? 2 : 1
  expected="sat"
  next
}
{
  if (!pending || $0!=expected) fail(name " 不符合预期 " expected "，实际")
  pending--
  if (!pending) {
    if (substr(name,1,1)=="P") proofs++
    else cases++
  }
  expected="unsat"
}
END {
  if (failed || pending || proofs!=101 || cases!=37) exit 1
  for (i=1;i<=proofs;i++) if (!seen[sprintf("P%02d",i)]) exit 1
  for (i=1;i<=cases;i++) if (!seen[sprintf("C%02d",i)]) exit 1
  printf "已验证 %d 条模型性质和 %d 个反例\n", proofs, cases
}'
