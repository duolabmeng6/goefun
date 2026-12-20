#!/usr/bin/env bash
# 在独立的临时仓库验证发布计划，不读写真实远端。
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/plan-release.sh
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
git init --quiet
git config user.name "Release test"
git config user.email "release-test@example.invalid"
git config commit.gpgSign false
git config tag.gpgSign false
git commit -qm baseline --allow-empty
git tag v1.6.8
git tag v2.1.0-rc.1

set_version() {
  printf 'module github.com/duolabmeng6/goefun/v%s\n' "${2:-2}" > go.mod
  printf '# 更新记录\n\n## %s\n%s\n\n## v1.6.8\n历史内容\n' "$1" "${3-说明}" > CHANGELOG.md
}
expect_action() {
  local output
  output=$(bash "$script" notes.md)
  grep -Fxq "action=$1" <<< "$output"
  grep -Fxq "version=$2" <<< "$output"
  [[ $(cat notes.md) == 说明 ]]
}
reject() {
  if bash "$script" > result 2>&1; then
    echo "不应允许发布 $(head -3 CHANGELOG.md | tail -1)" >&2
    exit 1
  fi
}

set_version v2.0.0
git add go.mod CHANGELOG.md
git commit -qm release
expect_action publish v2.0.0
git tag -a v2.0.0 -m release
expect_action verify v2.0.0
git commit -qm docs --allow-empty
expect_action skip v2.0.0

set_version v2.0.1
expect_action publish v2.0.1
set_version v2.1.0
expect_action publish v2.1.0
set_version v2.1.0-dev
expect_action skip v2.1.0-dev
for version in v2.0.1-dev v2.1.1-dev v2.2.0-dev v2.01.0-dev v2.1.0-dev-dev; do
  set_version "$version"
  reject
done
set_version v3.0.0-dev 3
expect_action skip v3.0.0-dev
set_version v2.0.0-dev 2
reject
set_version v3.0.0-dev 2
reject
set_version v4.0.0-dev 4
reject
set_version v3.0.1-dev 3
reject
set_version v3.0.0 3
expect_action publish v3.0.0

for version in v1.6.8 v2.0.2 v2.1.1 v2.0.01 v2.0.1-rc.1 v3.0.0 'v2.0.1 invalid'; do
  set_version "$version"
  reject
done
set_version v2.0.1 2 ''
reject
echo "发布计划验证通过"
