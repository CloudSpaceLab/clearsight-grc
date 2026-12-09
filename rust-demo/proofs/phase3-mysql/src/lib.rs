mod auth;
mod migration;

pub use auth::verify_auth;

use std::{env, time::Duration};

use anyhow::{Context, Result, ensure};
use axum::{
    Router,
    body::Body,
    extract::State,
    http::{Request, StatusCode},
    routing::get,
};
use sea_orm::{
    ActiveModelTrait, ConnectOptions, ConnectionTrait, Database, DatabaseConnection, DbBackend,
    DbErr, EntityTrait, QueryResult, Set, Statement, TransactionTrait, Value,
};
use sea_orm_migration::MigratorTrait;
use tower::ServiceExt;

mod record {
    use sea_orm::entity::prelude::*;

    #[derive(Clone, Debug, PartialEq, DeriveEntityModel)]
    #[sea_orm(table_name = "p3_records")]
    pub struct Model {
        #[sea_orm(primary_key)]
        pub id: i64,
        pub label: String,
    }

    #[derive(Copy, Clone, Debug, EnumIter, DeriveRelation)]
    pub enum Relation {}

    impl ActiveModelBehavior for ActiveModel {}
}

fn statement(sql: &str, values: impl IntoIterator<Item = Value>) -> Statement {
    Statement::from_sql_and_values(DbBackend::MySql, sql, values)
}

async fn write(
    db: &impl ConnectionTrait,
    sql: &str,
    values: impl IntoIterator<Item = Value>,
) -> Result<u64, DbErr> {
    Ok(db.execute_raw(statement(sql, values)).await?.rows_affected())
}

async fn one(
    db: &impl ConnectionTrait,
    sql: &str,
    values: impl IntoIterator<Item = Value>,
) -> Result<Option<QueryResult>, DbErr> {
    db.query_one_raw(statement(sql, values)).await
}

pub async fn start(use_loco: bool) -> Result<DatabaseConnection> {
    let url = env::var("CLEAR_SIGHT_PHASE3_DATABASE_URL")
        .context("Set CLEAR_SIGHT_PHASE3_DATABASE_URL to the dedicated probe database")?;
    ensure!(url.starts_with("mysql://"), "The proof requires a MySQL URL");
    let db = if use_loco {
        connect_loco(url).await?
    } else {
        let mut options = ConnectOptions::new(url);
        options
            .min_connections(1)
            .max_connections(4)
            .connect_timeout(Duration::from_secs(5))
            .acquire_timeout(Duration::from_secs(5))
            .sqlx_logging(false);
        Database::connect(options).await?
    };

    let server = one(
        &db,
        "SELECT VERSION() AS version, @@version_comment AS distribution,
         DATABASE() AS schema_name, SUBSTRING_INDEX(CURRENT_USER(), '@', 1) AS account_name",
        [],
    )
    .await?
    .context("MySQL server metadata missing")?;
    let version: String = server.try_get("", "version")?;
    let distribution: String = server.try_get("", "distribution")?;
    let schema: String = server.try_get("", "schema_name")?;
    let account: String = server.try_get("", "account_name")?;
    ensure!(db.get_database_backend() == DbBackend::MySql, "Unexpected driver");
    ensure!(
        version.starts_with("8.") && distribution.starts_with("MySQL"),
        "The proof requires MySQL 8.x. Server reported {version} ({distribution})"
    );
    ensure!(schema == "clearsight_phase3_poc" && account == "clearsight_probe",
        "Use the dedicated proof schema and non-root probe account");
    let connector = if use_loco { "Loco helper" } else { "SeaORM pool" };
    println!("{connector} connected to {distribution} {version}");

    migration::Migrator::up(&db, None).await?;
    migration::Migrator::up(&db, None).await?;
    ensure!(
        migration::Migrator::get_pending_migrations(&db).await?.is_empty(),
        "A proof migration is still pending"
    );
    println!("Migration applied, repeat up is a no-op");
    Ok(db)
}

