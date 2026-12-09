#!/bin/sh
# Restarts the local ClearSight development services only.
set -eu
cd "$(dirname "$0")/.."

read_probe() {
    docker compose exec -T mysql sh -ec '
        export MYSQL_PWD="$MYSQL_PASSWORD"
        mysql --protocol=TCP -h 127.0.0.1 -u "$MYSQL_USER" "$MYSQL_DATABASE" -Nse "
            SELECT probe_value FROM foundation_probe WHERE probe_key = 0x736d6f6b65"
    '
}

# Load the private dotenv inside a subshell without exporting it to curl.
ready_url=$( . ./.env; printf 'http://127.0.0.1:%s/health/ready' "$APP_PORT" )
before=$(read_probe)
test "$before" = synthetic-v1
docker compose restart mysql backend
docker compose up -d --wait --wait-timeout 600 mysql backend
curl -fsS --max-time 5 -o /dev/null "$ready_url"
after=$(read_probe)
test "$before" = "$after"
printf 'Verified the synthetic record after restarting both containers.\n'
