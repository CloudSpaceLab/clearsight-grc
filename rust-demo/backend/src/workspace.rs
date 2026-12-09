//! Server-owned workspace state.
//!
//! The existing vanilla-JS application renders every view from one in-memory
//! state object that the original demo kept in `localStorage`. This module makes
//! MySQL that object's authoritative home: the browser reads it on boot and
//! writes it back under optimistic concurrency, so business records survive
//! sign-out, other devices, application restarts and container restarts.
//!
//! Scope is always derived from the caller's session. The document is opaque to
//! the server: it is stored and returned as data, never interpreted, never used
//! for an authorization decision and never rendered as markup by the backend.

use axum::{
    Extension, Json, Router,
    extract::{DefaultBodyLimit, State},
    http::{HeaderMap, StatusCode},
    routing::get,
};
use sea_orm::{ConnectionTrait, DbBackend, Statement, TransactionTrait, Value};
use serde::{Deserialize, Serialize};
use serde_json::Value as JsonValue;

use crate::{
    api::{ApiError, FieldIssue, TraceId, Validate, ValidatedJson},
    identity::Identity,
};

/// Bounds the stored document. The limit covers the serialized JSON body and is
/// enforced before the request is decoded as well as after, so an oversized
/// document can neither exhaust memory nor reach MySQL.
const MAX_DOCUMENT_BYTES: usize = 4 * 1024 * 1024;

fn statement(sql: &str, values: impl IntoIterator<Item = Value>) -> Statement {
    Statement::from_sql_and_values(DbBackend::MySql, sql, values)
}

fn unavailable(trace: TraceId) -> ApiError {
    ApiError::new(
        trace,
        StatusCode::SERVICE_UNAVAILABLE,
        "dependency_unavailable",
        "Service Unavailable",
    )
}

fn db_error(trace: TraceId, _err: sea_orm::DbErr) -> ApiError {
    tracing::error!("Workspace state database operation failed");
    unavailable(trace)
}

fn conflict(trace: TraceId) -> ApiError {
    ApiError::new(
        trace,
        StatusCode::CONFLICT,
        "state_conflict",
        "Conflict",
    )
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct StateView {
    /// Zero means the organization has no stored document yet.
    version: u64,
    state: Option<JsonValue>,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct SaveResult {
    version: u64,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase", deny_unknown_fields)]
struct SaveState {
    /// The version the browser last read. Zero creates the first document.
    version: u64,
    state: JsonValue,
}

impl Validate for SaveState {
    fn validate(&self) -> Result<(), Vec<FieldIssue>> {
        if !self.state.is_object() {
            return Err(vec![FieldIssue {
                pointer: "/state",
                code: "invalid_state",
                message: "The workspace state must be a JSON object",
            }]);
        }
        let encoded = serde_json::to_string(&self.state).map_or(usize::MAX, |text| text.len());
        if encoded > MAX_DOCUMENT_BYTES {
            return Err(vec![FieldIssue {
                pointer: "/state",
                code: "request_too_large",
                message: "The workspace state is too large to store",
            }]);
        }
        Ok(())
    }
}

async fn read_state(
    State(auth): State<Identity>,
    Extension(trace): Extension<TraceId>,
    headers: HeaderMap,
) -> Result<Json<StateView>, ApiError> {
    let actor = auth.authorize(&headers, trace).await?;
    let row = auth
        .db()
        .query_one_raw(statement(
            "SELECT state_version, CAST(document AS CHAR) AS document
             FROM workspace_states WHERE org_id = UUID_TO_BIN(?)",
            [actor.org_id.into()],
        ))
        .await
        .map_err(|err| db_error(trace, err))?;
    let Some(row) = row else {
        return Ok(Json(StateView { version: 0, state: None }));
    };
    let version: u64 = row
        .try_get("", "state_version")
        .map_err(|err| db_error(trace, err))?;
    // MySQL casts the JSON column to text for the driver; it is already
    // validated JSON because the column type guarantees it.
    let document: String = row
        .try_get("", "document")
        .map_err(|err| db_error(trace, err))?;
    let state = serde_json::from_str(&document).map_err(|_| unavailable(trace))?;
    Ok(Json(StateView { version, state: Some(state) }))
}

async fn write_state(
    State(auth): State<Identity>,
    Extension(trace): Extension<TraceId>,
    headers: HeaderMap,
    ValidatedJson(input): ValidatedJson<SaveState>,
) -> Result<Json<SaveResult>, ApiError> {
    let actor = auth.authorize(&headers, trace).await?;
    auth.protect(&headers, Some(&actor.token), trace)?;
    let document = serde_json::to_string(&input.state).map_err(|_| unavailable(trace))?;

    let tx = auth
        .db()
        .begin()
        .await
        .map_err(|err| db_error(trace, err))?;
    // Compare-and-set on the version the browser read. A losing writer changes
    // no rows and is told to refresh rather than silently overwriting the other
    // session's work.
    let changed = if input.version == 0 {
        tx.execute_raw(statement(
            "INSERT INTO workspace_states
                (org_id, state_version, document, created_at, updated_at, updated_by)
             SELECT o.id, 1, CAST(? AS JSON), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), a.id
             FROM organizations o JOIN accounts a ON a.id = UUID_TO_BIN(?)
             WHERE o.id = UUID_TO_BIN(?)
             ON DUPLICATE KEY UPDATE state_version = state_version",
            [
                document.into(),
                actor.account_id.clone().into(),
                actor.org_id.clone().into(),
            ],
        ))
        .await
        .map_err(|err| db_error(trace, err))?
        .rows_affected()
    } else {
        tx.execute_raw(statement(
            "UPDATE workspace_states
             SET document = CAST(? AS JSON), state_version = state_version + 1,
                 updated_at = UTC_TIMESTAMP(6), updated_by = UUID_TO_BIN(?)
             WHERE org_id = UUID_TO_BIN(?) AND state_version = ?",
            [
                document.into(),
                actor.account_id.clone().into(),
                actor.org_id.clone().into(),
                input.version.into(),
            ],
        ))
        .await
        .map_err(|err| db_error(trace, err))?
        .rows_affected()
    };
    if changed != 1 {
        // `ON DUPLICATE KEY UPDATE state_version = state_version` reports zero
        // affected rows, so a first write that races another one lands here too.
        return Err(conflict(trace));
    }
    let version: u64 = tx
        .query_one_raw(statement(
            "SELECT state_version FROM workspace_states WHERE org_id = UUID_TO_BIN(?)",
            [actor.org_id.into()],
        ))
        .await
        .map_err(|err| db_error(trace, err))?
        .ok_or_else(|| unavailable(trace))?
        .try_get("", "state_version")
        .map_err(|err| db_error(trace, err))?;
    tx.commit().await.map_err(|err| db_error(trace, err))?;
    Ok(Json(SaveResult { version }))
}

pub(crate) fn router(auth: Identity) -> Router {
    Router::new()
        .route(
            "/api/v1/workspace/state",
            get(read_state).put(write_state),
        )
        // Reject an oversized body before it is buffered or decoded.
        .layer(DefaultBodyLimit::max(MAX_DOCUMENT_BYTES + 4096))
        .with_state(auth)
}
