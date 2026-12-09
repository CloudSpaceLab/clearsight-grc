use std::sync::LazyLock;

use clearsight_mysql_proof::{
    start, verify_auth, verify_axum, verify_crud, verify_transactions_and_outbox,
};
use sea_orm::DatabaseConnection;
use tokio::runtime::Runtime;

// Keep the pool and all its connections on one runtime across the test cases.
static DB: LazyLock<(Runtime, DatabaseConnection)> = LazyLock::new(|| {
    let runtime = Runtime::new().expect("Start the integration runtime");
    let db = runtime
        .block_on(start(false))
        .expect("Connect and migrate the MySQL 8 proof schema");
    (runtime, db)
});

#[test]
fn migration_and_crud() {
    DB.0.block_on(verify_crud(&DB.1)).unwrap();
}

#[test]
fn commit_rollback_and_exclusive_outbox_claim() {
    DB.0.block_on(verify_transactions_and_outbox(&DB.1)).unwrap();
}

#[test]
fn credentials_sessions_and_single_use_password_reset() {
    DB.0.block_on(verify_auth(&DB.1)).unwrap();
}

#[test]
fn axum_health_queries_mysql() {
    DB.0.block_on(verify_axum(&DB.1)).unwrap();
}
