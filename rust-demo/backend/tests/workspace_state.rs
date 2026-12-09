//! MySQL-backed coverage for the authenticated workspace state lifecycle.
//!
//! Runs against the isolated Compose `mysql-test` service only. It drives the
//! real HTTP router, so the session cookie, the CSRF proof, tenant scoping and
//! the optimistic-concurrency contract are all exercised as a browser would.

use axum::{
    body::{Body, to_bytes},
    http::{Request, StatusCode, header},
};
use clearsight_backend::{Config, Environment, connect, maintenance, router};
use sea_orm::{ConnectionTrait, DatabaseConnection, DbBackend, Statement};
use tower::ServiceExt;

const ORIGIN: &str = "http://127.0.0.1:8080";
const PASSWORD: &str = "integration-test-password";
/// Argon2id hash of `PASSWORD`, generated with the crate's default parameters.
/// A fixture avoids hashing on every run; verification reads its parameters
/// from the stored PHC string.
const PASSWORD_HASH: &str = "$argon2id$v=19$m=19456,t=2,p=1$JepxCRpSeOsoAyWp6Th2vQ$dzd2/qvVeY7DkDJKx2hCiFwjhVlGVbNPNLQrpbhWzoU";

const ORG_A: &str = "aaaaaaaa-0000-4000-8000-00000000000a";
const ORG_B: &str = "bbbbbbbb-0000-4000-8000-00000000000b";

fn sql(statement: &str) -> Statement {
    Statement::from_string(DbBackend::MySql, statement)
}

/// Creates an active organization with one verified, password-holding member.
async fn provision(db: &DatabaseConnection, org: &str, email: &str, name: &str) {
    for statement in [
        format!(
            "INSERT INTO organizations(id,name,status,created_at)
             VALUES (UUID_TO_BIN('{org}'),'{name} Ltd','active',UTC_TIMESTAMP(6))"
        ),
        format!(
            "INSERT INTO accounts(id,email_canonical,display_name,status,verified_at,credential_epoch,created_at)
             VALUES (UUID_TO_BIN('{org}'),'{email}','{name}','active',UTC_TIMESTAMP(6),0,UTC_TIMESTAMP(6))"
        ),
        format!(
            "INSERT INTO password_credentials(id,account_id,password_hash,changed_at)
             VALUES (UUID_TO_BIN(UUID()),UUID_TO_BIN('{org}'),'{PASSWORD_HASH}',UTC_TIMESTAMP(6))"
        ),
        format!(
            "INSERT INTO memberships(id,org_id,account_id,status,created_at)
             VALUES (UUID_TO_BIN(UUID()),UUID_TO_BIN('{org}'),UUID_TO_BIN('{org}'),'active',UTC_TIMESTAMP(6))"
        ),
    ] {
        db.execute_raw(sql(&statement)).await.expect("provision the test tenant");
    }
}

fn cookie(response: &axum::response::Response, name: &str) -> Option<String> {
    response
        .headers()
        .get_all(header::SET_COOKIE)
        .iter()
        .filter_map(|value| value.to_str().ok())
        .filter_map(|line| line.split(';').next())
        .filter_map(|pair| pair.split_once('='))
        .find(|(key, value)| *key == name && !value.is_empty())
        .map(|(_, value)| value.to_owned())
}

async fn json(response: axum::response::Response) -> serde_json::Value {
    let bytes = to_bytes(response.into_body(), 8 * 1024 * 1024).await.unwrap();
    serde_json::from_slice(&bytes).expect("a JSON body")
}

/// Signs in and returns the session cookie plus its CSRF proof.
async fn sign_in(app: &axum::Router, email: &str) -> (String, String) {
    let challenge = app
        .clone()
        .oneshot(Request::get("/api/v1/auth/bootstrap").body(Body::empty()).unwrap())
        .await
        .unwrap();
    let preauth = cookie(&challenge, "clearsight-local-preauth").expect("a pre-auth cookie");
    let proof = json(challenge).await["csrfToken"].as_str().unwrap().to_owned();

    let response = app
        .clone()
        .oneshot(
            Request::post("/api/v1/auth/session")
                .header(header::CONTENT_TYPE, "application/json")
                .header(header::ORIGIN, ORIGIN)
                .header("x-csrf-token", &proof)
                .header(header::COOKIE, format!("clearsight-local-preauth={preauth}"))
                .body(Body::from(format!(
                    r#"{{"email":"{email}","password":"{PASSWORD}"}}"#
                )))
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK, "sign-in must succeed");
    let session = cookie(&response, "clearsight-local-session").expect("a session cookie");
    let csrf = json(response).await["csrfToken"].as_str().unwrap().to_owned();
    (session, csrf)
}

fn put(session: &str, csrf: &str, body: String) -> Request<Body> {
    Request::put("/api/v1/workspace/state")
        .header(header::CONTENT_TYPE, "application/json")
        .header(header::ORIGIN, ORIGIN)
        .header("x-csrf-token", csrf)
        .header(header::COOKIE, format!("clearsight-local-session={session}"))
        .body(Body::from(body))
        .unwrap()
}

fn get(session: &str) -> Request<Body> {
    Request::get("/api/v1/workspace/state")
        .header(header::COOKIE, format!("clearsight-local-session={session}"))
        .body(Body::empty())
        .unwrap()
}

