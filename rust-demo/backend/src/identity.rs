use std::sync::Arc;

use argon2::{
    Argon2,
    password_hash::{PasswordHash, PasswordHasher, PasswordVerifier, SaltString},
};
use axum::{
    Extension, Json, Router,
    extract::State,
    http::{HeaderMap, HeaderValue, StatusCode, header},
    response::{IntoResponse, Response},
    routing::{get, post},
};
use rand_core::{OsRng, RngCore};
use sea_orm::{ConnectionTrait, DatabaseConnection, DbBackend, DbErr, Statement, TransactionTrait, Value};
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use subtle::ConstantTimeEq;
use tokio::sync::Semaphore;
use uuid::Uuid;

use crate::api::{ApiError, FieldIssue, TraceId, Validate, ValidatedJson};

#[derive(Clone)]
pub(crate) struct Identity {
    db: DatabaseConnection,
    origin: String,
    password_jobs: Arc<Semaphore>,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase", deny_unknown_fields)]
struct Login {
    email: String,
    password: String,
    organization_id: Option<Uuid>,
}

impl Validate for Login {
    fn validate(&self) -> Result<(), Vec<FieldIssue>> {
        let email = self.email.trim();
        if email.is_empty() || email.len() > 254 || !email.is_ascii()
            || email.bytes().any(|byte| byte.is_ascii_whitespace() || byte.is_ascii_control())
            || !email.split_once('@').is_some_and(|(local, domain)| !local.is_empty() && !domain.is_empty() && !domain.contains('@'))
        {
            return Err(vec![FieldIssue {
                pointer: "/email",
                code: "invalid_email",
                message: "Enter a valid email address",
            }]);
        }
        if self.password.is_empty() || self.password.len() > 1024 {
            return Err(vec![FieldIssue {
                pointer: "/password",
                code: "invalid_password",
                message: "Enter a password of up to 1024 bytes",
            }]);
        }
        Ok(())
    }
}

#[derive(Serialize)]
struct Person {
    id: String,
    name: String,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Session {
    actor: Person,
    organization_id: String,
    idle_expires_at: String,
    absolute_expires_at: String,
    csrf_token: String,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Challenge {
    csrf_token: String,
    expires_at: String,
}

/// A node of the organization's branch / department / unit tree. `id` is the
/// business code the records reference, not the surrogate row id.
#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct Location {
    id: String,
    kind: String,
    name: String,
    parent_id: Option<String>,
}

#[derive(Serialize)]
struct Workspace {
    actor: Person,
    organization: Person,
    locations: Vec<Location>,
}

struct ActiveSession {
    details: Session,
    organization_name: String,
    token: String,
}

fn statement(sql: &str, values: impl IntoIterator<Item = Value>) -> Statement {
    Statement::from_sql_and_values(DbBackend::MySql, sql, values)
}

fn nonce() -> Result<String, ()> {
    let mut bytes = [0u8; 32];
    OsRng.try_fill_bytes(&mut bytes).map_err(|_| ())?;
    Ok(bytes.iter().map(|byte| format!("{byte:02x}")).collect())
}

fn digest(value: &str) -> Vec<u8> {
    Sha256::digest(value.as_bytes()).to_vec()
}

fn csrf(token: &str) -> String {
    let mut hash = Sha256::new();
    hash.update(b"clearsight-csrf:v1:");
    hash.update(token.as_bytes());
    format!("{:x}", hash.finalize())
}

pub(crate) fn hash_password(password: &str) -> Result<String, ()> {
    if !(12..=1024).contains(&password.len()) {
        return Err(());
    }
    let salt = SaltString::generate(&mut OsRng);
    Argon2::default()
        .hash_password(password.as_bytes(), &salt)
        .map(|hash| hash.to_string())
        .map_err(|_| ())
}

fn unauthorized(trace: TraceId) -> ApiError {
    ApiError::new(trace, StatusCode::UNAUTHORIZED, "session_required", "Unauthorized")
}

fn unavailable(trace: TraceId) -> ApiError {
    ApiError::new(trace, StatusCode::SERVICE_UNAVAILABLE, "dependency_unavailable", "Service Unavailable")
}

fn db_error(trace: TraceId, _err: DbErr) -> ApiError {
    tracing::error!("Identity database operation failed");
    unavailable(trace)
}

impl Identity {
    pub(crate) fn new(db: DatabaseConnection, origin: String) -> Self {
        Self { db, origin, password_jobs: Arc::new(Semaphore::new(4)) }
    }

