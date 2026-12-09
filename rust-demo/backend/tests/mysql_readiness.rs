use axum::{
    body::Body,
    http::{Request, StatusCode},
};
use clearsight_backend::{Config, Environment, connect, maintenance, router};
use sea_orm::{ConnectionTrait, DbBackend, Statement};
use tower::ServiceExt;

#[tokio::test]
#[ignore = "Requires the isolated Compose mysql-test service"]
async fn migration_seeding_readiness_and_rollback() {
    let config = Config::from_env().expect("Supply the isolated test configuration");
    assert!(config.environment() == Environment::Test);
    let database = connect(&config).await.expect("Connect to isolated MySQL");

    maintenance::run(&config, maintenance::Command::Migrate)
        .await
        .unwrap();
    for _ in 0..2 {
        maintenance::run(&config, maintenance::Command::Seed)
            .await
            .unwrap();
    }
    let row = database
        .query_one_raw(Statement::from_string(
            DbBackend::MySql,
            "SELECT probe_value FROM foundation_probe WHERE probe_key = 'smoke'",
        ))
        .await
        .unwrap()
        .unwrap();
    let value: String = row.try_get("", "probe_value").unwrap();
    assert_eq!(value, "synthetic-v1");

    let app = router(database.clone(), &config);
    for (path, expected) in [
        ("/health/live", StatusCode::NO_CONTENT),
        ("/health/ready", StatusCode::NO_CONTENT),
        ("/api/v1", StatusCode::OK),
        ("/api/v1/openapi.yaml", StatusCode::OK),
        ("/api/v1/unimplemented", StatusCode::NOT_FOUND),
        // Application pages now redirect to the sign-in page without a session.
        ("/", StatusCode::SEE_OTHER),
        ("/dashboard.html", StatusCode::SEE_OTHER),
        ("/login", StatusCode::OK),
        ("/api/v1/workspace/state", StatusCode::UNAUTHORIZED),
        ("/assets/styles.css", StatusCode::OK),
        ("/.env", StatusCode::NOT_FOUND),
        ("/docs/api/openapi.yaml", StatusCode::NOT_FOUND),
        ("/reference/screenshots/manifest.json", StatusCode::NOT_FOUND),
        ("/assets/../.env", StatusCode::NOT_FOUND),
        ("/assets/%2e%2e/.env", StatusCode::NOT_FOUND),
        ("/src/main.rs", StatusCode::NOT_FOUND),
        ("/build.py", StatusCode::NOT_FOUND),
        ("/clearsight-v2-demo.html", StatusCode::NOT_FOUND),
    ] {
        let response = app
            .clone()
            .oneshot(Request::get(path).body(Body::empty()).unwrap())
            .await
            .unwrap();
        assert_eq!(response.status(), expected, "{path}");
    }

    maintenance::run(&config, maintenance::Command::RollBackTest)
        .await
        .unwrap();
    // `RollBackTest` reverses one migration, which is the newest one.
    let table = database
        .query_one_raw(Statement::from_string(
            DbBackend::MySql,
            "SELECT TABLE_NAME FROM information_schema.TABLES
             WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'workspace_states'",
        ))
        .await
        .unwrap();
    assert!(table.is_none(), "Rolling back must drop workspace_states");
}
