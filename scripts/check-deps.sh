#!/usr/bin/env bash
# 核对生产导入关系，测试可使用本地替身或内存数据库。
set -euo pipefail
cd "$(dirname "$0")/.."
module=$(go list -m -f '{{.Path}}')
# 核心统一入口不作为任何包的底层依赖。
parents=$(go list -f '{{.ImportPath}} {{join .Imports " "}}' ./... | awk -v core="$module/core" '{for(i=2;i<=NF;i++)if($i==core)print $1}')
if [[ -n $parents ]]; then
  printf '请直接导入所需领域包，以下包导入了 core\n%s\n' "$parents" >&2
  exit 1
fi

# 只匹配已导入的包，排除 go.mod 中未构建的依赖。
check_isolation() {
  local package=$1 forbidden=$2 imports conflict
  imports=$(go list -deps -f '{{.ImportPath}}' "./$package")
  conflict=$(grep -E "^($forbidden)(/|$)" <<< "$imports" || true)
  if [[ -n $conflict ]]; then
    printf '%s 引入无关依赖\n%s\n' "$package" "$conflict" >&2
    return 1
  fi
}

redis='github\.com/gomodule/redigo'
mysql='gorm\.io/driver/mysql|github\.com/go-sql-driver/mysql'
sqlite='gorm\.io/driver/sqlite|github\.com/mattn/go-sqlite3|modernc\.org/sqlite'
check_isolation cache/mysql "$sqlite|$redis"
check_isolation cache/sqlite "$mysql|$redis"
check_isolation cache/redis "$mysql|$sqlite|gorm\.io/gorm"
# 阿里云凭据 SDK 自己使用 INI，其他适配器不应通过配置加载器引入它。
formats='github\.com/BurntSushi/toml|gopkg\.in/yaml\.v2|github\.com/duolabmeng6/goefun/v3/jsondoc'
config="$formats|gopkg\.in/ini\.v1"
check_isolation dingtalk/stream "$mysql|$sqlite|$redis|$config|github\.com/tidwall/gjson|$module/httpclient"
check_isolation dingtalk/webhook 'github\.com/open-dingtalk/dingtalk-stream-sdk-go'
oss='github\.com/aliyun/aliyun-oss-go-sdk'
qiniu='github\.com/qiniu/go-sdk'
check_isolation storage/oss "$qiniu"
check_isolation storage/qiniu "$oss"

ali='github\.com/alibabacloud-go'
tencent='github\.com/tencentcloud/tencentcloud-sdk-go'
volc='github\.com/volcengine/volc-sdk-golang'
check_isolation translate/aliyun "$tencent|$volc|$formats"
check_isolation translate/tencent "$ali|$volc|$config"
check_isolation translate/volcengine "$ali|$tencent|$config"
for provider in aliyunweb baidu bing caiyun deepl iciba openai sogou youdao; do
  check_isolation "translate/$provider" "$ali|$tencent|$volc|$config"
done

# 短标识的可配置生成器仅由 identifier 使用。
check_isolation identifier 'github\.com/gogf/guuid|github\.com/google/uuid'
check_isolation translate/youdao 'github\.com/gogf/guuid|github\.com/google/uuid|github\.com/teris-io/shortid'
