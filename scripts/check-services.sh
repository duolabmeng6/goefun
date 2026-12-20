#!/usr/bin/env bash
# 手动集成验证。只使用本次启动的容器、临时数据和回环地址，不连接已有数据库。
set -euo pipefail
cd "$(dirname "$0")/.."
mysql_id=
redis_id=
stop_services() {
  if [[ -n "$mysql_id" ]]; then docker rm -f "$mysql_id" >/dev/null; fi
  if [[ -n "$redis_id" ]]; then docker rm -f "$redis_id" >/dev/null; fi
}
trap stop_services EXIT
mysql_test_password() {
  od -An -N24 -tx1 /dev/urandom | tr -d ' \n'
}
export MYSQL_PASSWORD MYSQL_ROOT_PASSWORD GOEFUN_TEST_MYSQL_RW_PASSWORD
MYSQL_PASSWORD=$(mysql_test_password)
MYSQL_ROOT_PASSWORD=$(mysql_test_password)
GOEFUN_TEST_MYSQL_RW_PASSWORD=$(mysql_test_password)
mysql_id=$(docker run -d --rm --tmpfs /var/lib/mysql:rw -p 127.0.0.1::3306 \
  -e MYSQL_ROOT_PASSWORD -e MYSQL_DATABASE=goefun_ci -e MYSQL_USER=goefun -e MYSQL_PASSWORD mysql:8.4)
unset MYSQL_ROOT_PASSWORD
redis_id=$(docker run -d --rm --tmpfs /data:rw -p 127.0.0.1::6379 \
  redis:7.4-alpine redis-server --save '' --appendonly no)
docker exec "$mysql_id" sh -ec 'MYSQL_PWD="$MYSQL_PASSWORD" mysqladmin --protocol=tcp -h127.0.0.1 -u"$MYSQL_USER" --wait=60 ping'
# 只给第二个用户行级读写所需的权限，核对打开已有表时不依赖建表和改表授权。
docker exec -i "$mysql_id" sh -ec 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot' <<SQL
CREATE USER 'cache_rw'@'%' IDENTIFIED BY '$GOEFUN_TEST_MYSQL_RW_PASSWORD';
GRANT SELECT, INSERT, UPDATE, DELETE ON goefun_ci.* TO 'cache_rw'@'%';
SQL
docker exec "$mysql_id" mysql --version
docker exec "$redis_id" redis-server --version
export GOEFUN_TEST_MYSQL GOEFUN_TEST_REDIS
GOEFUN_TEST_MYSQL=$(docker port "$mysql_id" 3306/tcp)
GOEFUN_TEST_REDIS=$(docker port "$redis_id" 6379/tcp)
go test -timeout=90s -count=1 -v ./testdata/services