    pub(crate) fn db(&self) -> &DatabaseConnection {
        &self.db
    }

    fn cookie_name(&self, preauth: bool) -> &'static str {
        match (self.origin.starts_with("https:"), preauth) {
            (true, true) => "__Host-clearsight-preauth",
            (true, false) => "__Host-clearsight-session",
            (false, true) => "clearsight-local-preauth",
            (false, false) => "clearsight-local-session",
        }
    }

    fn set_cookie(&self, response: &mut Response, preauth: bool, token: &str, seconds: u64) {
        let secure = if self.origin.starts_with("https:") { "; Secure" } else { "" };
        let name = self.cookie_name(preauth);
        let cookie = format!("{name}={token}; Path=/; Max-Age={seconds}; HttpOnly; SameSite=Strict{secure}");
        response.headers_mut().append(header::SET_COOKIE, HeaderValue::from_str(&cookie).expect("safe cookie"));
    }

    fn cookie<'a>(&self, headers: &'a HeaderMap, preauth: bool) -> Option<&'a str> {
        let name = self.cookie_name(preauth);
        let mut values = headers.get_all(header::COOKIE).iter()
            .filter_map(|header| header.to_str().ok())
            .flat_map(|line| line.split(';'))
            .filter_map(|field| field.trim().split_once('='))
            .filter_map(|(key, value)| (key == name).then_some(value));
        let token = values.next()?;
        (values.next().is_none() && token.len() == 64 && token.bytes().all(|b| b.is_ascii_hexdigit()))
            .then_some(token)
    }

    pub(crate) fn protect(&self, headers: &HeaderMap, token: Option<&str>, trace: TraceId) -> Result<(), ApiError> {
        let origin = headers.get(header::ORIGIN).and_then(|origin| origin.to_str().ok());
        let proof = headers.get("x-csrf-token").and_then(|proof| proof.to_str().ok());
        if origin == Some(self.origin.as_str())
            && token.zip(proof).is_some_and(|(token, proof)| bool::from(csrf(token).as_bytes().ct_eq(proof.as_bytes())))
        {
            return Ok(());
        }
        Err(ApiError::new(trace, StatusCode::FORBIDDEN, "csrf_rejected", "Forbidden"))
    }

    async fn limit_login(&self, email: &str, trace: TraceId) -> Result<(), ApiError> {
        let tx = self.db.begin().await.map_err(|err| db_error(trace, err))?;
        let mut limited = false;
        for (key, limit) in [("local-login-global".to_owned(), 60_u32), (format!("local-login:{email}"), 8)] {
            let key = digest(&key);
            tx.execute_raw(statement(
                "INSERT INTO login_rate_buckets (id, bucket_digest, window_started_at, attempts, expires_at)
                 VALUES (UUID_TO_BIN(UUID()), ?, UTC_TIMESTAMP(6), 1, UTC_TIMESTAMP(6) + INTERVAL 5 MINUTE)
                 ON DUPLICATE KEY UPDATE attempts = IF(expires_at <= UTC_TIMESTAMP(6), 1, LEAST(attempts + 1, 10000)),
                     window_started_at = IF(expires_at <= UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), window_started_at),
                     expires_at = window_started_at + INTERVAL 5 MINUTE",
                [key.clone().into()],
            )).await.map_err(|err| db_error(trace, err))?;
            let row = tx.query_one_raw(statement("SELECT attempts FROM login_rate_buckets WHERE bucket_digest = ?", [key.into()]))
                .await.map_err(|err| db_error(trace, err))?.ok_or_else(|| unavailable(trace))?;
            let attempts: u32 = row.try_get("", "attempts").map_err(|err| db_error(trace, err))?;
            if attempts > limit {
                limited = true;
                break;
            }
        }
        tx.commit().await.map_err(|err| db_error(trace, err))?;
        if limited {
            return Err(ApiError::new(trace, StatusCode::TOO_MANY_REQUESTS, "rate_limited", "Try again later"));
        }
        Ok(())
    }

    async fn active(&self, headers: &HeaderMap, trace: TraceId) -> Result<ActiveSession, ApiError> {
        let token = self.cookie(headers, false).ok_or_else(|| unauthorized(trace))?;
        let key = digest(token);
        // Refresh at most once a minute and never revive an expired or revoked session.
        self.db.execute_raw(statement(
            "UPDATE sessions s JOIN memberships m ON m.id=s.membership_id AND m.org_id=s.org_id
             JOIN accounts a ON a.id=m.account_id JOIN organizations o ON o.id=s.org_id
             SET s.last_seen_at=UTC_TIMESTAMP(6), s.idle_expires_at=LEAST(s.absolute_expires_at,UTC_TIMESTAMP(6)+INTERVAL 30 MINUTE)
             WHERE s.token_digest=? AND s.revoked_at IS NULL AND s.idle_expires_at>UTC_TIMESTAMP(6)
             AND s.absolute_expires_at>UTC_TIMESTAMP(6) AND s.last_seen_at<=UTC_TIMESTAMP(6)-INTERVAL 1 MINUTE
             AND a.credential_epoch=s.credential_epoch AND a.status='active' AND a.verified_at IS NOT NULL
             AND m.status='active' AND o.status='active'",
            [key.clone().into()],
        )).await.map_err(|err| db_error(trace, err))?;
        let row = self.db.query_one_raw(statement(
            "SELECT BIN_TO_UUID(a.id) AS actor_id,a.display_name,BIN_TO_UUID(o.id) AS org_id,o.name AS org_name,
                DATE_FORMAT(s.idle_expires_at,'%Y-%m-%dT%H:%i:%sZ') AS idle_at,
                DATE_FORMAT(s.absolute_expires_at,'%Y-%m-%dT%H:%i:%sZ') AS abs_at
             FROM sessions s JOIN memberships m ON m.id=s.membership_id AND m.org_id=s.org_id
             JOIN accounts a ON a.id=m.account_id JOIN organizations o ON o.id=s.org_id
             WHERE s.token_digest=? AND s.revoked_at IS NULL AND s.idle_expires_at>UTC_TIMESTAMP(6)
             AND s.absolute_expires_at>UTC_TIMESTAMP(6) AND s.credential_epoch=a.credential_epoch
             AND a.status='active' AND a.verified_at IS NOT NULL AND m.status='active' AND o.status='active'",
            [key.into()],
        )).await.map_err(|err| db_error(trace, err))?.ok_or_else(|| unauthorized(trace))?;
        let field = |column| row.try_get::<String>("", column).map_err(|err| db_error(trace, err));
        Ok(ActiveSession {
            details: Session {
                actor: Person { id: field("actor_id")?, name: field("display_name")? },
                organization_id: field("org_id")?,
                idle_expires_at: field("idle_at")?,
                absolute_expires_at: field("abs_at")?,
                csrf_token: csrf(token),
            },
            organization_name: field("org_name")?,
            token: token.to_owned(),
        })
    }
}

