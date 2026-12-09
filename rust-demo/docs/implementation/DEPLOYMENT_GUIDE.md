# Phase 10 deployment guide

The current workspace supports a development stack once its toolchain and infrastructure are reachable. Production deployment is gated by the [readiness report](PRODUCTION_READINESS.md).

## Development and staging verification

From the workspace root on a permitted Docker host:

```sh
python3 scripts/init_dev_env.py
docker compose config -q
docker compose up -d --wait --wait-timeout 600 mysql backend
docker compose ps
curl -fsS -o /dev/null http://127.0.0.1:8080/health/live
curl -fsS -o /dev/null http://127.0.0.1:8080/health/ready
node reference/api/live.mjs
```

Use the reset-free, isolated MySQL proof before applying any application schema. The Phase 5 maintenance commands handle the synthetic probe migration and seed. The dev MySQL port is loopback 3307, and backend port is loopback 8080. Inside Docker the backend uses `mysql:3306`. Keep both dotenv files private and avoid printing resolved Compose or inspecting environment values in ordinary logs. Stop development with `docker compose down`, which keeps the named volume by default. [Local migration, test and startup commands](PHASE_5_LOCAL_BACKEND.md) · [Separate MySQL proof](../../proofs/phase3-mysql/README.md)

## Production release sequence after the gates close

1. Resolve and lock the dependency graphs, audit them and build reproducible immutable artifacts. Scan the actual deployment images and record their digests and build evidence. Publish only the approved static artifact, containing the preserved HTML/CSS/JS after business fixture integration has been replaced. Keep the checkout, environment files, reference previews, dumps and private objects outside the web root.
2. Place the approved static artifact in a read-only deployment directory at `/srv/clearsight/public`. The Nginx template belongs inside the `http` context and expects the private upstream service `backend:8080`. It rejects a mounted bundle containing the prototype seed file. Validate final proxy syntax and path handling against the actual staging image and DNS before ingress activation. [Proxy template](../../deploy/nginx-production.conf)
3. Terminate TLS at approved ingress and serve frontend and API on the same public HTTPS origin. Enforce HTTPS redirects, supported TLS and HSTS there after domain review. Restrict upstream access to the trusted ingress network. Strip or replace untrusted forwarding headers at ingress and verify how the application resolves trusted request origin and client identity. Verify frame, content-type, referrer and error response headers in staging. Review script CSP against the integrated application before enforcement.
4. Use private MySQL 8.4 with verified server identity, the approved trust roots, encrypted storage, independent runtime, worker and migration users, and scoped schema grants. Keep both MySQL and object storage off public ingress. Inject production secrets from the approved manager and verify rotation. The Phase 5 Compose topology and credentials are for local use. [MySQL transport and certificates](https://dev.mysql.com/doc/refman/8.4/en/using-encrypted-connections.html)
5. Take and verify a recoverable backup before migrations. Run the approved forward migration job with separate credentials and one active writer for migrations. Review previous-release compatibility. Apply coordinated expand/backfill/contract changes and keep destructive tooling outside production. Test application and database compatibility during rollback or roll-forward before routing traffic. [Backup and recovery](BACKUP_AND_RECOVERY.md)
6. Verify the app's liveness and readiness through the internal deployment network. Readiness must include the expected schema once business migrations exist. Drain the instance before removing it from service and test an in-flight request during termination. The source foundation uses Axum graceful shutdown and a 20-second local container stop limit. Select production deadlines based on staged measurement. [Axum graceful shutdown](https://docs.rs/axum/latest/axum/serve/struct.WithGracefulShutdown.html)
7. Verify login, cookies and CSRF over the actual HTTPS origin, role/tenant boundaries, document upload/download and error responses. Wait for successful smoke checks, backend and browser tests, accepted visuals, telemetry/alerts and restore rehearsal before publishing traffic.
8. Roll traffic back to the last compatible artifact when checks fail. If a schema change cannot safely coexist with that artifact, use the approved roll-forward or recovery procedure. Preserve correlation IDs and failure evidence without raw query strings, bodies, connection URLs, cookies or token values.

[Operational architecture](../architecture/OPERATIONS_AND_DATA_LIFECYCLE.md) · [Release evidence](TEST_REPORT.md)
