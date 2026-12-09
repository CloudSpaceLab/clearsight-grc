use argon2::{Argon2, PasswordVerifier, password_hash::PasswordHash};
use sea_orm::{ConnectionTrait, DatabaseConnection, DbBackend, Statement, TransactionTrait, Value};
use serde_json::Value as JsonValue;

use crate::identity::hash_password;

/// The preserved application's reference catalogue and starting records. The
/// browser no longer reads this file: it is loaded into MySQL here so that
/// `GET /api/v1/workspace/state` is the only source the application reads from.
const WORKSPACE_SEED: &str = include_str!("../../frontend/assets/seed.json");

/// The organization's branch, department and unit tree, extracted from the
/// preserved `ORG` constant. Records reference these by their business code
/// (`B-HO`, `D-HO-TECH`, …), so the code is the stable identifier the API
/// returns, not the surrogate row id. Ordered parent-before-child.
const LOCATION_SEED: &str = include_str!("locations.json");

#[derive(serde::Deserialize)]
struct SeedLocation {
    id: String,
    kind: String,
    name: String,
    parent: Option<String>,
}

const ACCOUNT: &str = "b72c196c-f51d-40cc-9c7f-02a5708a7b01";
const ORGANIZATION: &str = "b72c196c-f51d-40cc-9c7f-02a5708a7b02";

fn statement(sql: &str, values: impl IntoIterator<Item = Value>) -> Statement {
    Statement::from_sql_and_values(DbBackend::MySql, sql, values)
}

/// The organization name and the acting person, read out of the workspace
/// records themselves.
///
/// The records reference people by display name, not by identifier, so the
/// identity tables must carry the same names the records use. Taking both from
/// one source keeps `organizations.name` and `accounts.display_name` in step
/// with the document instead of introducing a second set of names that no
/// record would resolve against.
struct SeedIdentity {
    organization: String,
    actor: String,
    document: String,
}

fn seed_identity() -> Result<SeedIdentity, &'static str> {
    let document: JsonValue =
        serde_json::from_str(WORKSPACE_SEED).map_err(|_| "The workspace seed is not valid JSON")?;
    let root = document
        .as_object()
        .ok_or("The workspace seed must be a JSON object")?;
    let organization = root
        .get("organization")
        .and_then(JsonValue::as_str)
        .filter(|name| !name.trim().is_empty())
        .ok_or("The workspace seed must name its organization")?
        .to_owned();
    // `people[0]` is the application's acting user, `USR-01`.
    let actor = root
        .get("people")
        .and_then(JsonValue::as_array)
        .and_then(|people| people.first())
        .and_then(JsonValue::as_str)
        .filter(|name| !name.trim().is_empty())
        .ok_or("The workspace seed must list its acting person first")?
        .to_owned();
    Ok(SeedIdentity {
        organization,
        actor,
        document: serde_json::to_string(&document)
            .map_err(|_| "Cannot encode the workspace seed document")?,
    })
}