pub(crate) struct Authorized {
    pub(crate) org_id: String,
    pub(crate) account_id: String,
    pub(crate) token: String,
}

impl Identity {
    /// Resolves the caller's live session into its server-derived organization
    /// and account. Scope is never taken from the request body or query.
    pub(crate) async fn authorize(
        &self,
        headers: &HeaderMap,
        trace: TraceId,
    ) -> Result<Authorized, ApiError> {
        let active = self.active(headers, trace).await?;
        Ok(Authorized {
            org_id: active.details.organization_id,
            account_id: active.details.actor.id,
            token: active.token,
        })
    }

    /// Cheap liveness check for gating static application pages. It performs no
    /// session refresh and reveals nothing about why a session was rejected.
    pub(crate) async fn signed_in(&self, headers: &HeaderMap) -> bool {
        let Some(token) = self.cookie(headers, false) else {
            return false;
        };
        self.db
            .query_one_raw(statement(
                "SELECT 1 AS present FROM sessions s
                 JOIN memberships m ON m.id=s.membership_id AND m.org_id=s.org_id
                 JOIN accounts a ON a.id=m.account_id JOIN organizations o ON o.id=s.org_id
                 WHERE s.token_digest=? AND s.revoked_at IS NULL
                 AND s.idle_expires_at>UTC_TIMESTAMP(6) AND s.absolute_expires_at>UTC_TIMESTAMP(6)
                 AND s.credential_epoch=a.credential_epoch AND a.status='active'
                 AND a.verified_at IS NOT NULL AND m.status='active' AND o.status='active'",
                [digest(token).into()],
            ))
            .await
            .ok()
            .flatten()
            .is_some()
    }
}

