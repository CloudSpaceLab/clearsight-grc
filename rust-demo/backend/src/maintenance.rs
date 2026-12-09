use sea_orm::{ConnectionTrait, DbBackend, Statement};
use sea_orm_migration::MigratorTrait;

use crate::{Config, Environment, connect, migration::Migrator};

pub enum Command {
    Migrate,
    RollBackTest,
    Seed,
    SeedDemo,
}

pub async fn run(config: &Config, command: Command) -> Result<(), &'static str> {
    if matches!(command, Command::RollBackTest) && config.environment() != Environment::Test {
        return Err("Migration rollback is restricted to isolated testing");
    }
    if matches!(command, Command::SeedDemo) && config.environment() != Environment::Development {
        return Err("Demo account seeding is for development only");
    }
    let db = connect(config).await?;
    match command {
        Command::Migrate => Migrator::up(&db, None)
            .await
            .map_err(|_| {
                "Foundation migration failed. Inspect the migration ledger and table definition."
            }),
        Command::RollBackTest => Migrator::down(&db, Some(1))
            .await
            .map_err(|_| "Isolated test migration rollback failed"),
        Command::SeedDemo => {
            let password = std::fs::read_to_string(concat!(env!("CARGO_MANIFEST_DIR"), "/.env.demo-login"))
                .map_err(|_| "Generate the private demo password with scripts/init_demo_login.py")?;
            crate::demo_seed::seed(&db, password.trim_end()).await
        }
        Command::Seed => {
            db.execute_raw(Statement::from_sql_and_values(
                DbBackend::MySql,
                "INSERT INTO foundation_probe (probe_key, probe_value) VALUES (?, ?)
                 ON DUPLICATE KEY UPDATE probe_key = probe_key",
                ["smoke".into(), "synthetic-v1".into()],
            ))
            .await
            .map_err(|_| "Synthetic seed failed. Apply the foundation migration first.")?;
            Ok(())
        }
    }
}