#[tokio::test]
#[ignore = "Requires the isolated Compose mysql-test service"]
async fn workspace_state_is_persisted_scoped_and_concurrency_safe() {
    let config = Config::from_env().expect("Supply the isolated test configuration");
    assert!(config.environment() == Environment::Test);
    let db = connect(&config).await.expect("Connect to isolated MySQL");
    maintenance::run(&config, maintenance::Command::Migrate).await.unwrap();
    for table in ["workspace_states", "sessions", "auth_challenges", "login_rate_buckets",
                  "password_credentials", "memberships", "locations", "accounts", "organizations"] {
        db.execute_raw(sql(&format!("DELETE FROM {table}"))).await.unwrap();
    }
    provision(&db, ORG_A, "a@clearsight.test", "Tenant A").await;
    provision(&db, ORG_B, "b@clearsight.test", "Tenant B").await;

    let app = router(db.clone(), &config);
    let (session_a, csrf_a) = sign_in(&app, "a@clearsight.test").await;
    let (session_b, csrf_b) = sign_in(&app, "b@clearsight.test").await;

    // A tenant with no document yet reads an empty state at version zero.
    let first = app.clone().oneshot(get(&session_a)).await.unwrap();
    assert_eq!(first.status(), StatusCode::OK);
    let first = json(first).await;
    assert_eq!(first["version"], 0);
    assert!(first["state"].is_null());

    // The first write establishes version one.
    let created = app
        .clone()
        .oneshot(put(&session_a, &csrf_a, r#"{"version":0,"state":{"risks":["A1"]}}"#.to_owned()))
        .await
        .unwrap();
    assert_eq!(created.status(), StatusCode::OK);
    assert_eq!(json(created).await["version"], 1);

    // It reads back exactly what was stored.
    let stored = json(app.clone().oneshot(get(&session_a)).await.unwrap()).await;
    assert_eq!(stored["version"], 1);
    assert_eq!(stored["state"]["risks"][0], "A1");

    // A second write from the version just read succeeds and increments.
    let updated = app
        .clone()
        .oneshot(put(&session_a, &csrf_a, r#"{"version":1,"state":{"risks":["A1","A2"]}}"#.to_owned()))
        .await
        .unwrap();
    assert_eq!(json(updated).await["version"], 2);

    // Replaying the stale version is refused rather than overwriting.
    let stale = app
        .clone()
        .oneshot(put(&session_a, &csrf_a, r#"{"version":1,"state":{"risks":["clobbered"]}}"#.to_owned()))
        .await
        .unwrap();
    assert_eq!(stale.status(), StatusCode::CONFLICT);
    assert_eq!(json(stale).await["code"], "state_conflict");
    let intact = json(app.clone().oneshot(get(&session_a)).await.unwrap()).await;
    assert_eq!(intact["state"]["risks"][1], "A2", "a losing write must not land");

    // Tenant B has its own document and cannot see or affect tenant A's.
    let other = json(app.clone().oneshot(get(&session_b)).await.unwrap()).await;
    assert_eq!(other["version"], 0);
    assert!(other["state"].is_null(), "tenants must not share a document");
    app.clone()
        .oneshot(put(&session_b, &csrf_b, r#"{"version":0,"state":{"risks":["B1"]}}"#.to_owned()))
        .await
        .unwrap();
    let a_after_b = json(app.clone().oneshot(get(&session_a)).await.unwrap()).await;
    assert_eq!(a_after_b["state"]["risks"][0], "A1");
    assert_eq!(a_after_b["version"], 2);

    // A write needs the session's own CSRF proof and a same-origin request.
    for (label, request) in [
        ("another tenant's proof", put(&session_a, &csrf_b, r#"{"version":2,"state":{}}"#.to_owned())),
        ("a foreign origin", {
            let mut request = put(&session_a, &csrf_a, r#"{"version":2,"state":{}}"#.to_owned());
            request.headers_mut().insert(header::ORIGIN, "https://evil.example".parse().unwrap());
            request
        }),
    ] {
        let response = app.clone().oneshot(request).await.unwrap();
        assert_eq!(response.status(), StatusCode::FORBIDDEN, "{label} must be rejected");
        assert_eq!(json(response).await["code"], "csrf_rejected");
    }

    // Reads and writes both require a session.
    let anonymous = app
        .clone()
        .oneshot(Request::get("/api/v1/workspace/state").body(Body::empty()).unwrap())
        .await
        .unwrap();
    assert_eq!(anonymous.status(), StatusCode::UNAUTHORIZED);

    // A non-object document is refused before it can reach the column.
    let scalar = app
        .clone()
        .oneshot(put(&session_a, &csrf_a, r#"{"version":2,"state":[1,2,3]}"#.to_owned()))
        .await
        .unwrap();
    assert_eq!(scalar.status(), StatusCode::UNPROCESSABLE_ENTITY);
    assert_eq!(json(scalar).await["errors"][0]["pointer"], "/state");

    // Revoking the session stops further access.
    app.clone()
        .oneshot(
            Request::delete("/api/v1/auth/session")
                .header(header::ORIGIN, ORIGIN)
                .header("x-csrf-token", &csrf_a)
                .header(header::COOKIE, format!("clearsight-local-session={session_a}"))
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    let revoked = app.clone().oneshot(get(&session_a)).await.unwrap();
    assert_eq!(revoked.status(), StatusCode::UNAUTHORIZED);

    // The document outlives the connection: a fresh pool reads the same rows.
    drop(app);
    let reopened = connect(&config).await.expect("reconnect to isolated MySQL");
    let row = reopened
        .query_one_raw(sql(&format!(
            "SELECT state_version, CAST(document AS CHAR) AS document
             FROM workspace_states WHERE org_id = UUID_TO_BIN('{ORG_A}')"
        )))
        .await
        .unwrap()
        .expect("the document is still stored");
    let version: u64 = row.try_get("", "state_version").unwrap();
    let document: String = row.try_get("", "document").unwrap();
    assert_eq!(version, 2);
    assert!(document.contains("A2"), "MySQL holds the committed document");
}
