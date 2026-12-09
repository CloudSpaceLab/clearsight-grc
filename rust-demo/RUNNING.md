# Running ClearSight locally

For the isolated hosted demo, see [Restricted staging](deploy/STAGING.md).

## Start

Run these commands from the `rust-demo/` directory. The Compose project is
`clearsight-rust-dev`, with its own containers, networks and MySQL volume.

```bash
python3 scripts/init_dev_env.py
python3 scripts/init_demo_login.py --apply-on-restart
docker compose up -d mysql backend
```

If another local app already binds ports 8080 or 3307, set unused values for
`APP_PORT` and `DB_PORT` in the generated `.env` and use your chosen web port
in the examples below.

Wait for readiness (the first build takes a few minutes; later starts take seconds):

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/health/ready   # 204 when ready
```

Open **http://127.0.0.1:8080/** — unauthenticated visits redirect to `/login`.

## Sign in

The development account is `demo@clearsight.test`. Its password is generated
locally and kept in `backend/.env.demo-login`, which is private and git-ignored:

```bash
cat backend/.env.demo-login
```

If that file does not exist, create it and seed the account:

```bash
python3 scripts/init_demo_login.py
docker compose exec backend /workspace/target/debug/clearsight-backend migrate
docker compose exec backend /workspace/target/debug/clearsight-backend seed-demo
```

Sign out from **Sign out** in the sidebar footer, below "My access" and
"Settings". On a narrow window open the menu from the hamburger first. Sign-in is rate limited to 8 attempts
per address per 5 minutes; a `429` means you have hit that window, not that the
password is wrong.

## Where the data lives

Records are stored in MySQL in `workspace_states`, one row per organization, and
are read and written through `GET`/`PUT /api/v1/workspace/state`. They survive
sign-out, other browsers, `docker compose restart` and `docker compose down`.
The browser holds no business data. See
[docs/architecture/WORKSPACE_STATE.md](docs/architecture/WORKSPACE_STATE.md),
and [docs/architecture/DATA_PROVENANCE.md](docs/architecture/DATA_PROVENANCE.md)
for exactly which screen reads which table or document key.

Try it: change a value in MySQL and reload the application.

```bash
docker compose exec mysql sh -c \
  'MYSQL_PWD="$MYSQL_PASSWORD" mysql --protocol=TCP -h 127.0.0.1 \
   -u "$MYSQL_USER" "$MYSQL_DATABASE" -e \
   "UPDATE workspace_states SET document = JSON_SET(document,
      \"\$.risks[0].title\", \"Edited directly in MySQL\"),
      state_version = state_version + 1"'
```

Inspect the stored document:

```bash
docker compose exec mysql sh -c \
  'MYSQL_PWD="$MYSQL_PASSWORD" mysql --protocol=TCP -h 127.0.0.1 \
   -u "$MYSQL_USER" "$MYSQL_DATABASE" -Nse \
   "SELECT state_version, LENGTH(document) FROM workspace_states"'
```

## Reset the workspace to the seeded records

This discards every change made in the application:

```bash
docker compose exec mysql sh -c \
  'MYSQL_PWD="$MYSQL_PASSWORD" mysql --protocol=TCP -h 127.0.0.1 \
   -u "$MYSQL_USER" "$MYSQL_DATABASE" -e "DELETE FROM workspace_states"'
docker compose exec backend /workspace/target/debug/clearsight-backend seed-demo
```

## Apply a migration

```bash
docker compose exec backend /workspace/target/debug/clearsight-backend migrate
```

Migrations are additive and never dropped automatically. Rollback is restricted
to the isolated test configuration.

## Tests

```bash
# Backend unit tests
docker compose exec backend sh -c 'cd /workspace/backend && cargo test --lib'

# MySQL-backed integration tests, in the isolated test stack
python3 scripts/init_dev_env.py --test
set -a; . ./.env.test; set +a
docker compose --profile test run --rm backend-test sh -c \
  'cd /workspace/backend && cargo test --test workspace_state --test mysql_readiness -- --ignored --test-threads=1'
docker compose --profile test down

# Preserved frontend source suites (470 model/workflow + 126 route/action)
cd frontend && python3 tests/run_release_checks.py
```

`docker compose --profile test down` stops the development stack too; bring it
back with `docker compose up -d mysql backend`. Database contents survive.

The source and backend tests above run from this checkout. The reference
comparison under `reference/playwright/` requires the original
`clearsight-v2.15/` snapshot next to `rust-demo/`.

## After editing frontend files

The backend embeds the frontend at build time, so rebuild and restart:

```bash
docker compose exec backend sh -c 'cd /workspace/backend && cargo build'
docker compose restart backend
```

If you change an HTML page, change `frontend/build.py` instead and re-run it —
the 80 page files are generated from it.

## API

`GET /api/v1` reports the running version. The served contract is at
`GET /api/v1/openapi.yaml`.
