use sea_orm_migration::prelude::*;

pub(crate) struct Migrator;

#[async_trait::async_trait]
impl MigratorTrait for Migrator {
    fn migrations() -> Vec<Box<dyn MigrationTrait>> {
        vec![
            Box::new(CreateFoundationProbe),
            Box::new(CreateIdentity),
            Box::new(CreateWorkspaceState),
        ]
    }
}

struct CreateFoundationProbe;

impl MigrationName for CreateFoundationProbe {
    fn name(&self) -> &str {
        "m20261208_000001_create_foundation_probe"
    }
}

#[async_trait::async_trait]
impl MigrationTrait for CreateFoundationProbe {
    async fn up(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        manager
            .get_connection()
            .execute_unprepared(
                "CREATE TABLE IF NOT EXISTS foundation_probe (
                    probe_key VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
                    probe_value VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL
                ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
            )
            .await?;
        Ok(())
    }

    async fn down(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        manager
            .get_connection()
            .execute_unprepared("DROP TABLE IF EXISTS foundation_probe")
            .await?;
        Ok(())
    }
}

struct CreateIdentity;

impl MigrationName for CreateIdentity {
    fn name(&self) -> &str {
        "m20261208_000002_create_identity"
    }
}

#[async_trait::async_trait]
impl MigrationTrait for CreateIdentity {
    async fn up(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        let db = manager.get_connection();
        for ddl in include_str!("identity.sql").split(';').map(str::trim) {
            if !ddl.is_empty() {
                db.execute_unprepared(ddl).await?;
            }
        }
        Ok(())
    }

    async fn down(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        let db = manager.get_connection();
        for ddl in [
            "DROP TABLE IF EXISTS auth_challenges",
            "DROP TABLE IF EXISTS login_rate_buckets",
            "DROP TABLE IF EXISTS sessions",
            "DROP TABLE IF EXISTS password_credentials",
            "DROP TABLE IF EXISTS locations",
            "DROP TABLE IF EXISTS memberships",
            "DROP TABLE IF EXISTS accounts",
            "DROP TABLE IF EXISTS organizations",
        ] {
            db.execute_unprepared(ddl).await?;
        }
        Ok(())
    }
}

struct CreateWorkspaceState;

impl MigrationName for CreateWorkspaceState {
    fn name(&self) -> &str {
        "m20261208_000003_create_workspace_state"
    }
}

#[async_trait::async_trait]
impl MigrationTrait for CreateWorkspaceState {
    async fn up(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        let db = manager.get_connection();
        for ddl in include_str!("workspace_state.sql").split(';').map(str::trim) {
            if !ddl.is_empty() {
                db.execute_unprepared(ddl).await?;
            }
        }
        Ok(())
    }

    async fn down(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        manager
            .get_connection()
            .execute_unprepared("DROP TABLE IF EXISTS workspace_states")
            .await?;
        Ok(())
    }
}
