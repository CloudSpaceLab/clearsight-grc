pub mod api;
mod config;
mod demo_seed;
mod identity;
mod frontend;
pub mod maintenance;
mod migration;
mod workspace;

pub use config::{Config, Environment};

use std::time::Duration;

use axum::{Router, extract::State, http::StatusCode, routing::get};
use sea_orm::{ConnectOptions, ConnectionTrait, Database, DatabaseConnection, DbBackend, Statement};
use tokio::time::timeout;

pub async fn connect(config: &Config) -> Result<DatabaseConnection, &'static str> {
    let mut options = ConnectOptions::new(config.database_url.clone());
    options
        .min_connections(1)
        .max_connections(5)
        .connect_timeout(Duration::from_secs(5))
        .acquire_timeout(Duration::from_secs(5))
        .sqlx_logging(false);

    // Keep connection strings and driver errors containing credentials out of logs.
    let db = Database::connect(options)
        .await
        .map_err(|_| "Cannot connect with the configured MySQL application account")?;
    let target = timeout(
        Duration::from_secs(3),
        db.query_one_raw(Statement::from_string(
            DbBackend::MySql,
            "SELECT VERSION() AS version, @@version_comment AS distribution, \
             DATABASE() AS schema_name, SUBSTRING_INDEX(CURRENT_USER(), '@', 1) AS account_name",
        )),
    )
    .await
    .map_err(|_| "MySQL target verification timed out")?
    .map_err(|_| "Cannot query MySQL server metadata")?
    .ok_or("MySQL server metadata was empty")?;

    let version: String = target.try_get("", "version").map_err(|_| "Missing MySQL version")?;
    let distribution: String = target
        .try_get("", "distribution")
        .map_err(|_| "Missing MySQL distribution")?;
    let schema: String = target.try_get("", "schema_name").map_err(|_| "Missing MySQL schema")?;
    let account: String = target.try_get("", "account_name").map_err(|_| "Missing MySQL account")?;
    if db.get_database_backend() != DbBackend::MySql
        || !version.starts_with("8.4.")
        || !distribution.starts_with("MySQL")
        || schema != config.database_name
        || account != config.database_username
    {
        return Err("Connected target is not the configured MySQL 8.4 schema and application account");
    }

    Ok(db)
}

pub fn router(db: DatabaseConnection, config: &Config) -> Router {
    let identity = identity::Identity::new(db.clone(), config.origin.clone());
    let probe = if config.environment() == Environment::HostedDemo {
        "SELECT 1 FROM workspace_states LIMIT 1"
    } else {
        "SELECT 1"
    };
    let health = Router::new()
        .route("/health/live", get(|| async { StatusCode::NO_CONTENT }))
        .route("/health/ready", get(move |state| readiness(state, probe)))
        .with_state(db);
    // The preserved application is the fallback, so every path that is not an
    // API route or a health probe resolves against the embedded frontend.
    let pages = Router::new()
        .fallback(frontend::serve)
        .with_state(identity.clone());
    health.merge(api::router(identity)).merge(pages)
}

async fn readiness(State(db): State<DatabaseConnection>, probe: &str) -> StatusCode {
    let query = Statement::from_string(DbBackend::MySql, probe);
    match timeout(Duration::from_secs(2), db.query_one_raw(query)).await {
        Ok(Ok(Some(_))) => StatusCode::NO_CONTENT,
        _ => StatusCode::SERVICE_UNAVAILABLE,
    }
}