async fn bootstrap(State(auth): State<Identity>, Extension(trace): Extension<TraceId>) -> Result<Response, ApiError> {
    let token = nonce().map_err(|_| unavailable(trace))?;
    auth.db.execute_raw(statement("DELETE FROM auth_challenges WHERE expires_at <= UTC_TIMESTAMP(6) LIMIT 200", []))
        .await.map_err(|err| db_error(trace, err))?;
    auth.db.execute_raw(statement("DELETE FROM login_rate_buckets WHERE expires_at <= UTC_TIMESTAMP(6) LIMIT 200", []))
        .await.map_err(|err| db_error(trace, err))?;
    auth.db.execute_raw(statement("DELETE FROM sessions WHERE absolute_expires_at <= UTC_TIMESTAMP(6) LIMIT 200", []))
        .await.map_err(|err| db_error(trace, err))?;
    auth.db.execute_raw(statement(
        "INSERT INTO auth_challenges (token_digest, expires_at) VALUES (?, UTC_TIMESTAMP(6)+INTERVAL 5 MINUTE)",
        [digest(&token).into()],
    )).await.map_err(|err| db_error(trace, err))?;
    let expires_at = auth.db.query_one_raw(statement(
        "SELECT DATE_FORMAT(expires_at,'%Y-%m-%dT%H:%i:%sZ') AS expires FROM auth_challenges WHERE token_digest=?",
        [digest(&token).into()],
    )).await.map_err(|err| db_error(trace, err))?.ok_or_else(|| unavailable(trace))?
        .try_get("", "expires").map_err(|err| db_error(trace, err))?;
    let mut response = Json(Challenge { csrf_token: csrf(&token), expires_at }).into_response();
    auth.set_cookie(&mut response, true, &token, 300);
    Ok(response)
}

async fn login(
    State(auth): State<Identity>, Extension(trace): Extension<TraceId>, headers: HeaderMap,
    ValidatedJson(input): ValidatedJson<Login>,
) -> Result<Response, ApiError> {
    let challenge = auth.cookie(&headers, true);
    auth.protect(&headers, challenge, trace)?;
    let challenge = challenge.ok_or_else(|| unauthorized(trace))?;
    let consumed = auth.db.execute_raw(statement(
        "DELETE FROM auth_challenges WHERE token_digest=? AND expires_at>UTC_TIMESTAMP(6)",
        [digest(challenge).into()],
    )).await.map_err(|err| db_error(trace, err))?.rows_affected();
    if consumed != 1 {
        return Err(ApiError::new(trace, StatusCode::FORBIDDEN, "csrf_rejected", "Forbidden"));
    }
    let email = input.email.trim().to_ascii_lowercase();
    auth.limit_login(&email, trace).await?;
    let password_slot = auth.password_jobs.clone().try_acquire_owned().map_err(|_| unavailable(trace))?;
    let organization = input.organization_id.map(|id| id.to_string());
    let rows = auth.db.query_all_raw(statement(
        "SELECT BIN_TO_UUID(m.id) AS membership_id, a.credential_epoch,c.password_hash
         FROM accounts a JOIN password_credentials c ON c.account_id=a.id
         JOIN memberships m ON m.account_id=a.id JOIN organizations o ON o.id=m.org_id
         WHERE a.email_canonical=? AND a.status='active' AND a.verified_at IS NOT NULL
         AND m.status='active' AND o.status='active' AND (? IS NULL OR o.id=UUID_TO_BIN(?)) LIMIT 2",
        [email.into(), organization.clone().into(), organization.into()],
    )).await.map_err(|err| db_error(trace, err))?;
    let account = (rows.len()==1).then(|| &rows[0]);
    let stored = account.map(|row| row.try_get::<String>("", "password_hash")).transpose()
        .map_err(|err| db_error(trace, err))?;
    let verified = tokio::task::spawn_blocking(move || {
        let _slot = password_slot;
        if let Some(stored) = stored {
            return PasswordHash::new(&stored).is_ok_and(|hash| Argon2::default().verify_password(input.password.as_bytes(), &hash).is_ok());
        }
        let _ = Argon2::default().hash_password(input.password.as_bytes(), &SaltString::generate(&mut OsRng));
        false
    }).await.map_err(|_| unavailable(trace))?;
    let account = account.filter(|_| verified).ok_or_else(|| unauthorized(trace))?;
    let membership: String = account.try_get("", "membership_id").map_err(|err| db_error(trace, err))?;
    let epoch: u32 = account.try_get("", "credential_epoch").map_err(|err| db_error(trace, err))?;
    let token = nonce().map_err(|_| unavailable(trace))?;
    let tx = auth.db.begin().await.map_err(|err| db_error(trace, err))?;
    if let Some(old) = auth.cookie(&headers, false) {
        tx.execute_raw(statement("UPDATE sessions SET revoked_at=UTC_TIMESTAMP(6) WHERE token_digest=? AND revoked_at IS NULL", [digest(old).into()]))
            .await.map_err(|err| db_error(trace, err))?;
    }
    let inserted = tx.execute_raw(statement(
        "INSERT INTO sessions (id,org_id,membership_id,token_digest,csrf_digest,credential_epoch,
            created_at,last_seen_at,idle_expires_at,absolute_expires_at)
         SELECT UUID_TO_BIN(UUID()),m.org_id,m.id,?,?,a.credential_epoch,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6),
            UTC_TIMESTAMP(6)+INTERVAL 30 MINUTE,UTC_TIMESTAMP(6)+INTERVAL 8 HOUR
         FROM memberships m JOIN accounts a ON a.id=m.account_id JOIN organizations o ON o.id=m.org_id
         WHERE m.id=UUID_TO_BIN(?) AND a.credential_epoch=? AND a.verified_at IS NOT NULL
            AND a.status='active' AND m.status='active' AND o.status='active'",
        [digest(&token).into(), digest(&csrf(&token)).into(), membership.into(), epoch.into()],
    )).await.map_err(|err| db_error(trace, err))?.rows_affected();
    if inserted != 1 {
        return Err(unauthorized(trace));
    }
    tx.commit().await.map_err(|err| db_error(trace, err))?;
    let mut next_headers = HeaderMap::new();
    next_headers.insert(header::COOKIE, HeaderValue::from_str(&format!("{}={token}", auth.cookie_name(false))).expect("safe cookie"));
    let mut response = Json(auth.active(&next_headers, trace).await?.details).into_response();
    auth.set_cookie(&mut response, false, &token, 28800);
    auth.set_cookie(&mut response, true, "", 0);
    Ok(response)
}

