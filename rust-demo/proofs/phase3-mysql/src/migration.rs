use sea_orm_migration::prelude::*;

pub struct Migrator;

#[async_trait::async_trait]
impl MigratorTrait for Migrator {
    fn migrations() -> Vec<Box<dyn MigrationTrait>> {
        vec![Box::new(CreateProbeTables)]
    }
}

struct CreateProbeTables;

impl MigrationName for CreateProbeTables {
    fn name(&self) -> &str {
        "m20261207_000001_create_phase3_probe_tables"
    }
}

#[async_trait::async_trait]
impl MigrationTrait for CreateProbeTables {
    async fn up(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        let db = manager.get_connection();
        for ddl in [
            "CREATE TABLE IF NOT EXISTS p3_records (
                id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
                label VARCHAR(120) NOT NULL
            ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
            "CREATE TABLE IF NOT EXISTS p3_accounts (
                email VARCHAR(254) NOT NULL PRIMARY KEY,
                password_hash VARCHAR(255) NOT NULL
            ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
            "CREATE TABLE IF NOT EXISTS p3_sessions (
                token_hash CHAR(64) CHARACTER SET ascii NOT NULL PRIMARY KEY,
                email VARCHAR(254) NOT NULL,
                expires_at BIGINT NOT NULL,
                INDEX p3_sessions_email (email),
                FOREIGN KEY (email) REFERENCES p3_accounts(email) ON DELETE CASCADE
            ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
            "CREATE TABLE IF NOT EXISTS p3_resets (
                token_hash CHAR(64) CHARACTER SET ascii NOT NULL PRIMARY KEY,
                email VARCHAR(254) NOT NULL,
                expires_at BIGINT NOT NULL,
                consumed_at BIGINT NULL,
                FOREIGN KEY (email) REFERENCES p3_accounts(email) ON DELETE CASCADE
            ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
            "CREATE TABLE IF NOT EXISTS p3_outbox (
                record_id BIGINT NOT NULL PRIMARY KEY,
                completed_at BIGINT NULL,
                FOREIGN KEY (record_id) REFERENCES p3_records(id) ON DELETE CASCADE
            ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
        ] {
            db.execute_unprepared(ddl).await?;
        }
        Ok(())
    }

    async fn down(&self, manager: &SchemaManager) -> Result<(), DbErr> {
        let db = manager.get_connection();
        for ddl in [
            "DROP TABLE IF EXISTS p3_outbox",
            "DROP TABLE IF EXISTS p3_resets",
            "DROP TABLE IF EXISTS p3_sessions",
            "DROP TABLE IF EXISTS p3_accounts",
            "DROP TABLE IF EXISTS p3_records",
        ] {
            db.execute_unprepared(ddl).await?;
        }
        Ok(())
    }
}