#[cfg(feature = "loco-probe")]
async fn connect_loco(url: String) -> Result<DatabaseConnection> {
    let config = loco_rs::config::Database {
        uri: url,
        enable_logging: false,
        min_connections: 1,
        max_connections: 4,
        connect_timeout: 5_000,
        idle_timeout: 30_000,
        acquire_timeout: Some(5_000),
        auto_migrate: false,
        dangerously_truncate: false,
        dangerously_recreate: false,
        run_on_start: None,
        sqlite: Default::default(),
    };
    Ok(loco_rs::db::connect(&config).await?)
}

#[cfg(not(feature = "loco-probe"))]
async fn connect_loco(_: String) -> Result<DatabaseConnection> {
    anyhow::bail!("Build with --features loco-probe to exercise Loco's connection helper")
}

async fn insert(db: &impl ConnectionTrait, label: &str) -> Result<record::Model, DbErr> {
    record::ActiveModel {
        label: Set(label.to_owned()),
        ..Default::default()
    }
    .insert(db)
    .await
}

pub async fn verify_crud(db: &DatabaseConnection) -> Result<()> {
    let added = insert(db, "phase3 create").await?;
    let found = record::Entity::find_by_id(added.id)
        .one(db)
        .await?
        .context("Inserted record missing")?;
    ensure!(found == added, "Retrieved record differs from the insert");

    let mut edit: record::ActiveModel = found.into();
    edit.label = Set("phase3 change".to_owned());
    edit.update(db).await?;
    let changed = record::Entity::find_by_id(added.id)
        .one(db)
        .await?
        .context("Updated record missing")?;
    ensure!(changed.label == "phase3 change", "Update was not persisted");

    ensure!(
        record::Entity::delete_by_id(added.id).exec(db).await?.rows_affected == 1,
        "Delete did not affect one record"
    );
    ensure!(record::Entity::find_by_id(added.id).one(db).await?.is_none());
    Ok(())
}

pub async fn verify_transactions_and_outbox(db: &DatabaseConnection) -> Result<()> {
    let committing = db.begin().await?;
    let committed = insert(&committing, "phase3 commit").await?.id;
    write(&committing, "INSERT INTO p3_outbox (record_id) VALUES (?)", [committed.into()]).await?;
    committing.commit().await?;
    ensure!(record::Entity::find_by_id(committed).one(db).await?.is_some());

    let reverting = db.begin().await?;
    let rolled_back = insert(&reverting, "phase3 rollback").await?.id;
    write(&reverting, "INSERT INTO p3_outbox (record_id) VALUES (?)", [rolled_back.into()]).await?;
    reverting.rollback().await?;
    ensure!(record::Entity::find_by_id(rolled_back).one(db).await?.is_none());
    ensure!(one(db, "SELECT record_id FROM p3_outbox WHERE record_id = ?", [rolled_back.into()]).await?.is_none());

    let first = db.begin().await?;
    let second = db.begin().await?;
    const CLAIM: &str = "SELECT record_id FROM p3_outbox
        WHERE record_id = ? AND completed_at IS NULL FOR UPDATE SKIP LOCKED";
    ensure!(one(&first, CLAIM, [committed.into()]).await?.is_some(), "Committed job is missing");
    ensure!(one(&second, CLAIM, [committed.into()]).await?.is_none(), "Two workers claimed one row");
    second.rollback().await?;
    ensure!(
        write(&first, "UPDATE p3_outbox SET completed_at = UNIX_TIMESTAMP() WHERE record_id = ?",
            [committed.into()]).await? == 1
    );
    first.commit().await?;
    ensure!(one(db, CLAIM, [committed.into()]).await?.is_none(), "Completed job is claimable");
    record::Entity::delete_by_id(committed).exec(db).await?;
    Ok(())
}

async fn health(State(db): State<DatabaseConnection>) -> StatusCode {
    match one(&db, "SELECT 1 AS live", []).await {
        Ok(Some(_)) => StatusCode::NO_CONTENT,
        _ => StatusCode::SERVICE_UNAVAILABLE,
    }
}

pub async fn verify_axum(db: &DatabaseConnection) -> Result<()> {
    let app = Router::new().route("/health/db", get(health)).with_state(db.clone());
    let response = app.oneshot(Request::get("/health/db").body(Body::empty())?).await?;
    ensure!(response.status() == StatusCode::NO_CONTENT, "MySQL health route failed");
    Ok(())
}