async fn session(State(auth): State<Identity>, Extension(trace): Extension<TraceId>, headers: HeaderMap) -> Result<Json<Session>, ApiError> {
    Ok(Json(auth.active(&headers, trace).await?.details))
}

async fn logout(State(auth): State<Identity>, Extension(trace): Extension<TraceId>, headers: HeaderMap) -> Result<Response, ApiError> {
    let active = auth.active(&headers, trace).await?;
    auth.protect(&headers, Some(&active.token), trace)?;
    auth.db.execute_raw(statement("UPDATE sessions SET revoked_at=UTC_TIMESTAMP(6) WHERE token_digest=? AND revoked_at IS NULL",
        [digest(&active.token).into()])).await.map_err(|err| db_error(trace, err))?;
    let mut response = StatusCode::NO_CONTENT.into_response();
    auth.set_cookie(&mut response, false, "", 0);
    Ok(response)
}

async fn workspace(State(auth): State<Identity>, Extension(trace): Extension<TraceId>, headers: HeaderMap) -> Result<Json<Workspace>, ApiError> {
    let active = auth.active(&headers, trace).await?;
    let organization = Person { id: active.details.organization_id, name: active.organization_name };
    // Parents are listed before their children so the client can build the tree
    // in one pass.
    let rows = auth.db.query_all_raw(statement(
        "SELECT l.code AS id, l.kind, l.name, p.code AS parent_id
         FROM locations l LEFT JOIN locations p ON p.id=l.parent_id AND p.org_id=l.org_id
         WHERE l.org_id=UUID_TO_BIN(?) AND l.status='active'
         ORDER BY FIELD(l.kind,'branch','department','unit'), l.code LIMIT 500",
        [organization.id.as_str().into()],
    )).await.map_err(|err| db_error(trace, err))?;
    let locations = rows.into_iter().map(|row| {
        Ok(Location {
            id: row.try_get("", "id")?,
            kind: row.try_get("", "kind")?,
            name: row.try_get("", "name")?,
            parent_id: row.try_get("", "parent_id")?,
        })
    }).collect::<Result<Vec<_>, DbErr>>().map_err(|err| db_error(trace, err))?;
    Ok(Json(Workspace { actor: active.details.actor, organization, locations }))
}

pub(crate) fn router(auth: Identity) -> Router {
    Router::new()
        .route("/api/v1/auth/bootstrap", get(bootstrap))
        .route("/api/v1/auth/session", post(login).get(session).delete(logout))
        .route("/api/v1/me/live-workspace", get(workspace))
        .with_state(auth)
}