pub(crate) async fn seed(db: &DatabaseConnection, password: &str) -> Result<(), &'static str> {
    let identity = seed_identity()?;
    let hash = hash_password(password).map_err(|_| "Demo password must be 12–1024 bytes")?;
    let tx = db.begin().await.map_err(|_| "Cannot start demo seed transaction")?;
    for (sql, values) in [
        // Re-seeding realigns the development names with the records, so an
        // existing workspace never shows a person or organization that the
        // records cannot resolve.
        ("INSERT INTO organizations(id,name,status,created_at) VALUES (UUID_TO_BIN(?),?,'active',UTC_TIMESTAMP(6))
          ON DUPLICATE KEY UPDATE name=?",
            vec![ORGANIZATION.into(), identity.organization.clone().into(), identity.organization.clone().into()]),
        ("INSERT INTO accounts(id,email_canonical,display_name,status,verified_at,credential_epoch,created_at)
          VALUES (UUID_TO_BIN(?),'demo@clearsight.test',?,'active',UTC_TIMESTAMP(6),0,UTC_TIMESTAMP(6))
          ON DUPLICATE KEY UPDATE display_name=?",
            vec![ACCOUNT.into(), identity.actor.clone().into(), identity.actor.clone().into()]),
        ("INSERT INTO memberships(id,org_id,account_id,status,created_at) VALUES
          (UUID_TO_BIN(UUID()),UUID_TO_BIN(?),UUID_TO_BIN(?),'active',UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE id=id",
            vec![ORGANIZATION.into(), ACCOUNT.into()]),
        ("INSERT INTO password_credentials(id,account_id,password_hash,changed_at)
          VALUES (UUID_TO_BIN(UUID()),UUID_TO_BIN(?),?,UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE id=id",
            vec![ACCOUNT.into(), hash.into()]),
        // Only the first seed writes the document. Later runs leave the
        // organization's live records untouched.
        ("INSERT INTO workspace_states
            (org_id, state_version, document, created_at, updated_at, updated_by)
          VALUES (UUID_TO_BIN(?), 1, CAST(? AS JSON), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UUID_TO_BIN(?))
          ON DUPLICATE KEY UPDATE state_version=state_version",
            vec![ORGANIZATION.into(), identity.document.into(), ACCOUNT.into()]),
    ] {
        tx.execute_raw(statement(sql, values)).await.map_err(|_| "Cannot seed identity data; apply migrations first")?;
    }
    // Locations are inserted parent-before-child so the self-referencing
    // foreign key resolves. The code carries the identifier the records use.
    let locations: Vec<SeedLocation> =
        serde_json::from_str(LOCATION_SEED).map_err(|_| "The location seed is not valid JSON")?;
    for location in &locations {
        tx.execute_raw(statement(
            "INSERT INTO locations(id,org_id,parent_id,kind,code,name,status)
             SELECT UUID_TO_BIN(UUID()),UUID_TO_BIN(?),
                 (SELECT p.id FROM (SELECT id,org_id,code FROM locations) p
                  WHERE p.org_id=UUID_TO_BIN(?) AND p.code=?),
                 ?,?,?,'active'
             ON DUPLICATE KEY UPDATE name=?, kind=?",
            vec![
                ORGANIZATION.into(),
                ORGANIZATION.into(),
                location.parent.clone().into(),
                location.kind.clone().into(),
                location.id.clone().into(),
                location.name.clone().into(),
                location.name.clone().into(),
                location.kind.clone().into(),
            ],
        ))
        .await
        .map_err(|_| "Cannot seed locations; apply migrations first")?;
    }

    let stored: String = tx.query_one_raw(statement(
        "SELECT c.password_hash FROM accounts a JOIN password_credentials c ON c.account_id=a.id
         WHERE a.id=UUID_TO_BIN(?) AND a.email_canonical='demo@clearsight.test'",
        [ACCOUNT.into()],
    )).await.map_err(|_| "Cannot verify demo credential")?.ok_or("Demo account does not match its reserved identity")?
        .try_get("", "password_hash").map_err(|_| "Cannot read demo credential")?;
    if !PasswordHash::new(&stored).is_ok_and(|stored| Argon2::default().verify_password(password.as_bytes(), &stored).is_ok()) {
        return Err("Demo account already has a different password; seed did not change it");
    }
    tx.commit().await.map_err(|_| "Cannot commit demo seed")
}

#[cfg(test)]
mod tests {
    use super::seed_identity;

    #[test]
    fn the_seed_names_match_the_records_the_application_renders() {
        let identity = seed_identity().expect("the bundled workspace seed is usable");
        assert_eq!(identity.organization, "Meridian Bank");
        assert_eq!(identity.actor, "Amina Bello");
        assert!(identity.document.starts_with('{'));
    }

    #[test]
    fn the_location_seed_is_a_connected_tree_in_parent_before_child_order() {
        let locations: Vec<super::SeedLocation> =
            serde_json::from_str(super::LOCATION_SEED).expect("the location seed is usable");
        assert_eq!(locations.len(), 19);
        let mut seen = std::collections::HashSet::new();
        for location in &locations {
            if let Some(parent) = &location.parent {
                assert!(seen.contains(parent), "{} precedes its parent", location.id);
            }
            assert!(seen.insert(location.id.clone()), "duplicate {}", location.id);
            assert!(matches!(location.kind.as_str(), "branch" | "department" | "unit"));
        }
    }
}
