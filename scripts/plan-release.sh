#!/usr/bin/env bash
# 只读检查版本和标签。首个二级标题为目标版本，其正文用作 GitHub Release 说明。
set -euo pipefail

fail() {
  echo "$1" >&2
  exit 1
}

version=$(awk '/^## / {print substr($0, 4); exit}' CHANGELOG.md)
# 开发标记仅用于下一次版本或主版本，永远不触发发布。
development=false
if [[ $version == *-dev ]]; then
  development=true
  version=${version%-dev}
fi
pattern='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
[[ $version =~ $pattern ]] || fail "CHANGELOG.md 首个二级标题必须为 ## v主版本.次版本.补丁号"
major=${BASH_REMATCH[1]}
module=$(awk '$1=="module" {print $2; exit}' go.mod)
[[ $module == "github.com/duolabmeng6/goefun/v$major" ]] || fail "$version 与 go.mod 模块路径不匹配"
notes=$(awk '/^## / {if (found) exit; found=1; next} found {print}' CHANGELOG.md)
[[ $notes =~ [^[:space:]] ]] || fail "$version 缺少发布说明"

# 完整拉取标签，版本比较只考虑稳定版。
latest=$(git tag --sort=-version:refname | awk -v pattern="$pattern" '$0 ~ pattern {print}' | sed -n '1p')
[[ -n $latest ]] || fail "缺少历史标签，请运行 git fetch --tags"
git merge-base --is-ancestor "$latest" HEAD || fail "$latest 不在当前提交历史中"

if [[ $development == true ]]; then
  IFS=. read -r x y _ <<< "${latest#v}"
  [[ $version == "v$x.$((y+1)).0" || $version == "v$((x+1)).0.0" ]] || fail "开发标记仅适用于下一个次版本或主版本"
  version="$version-dev"
  action=skip
elif [[ $version == "$latest" ]]; then
  # 同一提交重跑只需复核发布并同步索引。日常提交保持原版本。
  if [[ $(git rev-parse HEAD) == "$(git rev-parse "$latest^{commit}")" ]]; then
    action=verify
  else
    action=skip
  fi
else
  IFS=. read -r x y z <<< "${latest#v}"
  case "$version" in
    "v$x.$y.$((z+1))"|"v$x.$((y+1)).0"|"v$((x+1)).0.0") action=publish ;;
    *) fail "$latest 之后只能递增一个补丁号、次版本或主版本，并将低位清零" ;;
  esac
fi

if [[ $# == 1 ]]; then
  printf '%s\n' "$notes" > "$1"
fi
printf 'action=%s\nversion=%s\nmodule=%s\n' "$action" "$version" "$module"
