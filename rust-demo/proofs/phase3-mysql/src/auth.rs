use anyhow::{Context, Result, ensure};
use argon2::{
    Argon2,
    password_hash::{PasswordHash, PasswordHasher, PasswordVerifier, SaltString},
};
use rand_core::{OsRng, RngCore};
use sea_orm::{DatabaseConnection, TransactionTrait};
use sha2::{Digest, Sha256};

use crate::{one, write};

fn new_token() -> String {
    let mut bytes = [0u8; 32];
    OsRng.fill_bytes(&mut bytes);
    bytes.iter().map(|byte| format!("{byte:02x}")).collect()
}

fn digest(token: &str) -> String {
    format!("{:x}", Sha256::digest(token.as_bytes()))
}

fn password_hash(password: &str) -> Result<String> {
    let salt = SaltString::generate(&mut OsRng);
    Ok(Argon2::default().hash_password(password.as_bytes(), &salt)?.to_string())
}

async fn verify_password(db: &DatabaseConnection, email: &str, password: &str) -> Result<bool> {
    let account = one(db, "SELECT password_hash FROM p3_accounts WHERE email = ?", [email.into()])
        .await?
        .context("Probe account is missing")?;
    let stored: String = account.try_get("", "password_hash")?;
    ensure!(stored.starts_with("$argon2id$"), "Expected an Argon2id credential");
    Ok(Argon2::default().verify_password(password.as_bytes(), &PasswordHash::new(&stored)?).is_ok())
}

async fn session(db: &DatabaseConnection, email: &str, seconds: i64) -> Result<String> {
    let token = new_token();
    ensure!(write(db, "INSERT INTO p3_sessions (token_hash, email, expires_at)
        VALUES (?, ?, UNIX_TIMESTAMP() + ?)", [digest(&token).into(), email.into(), seconds.into()]).await? == 1);
    Ok(token)
}

async fn session_owner(db: &DatabaseConnection, token: &str) -> Result<Option<String>> {
    one(db, "SELECT email FROM p3_sessions WHERE token_hash = ? AND expires_at > UNIX_TIMESTAMP()",
        [digest(token).into()])
        .await?
        .map(|row| row.try_get("", "email"))
        .transpose()
        .map_err(Into::into)
}

async fn reset_token(db: &DatabaseConnection, email: &str, seconds: i64) -> Result<String> {
    let token = new_token();
    ensure!(write(db, "INSERT INTO p3_resets (token_hash, email, expires_at)
        VALUES (?, ?, UNIX_TIMESTAMP() + ?)", [digest(&token).into(), email.into(), seconds.into()]).await? == 1);
    Ok(token)
}

async fn reset_password(db: &DatabaseConnection, email: &str, token: &str, password: &str) -> Result<bool> {
    let hash = password_hash(password)?;
    let tx = db.begin().await?;
    let consumed = write(
        &tx,
        "UPDATE p3_resets SET consumed_at = UNIX_TIMESTAMP()
        WHERE token_hash = ? AND email = ? AND consumed_at IS NULL AND expires_at > UNIX_TIMESTAMP()",
        [digest(token).into(), email.into()],
    )
    .await?;
    if consumed != 1 {
        tx.rollback().await?;
        return Ok(false);
    }

    ensure!(
        write(&tx, "UPDATE p3_accounts SET password_hash = ? WHERE email = ?", [hash.into(), email.into()]).await? == 1,
        "Reset did not change the expected account"
    );
    write(&tx, "DELETE FROM p3_sessions WHERE email = ?", [email.into()]).await?;
    tx.commit().await?;
    Ok(true)
}

pub async fn verify_auth(db: &DatabaseConnection) -> Result<()> {
    let email = format!("{}@example.invalid", &new_token()[..32]);
    let original = new_token();
    let replacement = new_token();
    let initial_hash = password_hash(&original)?;
    ensure!(write(db, "INSERT INTO p3_accounts (email, password_hash) VALUES (?, ?)",
        [email.as_str().into(), initial_hash.into()]).await? == 1);
    ensure!(verify_password(db, &email, &original).await?);
    ensure!(!verify_password(db, &email, &replacement).await?);

    let token = session(db, &email, 600).await?;
    let expired_session = session(db, &email, -1).await?;
    ensure!(session_owner(db, &token).await?.as_deref() == Some(email.as_str()));
    ensure!(session_owner(db, &expired_session).await?.is_none());

    let expired_reset = reset_token(db, &email, -1).await?;
    ensure!(!reset_password(db, &email, &expired_reset, &replacement).await?);
    let reset = reset_token(db, &email, 600).await?;
    let (first, second) = tokio::try_join!(
        reset_password(db, &email, &reset, &replacement),
        reset_password(db, &email, &reset, &replacement),
    )?;
    ensure!(first ^ second, "Exactly one concurrent reset must consume the token");
    ensure!(verify_password(db, &email, &replacement).await?);
    ensure!(!verify_password(db, &email, &original).await?);
    ensure!(session_owner(db, &token).await?.is_none(), "Reset did not revoke the original session");

    let fresh = session(db, &email, 600).await?;
    ensure!(session_owner(db, &fresh).await?.as_deref() == Some(email.as_str()));
    ensure!(write(db, "DELETE FROM p3_sessions WHERE token_hash = ?", [digest(&fresh).into()]).await? == 1);
    ensure!(session_owner(db, &fresh).await?.is_none(), "Logout left the session active");
    ensure!(write(db, "DELETE FROM p3_accounts WHERE email = ?", [email.as_str().into()]).await? == 1);
    Ok(())
}
