use anyhow::{Result, ensure};
use clearsight_mysql_proof::{
    start, verify_auth, verify_axum, verify_crud, verify_transactions_and_outbox,
};

#[tokio::main]
async fn main() -> Result<()> {
    let args = std::env::args().skip(1).collect::<Vec<_>>();
    ensure!(
        args.is_empty() || (args.len() == 1 && args[0] == "--loco"),
        "Use --loco or no arguments"
    );
    let use_loco = !args.is_empty();
    let db = start(use_loco).await?;
    verify_crud(&db).await?;
    println!("Create, retrieve, update and delete passed");
    verify_transactions_and_outbox(&db).await?;
    println!("Commit, rollback and outbox locking passed");
    verify_auth(&db).await?;
    println!("Credential, session and password-reset persistence passed");
    verify_axum(&db).await?;
    println!("Axum database health route passed");
    Ok(())
}
