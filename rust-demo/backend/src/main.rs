use std::{env, process::ExitCode};

use clearsight_backend::{Config, connect, maintenance, router};
use tokio::{net::TcpListener, signal};

#[tokio::main]
async fn main() -> ExitCode {
    tracing_subscriber::fmt().json().init();
    match run().await {
        Ok(()) => ExitCode::SUCCESS,
        Err(message) => {
            tracing::error!(%message, "ClearSight command failed");
            ExitCode::FAILURE
        }
    }
}

async fn run() -> Result<(), &'static str> {
    let config = Config::from_env()?;
    let args: Vec<_> = env::args().skip(1).collect();
    let command = match args.as_slice() {
        [] => None,
        [arg] if arg == "migrate" => Some(maintenance::Command::Migrate),
        [arg] if arg == "seed" => Some(maintenance::Command::Seed),
        [arg] if arg == "seed-demo" => Some(maintenance::Command::SeedDemo),
        [arg] if arg == "rollback-test" => Some(maintenance::Command::RollBackTest),
        _ => return Err("Usage: clearsight-backend [migrate|seed|seed-demo|rollback-test]"),
    };
    if let Some(command) = command {
        maintenance::run(&config, command).await?;
        tracing::info!("Database command completed");
        return Ok(());
    }
    config.validate_server_account()?;
    let demo_init = std::path::Path::new(concat!(env!("CARGO_MANIFEST_DIR"), "/.env.demo-init"));
    if config.environment() == clearsight_backend::Environment::Development && demo_init.is_file() {
        // Only an explicit local operator request enables migration and demo seeding.
        maintenance::run(&config, maintenance::Command::Migrate).await?;
        maintenance::run(&config, maintenance::Command::SeedDemo).await?;
        std::fs::remove_file(demo_init).map_err(|_| "Cannot clear the one-time demo initialization request")?;
        tracing::info!("Demo identity initialized");
    }
    #[cfg(unix)]
    let mut terminate = signal::unix::signal(signal::unix::SignalKind::terminate())
        .map_err(|_| "Cannot register the SIGTERM handler")?;
    let db = connect(&config).await?;
    let listener = TcpListener::bind(config.bind_address())
        .await
        .map_err(|_| "Cannot bind APP_HOST and APP_PORT")?;
    tracing::info!(address = %config.bind_address(), "ClearSight listening");
    axum::serve(listener, router(db, &config))
        .with_graceful_shutdown(async move {
            #[cfg(unix)]
            tokio::select! {
                result = signal::ctrl_c() => log_interrupt(result),
                _ = terminate.recv() => tracing::info!("Received SIGTERM"),
            }
            #[cfg(not(unix))]
            log_interrupt(signal::ctrl_c().await);
        })
        .await
        .map_err(|_| "HTTP server stopped unexpectedly")
}

fn log_interrupt(result: std::io::Result<()>) {
    match result {
        Ok(()) => tracing::info!("Received interrupt"),
        Err(_) => tracing::warn!("Cannot listen for interrupts; stopping HTTP server"),
    }
}
