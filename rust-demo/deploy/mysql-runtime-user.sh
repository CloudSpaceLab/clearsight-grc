#!/bin/sh
set -eu

case "$DB_RUNTIME_PASSWORD" in
  ''|*[!0123456789abcdef]*) echo 'Expected a hexadecimal runtime password' >&2; exit 1 ;;
esac
test "${#DB_RUNTIME_PASSWORD}" -eq 64

MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --protocol=socket -u root <<SQL
CREATE USER 'clearsight_demo_app'@'%' IDENTIFIED BY '${DB_RUNTIME_PASSWORD}';
GRANT SELECT, INSERT, UPDATE, DELETE ON clearsight_demo.* TO 'clearsight_demo_app'@'%';
SQL
