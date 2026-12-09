-- ClearSight Phase 4 schema specification. Target MySQL 8.4 / InnoDB.
-- Design artifact. Translate to ordered SeaORM migrations after the Phase 3 gate.
-- Apply to a dedicated empty schema selected by deployment configuration.
-- UTC connection handling and strict SQL mode are infrastructure requirements.

-- M01 · Organization, scope and integrity
CREATE TABLE `organizations` (
  `id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  KEY (`status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `accounts` (
  `id` BINARY(16) NOT NULL,
  `email_canonical` VARCHAR(254) NOT NULL,
  `display_name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `verified_at` DATETIME(6) NULL,
  `credential_epoch` INT UNSIGNED NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`email_canonical`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `memberships` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `account_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`),
  UNIQUE KEY (`org_id`, `account_id`),
  KEY (`org_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `locations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `parent_id` BINARY(16) NULL,
  `kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `parent_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `code`),
  KEY (`org_id`, `parent_id`, `status`, `id`),
  CHECK (parent_id IS NULL OR parent_id <> id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `location_paths` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `ancestor_id` BINARY(16) NOT NULL,
  `descendant_id` BINARY(16) NOT NULL,
  `depth` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `ancestor_id`) REFERENCES `locations` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `descendant_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `ancestor_id`, `descendant_id`),
  KEY (`org_id`, `descendant_id`, `ancestor_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `subjects` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  `created_by` BINARY(16) NOT NULL,
  `state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  `created_at` DATETIME(6) NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `created_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `kind`, `location_id`, `state`, `updated_at`, `id`),
  KEY (`org_id`, `kind`, `state`, `updated_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `legacy_source_keys` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `subject_id` BINARY(16) NOT NULL,
  `source_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `legacy_key` VARCHAR(160) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `source_kind`, `legacy_key`),
  KEY (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `subject_scopes` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `subject_id` BINARY(16) NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `subject_id`, `location_id`),
  KEY (`org_id`, `location_id`, `subject_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `subject_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `subject_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `snapshot` JSON NOT NULL,
  `sha256` BINARY(32) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `subject_id`, `revision`),
  UNIQUE KEY (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `record_links` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `target_subject_id` BINARY(16) NOT NULL,
  `relation` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `context_revision_id` BINARY(16) NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `target_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `context_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `source_subject_id`, `target_subject_id`, `relation`),
  KEY (`org_id`, `target_subject_id`, `relation`, `source_subject_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `audit_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NULL,
  `subject_id` BINARY(16) NULL,
  `source_revision_id` BINARY(16) NULL,
  `event_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `request_id` VARCHAR(64) NOT NULL,
  `operation` VARCHAR(100) NOT NULL,
  `diff` JSON NULL,
  `occurred_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  KEY (`org_id`, `subject_id`, `occurred_at`, `id`),
  KEY (`org_id`, `actor_id`, `occurred_at`, `id`),
  KEY (`org_id`, `occurred_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `security_events` (
  `id` BINARY(16) NOT NULL,
  `account_id` BINARY(16) NULL,
  `org_id` BINARY(16) NULL,
  `event_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `request_id` VARCHAR(64) NOT NULL,
  `context` JSON NULL,
  `occurred_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  KEY (`account_id`, `occurred_at`, `id`),
  KEY (`occurred_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `idempotency_keys` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `operation` VARCHAR(100) NOT NULL,
  `key_digest` BINARY(32) NOT NULL,
  `request_digest` BINARY(32) NOT NULL,
  `response_code` INT UNSIGNED NULL,
  `response_ref` BINARY(16) NULL,
  `response_payload` JSON NULL,
  `expires_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `response_ref`) REFERENCES `subjects` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `actor_id`, `operation`, `key_digest`),
  KEY (`org_id`, `expires_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `outbox_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `subject_id` BINARY(16) NULL,
  `source_revision_id` BINARY(16) NULL,
  `event_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `dedupe_key` BINARY(32) NOT NULL,
  `payload` JSON NOT NULL,
  `state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `available_at` DATETIME(6) NOT NULL,
  `lease_token` BINARY(16) NULL,
  `lease_until` DATETIME(6) NULL,
  `attempt_count` INT UNSIGNED NOT NULL,
  `completed_at` DATETIME(6) NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dedupe_key`),
  KEY (`state`, `available_at`, `id`),
  KEY (`state`, `lease_until`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M01 · Organization, scope and integrity
CREATE TABLE `reference_codes` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `family` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `label` VARCHAR(160) NOT NULL,
  `valid_from` DATE NOT NULL,
  `valid_until` DATE NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`org_id`, `family`, `code`, `valid_from`),
  KEY (`org_id`, `family`, `valid_until`, `id`),
  CHECK (valid_until IS NULL OR valid_until >= valid_from)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `password_credentials` (
  `id` BINARY(16) NOT NULL,
  `account_id` BINARY(16) NOT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `changed_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`),
  UNIQUE KEY (`account_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `sessions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `membership_id` BINARY(16) NOT NULL,
  `token_digest` BINARY(32) NOT NULL,
  `csrf_digest` BINARY(32) NOT NULL,
  `credential_epoch` INT UNSIGNED NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  `last_seen_at` DATETIME(6) NOT NULL,
  `idle_expires_at` DATETIME(6) NOT NULL,
  `absolute_expires_at` DATETIME(6) NOT NULL,
  `revoked_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `membership_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `token_digest`),
  KEY (`org_id`, `membership_id`, `revoked_at`, `id`),
  KEY (`absolute_expires_at`, `id`),
  CHECK (created_at <= idle_expires_at AND idle_expires_at <= absolute_expires_at)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `account_tokens` (
  `id` BINARY(16) NOT NULL,
  `account_id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NULL,
  `purpose` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `digest` BINARY(32) NOT NULL,
  `expires_at` DATETIME(6) NOT NULL,
  `consumed_at` DATETIME(6) NULL,
  `revoked_at` DATETIME(6) NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`digest`),
  KEY (`account_id`, `purpose`, `expires_at`, `id`),
  KEY (`expires_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `invitations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `email_canonical` VARCHAR(254) NOT NULL,
  `invited_by` BINARY(16) NOT NULL,
  `token_digest` BINARY(32) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `expires_at` DATETIME(6) NOT NULL,
  `accepted_by` BINARY(16) NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `invited_by`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `accepted_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `email_canonical`, `status`, `expires_at`, `id`),
  UNIQUE KEY (`org_id`, `token_digest`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `login_rate_buckets` (
  `id` BINARY(16) NOT NULL,
  `bucket_digest` BINARY(32) NOT NULL,
  `window_started_at` DATETIME(6) NOT NULL,
  `attempts` INT UNSIGNED NOT NULL,
  `blocked_until` DATETIME(6) NULL,
  `expires_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`bucket_digest`),
  KEY (`expires_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `roles` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `system_owned` TINYINT(1) NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`org_id`, `code`),
  KEY (`org_id`, `status`, `name`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `role_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `role_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `description` TEXT NOT NULL,
  `scope_root_id` BINARY(16) NULL,
  `descendants` TINYINT(1) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `role_id`) REFERENCES `roles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `scope_root_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `role_id`, `revision`),
  UNIQUE KEY (`org_id`, `role_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `role_heads` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `role_id` BINARY(16) NOT NULL,
  `active_revision_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `role_id`) REFERENCES `roles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `active_revision_id`) REFERENCES `role_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `role_id`),
  FOREIGN KEY (`org_id`, `role_id`, `active_revision_id`) REFERENCES `role_revisions` (`org_id`, `role_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `role_rules` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `role_revision_id` BINARY(16) NOT NULL,
  `capability` VARCHAR(96) NOT NULL,
  `effect` ENUM('allow','deny') NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `role_revision_id`) REFERENCES `role_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `role_revision_id`, `capability`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `role_assignments` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `membership_id` BINARY(16) NOT NULL,
  `role_id` BINARY(16) NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  `starts_on` DATE NOT NULL,
  `ends_on` DATE NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `review_due` DATE NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `membership_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `role_id`) REFERENCES `roles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `membership_id`, `role_id`, `location_id`, `starts_on`),
  KEY (`org_id`, `membership_id`, `status`, `starts_on`, `ends_on`, `id`),
  CHECK (ends_on IS NULL OR ends_on >= starts_on)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `direct_access_rules` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `membership_id` BINARY(16) NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  `capability` VARCHAR(96) NOT NULL,
  `effect` ENUM('allow','deny') NOT NULL,
  `starts_on` DATE NOT NULL,
  `ends_on` DATE NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `membership_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  KEY (`org_id`, `membership_id`, `capability`, `status`, `starts_on`, `id`),
  CHECK (ends_on IS NULL OR ends_on >= starts_on)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `access_change_requests` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `request_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `role_id` BINARY(16) NULL,
  `assignment_id` BINARY(16) NULL,
  `direct_rule_id` BINARY(16) NULL,
  `reviewer_id` BINARY(16) NULL,
  `base_revision` INT UNSIGNED NULL,
  `proposal` JSON NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `submitted_at` DATETIME(6) NOT NULL,
  `decided_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `role_id`) REFERENCES `roles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `assignment_id`) REFERENCES `role_assignments` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `direct_rule_id`) REFERENCES `direct_access_rules` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `submitted_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `access_change_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `request_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `request_id`) REFERENCES `access_change_requests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `request_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M02 · Authentication and access
CREATE TABLE `user_workspace_preferences` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `membership_id` BINARY(16) NOT NULL,
  `lens` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `settings` JSON NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `membership_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `membership_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `frameworks` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `description` TEXT NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`org_id`, `code`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `framework_editions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `framework_id` BINARY(16) NOT NULL,
  `edition` VARCHAR(64) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `source_reference` VARCHAR(500) NOT NULL,
  `published_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `framework_id`) REFERENCES `frameworks` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `framework_id`, `edition`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `requirements` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `edition_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `heading` VARCHAR(200) NOT NULL,
  `source_text` TEXT NOT NULL,
  `section` VARCHAR(160) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `edition_id`) REFERENCES `framework_editions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `edition_id`, `code`),
  KEY (`org_id`, `edition_id`, `position`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `questions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `edition_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `definition` JSON NOT NULL,
  `answer_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `edition_id`) REFERENCES `framework_editions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `edition_id`, `code`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `requirement_questions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `requirement_id` BINARY(16) NOT NULL,
  `question_id` BINARY(16) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `requirement_id`) REFERENCES `requirements` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `question_id`) REFERENCES `questions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `requirement_id`, `question_id`),
  KEY (`org_id`, `requirement_id`, `position`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `programs` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `edition_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `due_on` DATE NULL,
  `cadence` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `adoption_step` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `edition_id`) REFERENCES `framework_editions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `due_on`, `id`),
  KEY (`org_id`, `status`, `name`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `program_targets` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `program_id` BINARY(16) NOT NULL,
  `target_subject_id` BINARY(16) NULL,
  `location_id` BINARY(16) NOT NULL,
  `target_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `label` VARCHAR(160) NOT NULL,
  `target_key` VARCHAR(96) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `program_id`) REFERENCES `programs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `target_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `program_id`, `target_key`),
  UNIQUE KEY (`org_id`, `program_id`, `id`),
  KEY (`org_id`, `location_id`, `program_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `program_requirements` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `program_id` BINARY(16) NOT NULL,
  `requirement_id` BINARY(16) NOT NULL,
  `applicability` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `exclusion_reason` TEXT NULL,
  `tailored_text` TEXT NULL,
  `owner_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `program_id`) REFERENCES `programs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `requirement_id`) REFERENCES `requirements` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `program_id`, `requirement_id`),
  UNIQUE KEY (`org_id`, `program_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `program_question_policies` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `program_id` BINARY(16) NOT NULL,
  `question_id` BINARY(16) NOT NULL,
  `required_evidence` TINYINT(1) NOT NULL,
  `fresh_days` INT UNSIGNED NULL,
  `verification_config` JSON NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `program_id`) REFERENCES `programs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `question_id`) REFERENCES `questions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `program_id`, `question_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `requirement_evaluations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `program_id` BINARY(16) NOT NULL,
  `program_target_id` BINARY(16) NOT NULL,
  `program_requirement_id` BINARY(16) NOT NULL,
  `source_subject_revision_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `program_id`) REFERENCES `programs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `program_target_id`) REFERENCES `program_targets` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `program_requirement_id`) REFERENCES `program_requirements` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `program_target_id`, `program_requirement_id`, `decided_at`, `id`),
  FOREIGN KEY (`org_id`, `program_id`, `program_target_id`) REFERENCES `program_targets` (`org_id`, `program_id`, `id`),
  FOREIGN KEY (`org_id`, `program_id`, `program_requirement_id`) REFERENCES `program_requirements` (`org_id`, `program_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `forms` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `description` TEXT NOT NULL,
  `mode` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  KEY (`org_id`, `status`, `name`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `form_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `form_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `definition_digest` BINARY(32) NULL,
  `settings` JSON NOT NULL,
  `published_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `form_id`) REFERENCES `forms` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `form_id`, `revision`),
  UNIQUE KEY (`org_id`, `form_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `form_heads` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `form_id` BINARY(16) NOT NULL,
  `active_revision_id` BINARY(16) NULL,
  `draft_revision_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `form_id`) REFERENCES `forms` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `active_revision_id`) REFERENCES `form_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `draft_revision_id`) REFERENCES `form_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `form_id`),
  FOREIGN KEY (`org_id`, `form_id`, `active_revision_id`) REFERENCES `form_revisions` (`org_id`, `form_id`, `id`),
  FOREIGN KEY (`org_id`, `form_id`, `draft_revision_id`) REFERENCES `form_revisions` (`org_id`, `form_id`, `id`),
  CHECK (active_revision_id IS NULL OR draft_revision_id IS NULL OR active_revision_id <> draft_revision_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M03 · Frameworks, programs and forms
CREATE TABLE `form_fields` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `form_revision_id` BINARY(16) NOT NULL,
  `field_key` VARCHAR(96) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `value_type` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `mode` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `required` TINYINT(1) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  `definition` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `form_revision_id`) REFERENCES `form_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `form_revision_id`, `field_key`),
  KEY (`org_id`, `form_revision_id`, `position`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `external_contacts` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `display_name` VARCHAR(160) NOT NULL,
  `organization_name` VARCHAR(160) NOT NULL,
  `email` VARCHAR(254) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  KEY (`org_id`, `email`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `assessment_assignments` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `program_target_id` BINARY(16) NOT NULL,
  `form_revision_id` BINARY(16) NULL,
  `respondent_id` BINARY(16) NULL,
  `external_contact_id` BINARY(16) NULL,
  `coordinator_id` BINARY(16) NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `due_on` DATE NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `program_target_id`) REFERENCES `program_targets` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `form_revision_id`) REFERENCES `form_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `respondent_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `external_contact_id`) REFERENCES `external_contacts` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `coordinator_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `respondent_id`, `status`, `due_on`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `due_on`, `id`),
  CHECK ((respondent_id IS NULL) <> (external_contact_id IS NULL)),
  CHECK (external_contact_id IS NULL OR coordinator_id IS NOT NULL),
  CHECK (reviewer_id <> respondent_id AND (coordinator_id IS NULL OR reviewer_id <> coordinator_id) OR respondent_id IS NULL AND reviewer_id <> coordinator_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `assessment_cycles` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `assignment_id` BINARY(16) NOT NULL,
  `cycle_no` INT UNSIGNED NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `draft_version` INT UNSIGNED NOT NULL,
  `draft_answers` JSON NOT NULL,
  `opened_at` DATETIME(6) NOT NULL,
  `previous_cycle_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `assignment_id`) REFERENCES `assessment_assignments` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `previous_cycle_id`) REFERENCES `assessment_cycles` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `assignment_id`, `cycle_no`),
  UNIQUE KEY (`org_id`, `assignment_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `assessment_submissions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `submitted_by` BINARY(16) NOT NULL,
  `submitted_at` DATETIME(6) NOT NULL,
  `answers` JSON NOT NULL,
  `digest` BINARY(32) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `assessment_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `submitted_by`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `cycle_id`),
  UNIQUE KEY (`org_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `assessment_reviews` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `submission_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `submission_id`) REFERENCES `assessment_submissions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `submission_id`),
  KEY (`org_id`, `reviewer_id`, `decided_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `external_requests` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `assignment_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `manifest` JSON NOT NULL,
  `manifest_digest` BINARY(32) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `expires_at` DATETIME(6) NOT NULL,
  `issued_at` DATETIME(6) NULL,
  `previous_request_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `assignment_id`) REFERENCES `assessment_assignments` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `assessment_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `previous_request_id`) REFERENCES `external_requests` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `manifest_digest`),
  KEY (`org_id`, `cycle_id`, `status`, `expires_at`, `id`),
  FOREIGN KEY (`org_id`, `assignment_id`, `cycle_id`) REFERENCES `assessment_cycles` (`org_id`, `assignment_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M04 · Assessment and external exchange
CREATE TABLE `external_receipts` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `request_id` BINARY(16) NOT NULL,
  `recipient_digest` BINARY(32) NOT NULL,
  `envelope` JSON NOT NULL,
  `imported_by` BINARY(16) NOT NULL,
  `capture_reference` VARCHAR(500) NOT NULL,
  `received_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `request_id`) REFERENCES `external_requests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `imported_by`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `request_id`),
  UNIQUE KEY (`org_id`, `recipient_digest`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `file_objects` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `object_key` VARBINARY(512) NOT NULL,
  `sha256` BINARY(32) NOT NULL,
  `size_bytes` BIGINT UNSIGNED NOT NULL,
  `mime` VARCHAR(127) NOT NULL,
  `storage_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `scan_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`org_id`, `object_key`),
  KEY (`org_id`, `storage_state`, `created_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `file_uploads` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `file_object_id` BINARY(16) NULL,
  `expected_size` BIGINT UNSIGNED NOT NULL,
  `expected_digest` BINARY(32) NULL,
  `expires_at` DATETIME(6) NOT NULL,
  `state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `file_object_id`) REFERENCES `file_objects` (`org_id`, `id`),
  KEY (`org_id`, `actor_id`, `state`, `created_at`, `id`),
  KEY (`org_id`, `state`, `expires_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `document_folders` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `parent_id` BINARY(16) NULL,
  `folder_key` VARCHAR(96) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `parent_id`) REFERENCES `document_folders` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `folder_key`),
  KEY (`org_id`, `parent_id`, `name`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `documents` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `folder_id` BINARY(16) NULL,
  `title` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `audience` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `classification` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `review_on` DATE NULL,
  `valid_until` DATE NULL,
  `archived_at` DATETIME(6) NULL,
  `head_version_no` INT UNSIGNED NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `folder_id`) REFERENCES `document_folders` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `folder_id`, `archived_at`, `title`, `id`),
  KEY (`org_id`, `owner_id`, `archived_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `document_versions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `document_id` BINARY(16) NOT NULL,
  `version_no` INT UNSIGNED NOT NULL,
  `file_object_id` BINARY(16) NOT NULL,
  `original_name` VARCHAR(255) NOT NULL,
  `created_by` BINARY(16) NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  `note` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `document_id`) REFERENCES `documents` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `file_object_id`) REFERENCES `file_objects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `created_by`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `document_id`, `version_no`),
  UNIQUE KEY (`org_id`, `document_id`, `id`),
  KEY (`org_id`, `file_object_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `external_request_files` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `request_id` BINARY(16) NOT NULL,
  `document_version_id` BINARY(16) NOT NULL,
  `relation` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `request_id`) REFERENCES `external_requests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `document_version_id`) REFERENCES `document_versions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `request_id`, `document_version_id`, `relation`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `document_tags` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `document_id` BINARY(16) NOT NULL,
  `tag` VARCHAR(96) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `document_id`) REFERENCES `documents` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `document_id`, `tag`),
  KEY (`org_id`, `tag`, `document_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `document_metadata_changes` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `document_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `metadata_before` JSON NOT NULL,
  `metadata_after` JSON NOT NULL,
  `reason` TEXT NOT NULL,
  `changed_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `document_id`) REFERENCES `documents` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `document_id`, `changed_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `document_links` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `document_version_id` BINARY(16) NOT NULL,
  `subject_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NULL,
  `context_key` VARCHAR(160) NOT NULL,
  `relation` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `linked_by` BINARY(16) NOT NULL,
  `linked_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `document_version_id`) REFERENCES `document_versions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `linked_by`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `document_version_id`, `subject_id`, `context_key`, `relation`),
  KEY (`org_id`, `subject_id`, `relation`, `id`),
  FOREIGN KEY (`org_id`, `subject_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `evidence_reviews` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `document_link_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `observed_on` DATE NULL,
  `expires_on` DATE NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `document_link_id`) REFERENCES `document_links` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `document_link_id`),
  KEY (`org_id`, `reviewer_id`, `status`, `expires_on`, `id`),
  CHECK (expires_on IS NULL OR observed_on IS NULL OR expires_on >= observed_on)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `evidence_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `evidence_review_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `result` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `evidence_review_id`) REFERENCES `evidence_reviews` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `evidence_review_id`, `decided_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `approval_requests` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `requester_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `due_on` DATE NOT NULL,
  `reason` TEXT NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `requester_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `due_on`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`),
  CHECK (requester_id <> reviewer_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `approval_snapshot_items` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `approval_id` BINARY(16) NOT NULL,
  `document_version_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `approval_id`) REFERENCES `approval_requests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `document_version_id`) REFERENCES `document_versions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `approval_id`, `document_version_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `approval_steps` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `approval_id` BINARY(16) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `step_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `approval_id`) REFERENCES `approval_requests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `approval_id`, `position`),
  KEY (`org_id`, `reviewer_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M05 · Documents and approvals
CREATE TABLE `approval_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `step_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `step_id`) REFERENCES `approval_steps` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `step_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M06 · Vendor lifecycle
CREATE TABLE `vendors` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `legal_name` VARCHAR(200) NOT NULL,
  `registration_ref` VARCHAR(128) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  KEY (`org_id`, `legal_name`, `id`),
  KEY (`org_id`, `registration_ref`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M06 · Vendor lifecycle
CREATE TABLE `engagements` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `vendor_id` BINARY(16) NOT NULL,
  `service_name` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `criticality` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `review_due` DATE NULL,
  `data_context` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `vendor_id`) REFERENCES `vendors` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `vendor_id`, `status`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `review_due`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M06 · Vendor lifecycle
CREATE TABLE `vendor_dossiers` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `engagement_id` BINARY(16) NULL,
  `external_contact_id` BINARY(16) NULL,
  `preparer_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NULL,
  `reviewer_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `intake_data` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `engagement_id`) REFERENCES `engagements` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `external_contact_id`) REFERENCES `external_contacts` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `preparer_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `engagement_id`, `status`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M06 · Vendor lifecycle
CREATE TABLE `vendor_diligence_items` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `dossier_id` BINARY(16) NOT NULL,
  `item_key` VARCHAR(96) NOT NULL,
  `kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `required` TINYINT(1) NOT NULL,
  `reason` TEXT NULL,
  `assignment_id` BINARY(16) NULL,
  `document_version_id` BINARY(16) NULL,
  `approval_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `dossier_id`) REFERENCES `vendor_dossiers` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `assignment_id`) REFERENCES `assessment_assignments` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `document_version_id`) REFERENCES `document_versions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `approval_id`) REFERENCES `approval_requests` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dossier_id`, `item_key`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M06 · Vendor lifecycle
CREATE TABLE `vendor_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `engagement_id` BINARY(16) NULL,
  `dossier_id` BINARY(16) NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `decider_id` BINARY(16) NOT NULL,
  `decision_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `engagement_id`) REFERENCES `engagements` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `dossier_id`) REFERENCES `vendor_dossiers` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `decider_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `engagement_id`, `decided_at`, `id`),
  KEY (`org_id`, `dossier_id`, `decided_at`, `id`),
  CHECK (engagement_id IS NOT NULL OR dossier_id IS NOT NULL)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `risks` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `taxonomy_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `inherent_likelihood` INT UNSIGNED NULL,
  `inherent_impact` INT UNSIGNED NULL,
  `residual_likelihood` INT UNSIGNED NULL,
  `residual_impact` INT UNSIGNED NULL,
  `appetite_score` INT UNSIGNED NULL,
  `description` TEXT NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `id`),
  KEY (`org_id`, `taxonomy_code`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `controls` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `objective` TEXT NOT NULL,
  `control_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `frequency` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `risk_control_links` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `risk_id` BINARY(16) NOT NULL,
  `control_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `risk_id`) REFERENCES `risks` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `control_id`) REFERENCES `controls` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `risk_id`, `control_id`),
  KEY (`org_id`, `control_id`, `risk_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `control_requirement_links` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `control_id` BINARY(16) NOT NULL,
  `program_requirement_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `control_id`) REFERENCES `controls` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `program_requirement_id`) REFERENCES `program_requirements` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `control_id`, `program_requirement_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `control_tests` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `control_id` BINARY(16) NOT NULL,
  `tester_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `test_on` DATE NULL,
  `result` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `notes` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `control_id`) REFERENCES `controls` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `tester_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `control_id`, `status`, `test_on`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `id`),
  CHECK (reviewer_id IS NULL OR reviewer_id <> tester_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `control_test_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `test_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `test_id`) REFERENCES `control_tests` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `test_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `rcsa_cycles` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `period` VARCHAR(32) NOT NULL,
  `opens_on` DATE NOT NULL,
  `due_on` DATE NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `status`, `due_on`, `id`),
  CHECK (due_on >= opens_on)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `rcsa_reviews` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `risk_id` BINARY(16) NOT NULL,
  `preparer_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `scoring` JSON NOT NULL,
  `rationale` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `rcsa_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `risk_id`) REFERENCES `risks` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `preparer_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `cycle_id`, `risk_id`),
  KEY (`org_id`, `reviewer_id`, `status`, `id`),
  CHECK (preparer_id <> reviewer_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M07 · Operational risk, controls and RCSA
CREATE TABLE `rcsa_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `review_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `review_id`) REFERENCES `rcsa_reviews` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `review_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `indicators` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `unit_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `code`),
  KEY (`org_id`, `owner_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `indicator_thresholds` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `indicator_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `definition` JSON NOT NULL,
  `effective_on` DATE NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `indicator_id`) REFERENCES `indicators` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `indicator_id`, `revision`),
  KEY (`org_id`, `indicator_id`, `effective_on`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `indicator_observations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `indicator_id` BINARY(16) NOT NULL,
  `threshold_id` BINARY(16) NOT NULL,
  `observation_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `value` DECIMAL(24,8) NULL,
  `observed_on` DATE NOT NULL,
  `source_revision_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `indicator_id`) REFERENCES `indicators` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `threshold_id`) REFERENCES `indicator_thresholds` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  KEY (`org_id`, `indicator_id`, `observed_on`, `id`),
  CHECK (observation_state = 'value' OR value IS NULL)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_questions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `name` VARCHAR(200) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  UNIQUE KEY (`org_id`, `code`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_question_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `question_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `definition` JSON NOT NULL,
  `effective_on` DATE NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `question_id`) REFERENCES `kri_questions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `question_id`, `revision`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_cycles` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `period` VARCHAR(7) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `due_on` DATE NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `period`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_cycle_questions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `question_revision_id` BINARY(16) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `kri_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `question_revision_id`) REFERENCES `kri_question_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `cycle_id`, `question_revision_id`),
  KEY (`org_id`, `cycle_id`, `position`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_returns` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  `respondent_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `kri_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `respondent_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `cycle_id`, `location_id`),
  KEY (`org_id`, `respondent_id`, `status`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `id`),
  CHECK (respondent_id <> reviewer_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_values` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `return_id` BINARY(16) NOT NULL,
  `question_revision_id` BINARY(16) NOT NULL,
  `value_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `numerator` DECIMAL(24,8) NULL,
  `denominator` DECIMAL(24,8) NULL,
  `value` DECIMAL(24,8) NULL,
  `detail` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `return_id`) REFERENCES `kri_returns` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `question_revision_id`) REFERENCES `kri_question_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `return_id`, `question_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M08 · KRI and indicators
CREATE TABLE `kri_return_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `return_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `return_id`) REFERENCES `kri_returns` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `return_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `classification` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `loss_group_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `account_name` VARCHAR(160) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `occurred_on` DATE NOT NULL,
  `recognized_on` DATE NULL,
  `reporting_period` VARCHAR(7) NULL,
  `currency` CHAR(3) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `gross_minor` DECIMAL(24,0) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `risk_id` BINARY(16) NULL,
  `reference` VARCHAR(128) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `risk_id`) REFERENCES `risks` (`org_id`, `id`),
  KEY (`org_id`, `currency`, `status`, `occurred_on`, `id`),
  KEY (`org_id`, `currency`, `status`, `recognized_on`, `id`),
  KEY (`org_id`, `currency`, `status`, `reporting_period`, `id`),
  KEY (`org_id`, `reference`, `id`),
  CHECK (gross_minor >= 0),
  CHECK (recognized_on IS NULL OR recognized_on >= occurred_on)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `loss_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `decision_status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `source_data` JSON NOT NULL,
  `maker_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `decided_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `loss_id`) REFERENCES `loss_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `maker_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `loss_id`, `revision`),
  UNIQUE KEY (`org_id`, `source_revision_id`),
  CHECK (reviewer_id IS NULL OR maker_id <> reviewer_id)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_receipts` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `loss_id` BINARY(16) NOT NULL,
  `cash_on` DATE NOT NULL,
  `amount_minor` DECIMAL(24,0) NOT NULL,
  `currency` CHAR(3) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `receipt_reference` VARCHAR(128) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `entered_by` BINARY(16) NOT NULL,
  `verified_by` BINARY(16) NULL,
  `verified_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `loss_id`) REFERENCES `loss_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `entered_by`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `verified_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `loss_id`, `status`, `cash_on`, `id`),
  KEY (`org_id`, `currency`, `status`, `cash_on`, `id`),
  CHECK (amount_minor > 0),
  CHECK (verified_by IS NULL OR entered_by <> verified_by)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_reversals` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `receipt_id` BINARY(16) NOT NULL,
  `amount_minor` DECIMAL(24,0) NOT NULL,
  `effective_on` DATE NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `entered_by` BINARY(16) NOT NULL,
  `verified_by` BINARY(16) NULL,
  `reason` TEXT NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `receipt_id`) REFERENCES `loss_receipts` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `entered_by`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `verified_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `receipt_id`, `status`, `effective_on`, `id`),
  CHECK (amount_minor > 0),
  CHECK (verified_by IS NULL OR entered_by <> verified_by)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_recovery_estimates` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `loss_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `amount_minor` DECIMAL(24,0) NULL,
  `expected_on` DATE NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `note` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `loss_id`) REFERENCES `loss_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  KEY (`org_id`, `loss_id`, `expected_on`, `id`),
  CHECK (amount_minor IS NULL OR amount_minor >= 0)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_closure_decisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `loss_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `reason` TEXT NOT NULL,
  `decided_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `loss_id`) REFERENCES `loss_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `loss_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_import_batches` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `file_object_id` BINARY(16) NULL,
  `uploaded_by` BINARY(16) NOT NULL,
  `content_digest` BINARY(32) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `file_object_id`) REFERENCES `file_objects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `uploaded_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `uploaded_by`, `status`, `created_at`, `id`),
  KEY (`org_id`, `content_digest`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M09 · Loss register
CREATE TABLE `loss_import_rows` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `batch_id` BINARY(16) NOT NULL,
  `row_no` INT UNSIGNED NOT NULL,
  `source_data` JSON NOT NULL,
  `validated_data` JSON NULL,
  `issues` JSON NULL,
  `created_loss_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `batch_id`) REFERENCES `loss_import_batches` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `created_loss_id`) REFERENCES `loss_events` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `batch_id`, `row_no`),
  UNIQUE KEY (`org_id`, `created_loss_id`),
  KEY (`org_id`, `batch_id`, `status`, `row_no`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `processing_activities` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(200) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `published_revision_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `published_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `id`),
  FOREIGN KEY (`org_id`, `id`, `published_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `activity_versions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `activity_id` BINARY(16) NOT NULL,
  `subject_revision_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `processing_data` JSON NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `decided_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `activity_id`) REFERENCES `processing_activities` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `subject_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `activity_id`, `revision`),
  FOREIGN KEY (`org_id`, `activity_id`, `subject_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `dpias` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `activity_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `assessment` JSON NOT NULL,
  `due_on` DATE NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `activity_id`) REFERENCES `processing_activities` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `activity_id`, `status`, `id`),
  KEY (`org_id`, `reviewer_id`, `status`, `due_on`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `dpia_mitigations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `dpia_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `description` TEXT NOT NULL,
  `due_on` DATE NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `dpia_id`) REFERENCES `dpias` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `dpia_id`, `status`, `due_on`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `privacy_cases` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `activity_id` BINARY(16) NULL,
  `case_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `reviewer_id` BINARY(16) NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `opened_on` DATE NOT NULL,
  `due_at` DATETIME(6) NULL,
  `restricted_data` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `activity_id`) REFERENCES `processing_activities` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `reviewer_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `due_at`, `id`),
  KEY (`org_id`, `case_kind`, `status`, `due_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M10 · Privacy
CREATE TABLE `privacy_case_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `case_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NULL,
  `actor_id` BINARY(16) NOT NULL,
  `event_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `outcome` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
  `note` TEXT NULL,
  `occurred_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `case_id`) REFERENCES `privacy_cases` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `case_id`, `occurred_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `work_items` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NULL,
  `source_revision_id` BINARY(16) NULL,
  `owner_id` BINARY(16) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `work_type` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `capability_module` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `priority` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `due_on` DATE NULL,
  `dedupe_key` BINARY(32) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dedupe_key`),
  KEY (`org_id`, `owner_id`, `status`, `due_on`, `id`),
  KEY (`org_id`, `status`, `work_type`, `due_on`, `id`),
  KEY (`org_id`, `source_subject_id`, `status`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`),
  CHECK (source_revision_id IS NULL OR source_subject_id IS NOT NULL)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `work_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `work_id` BINARY(16) NOT NULL,
  `actor_id` BINARY(16) NOT NULL,
  `event_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `note` TEXT NULL,
  `occurred_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `work_id`) REFERENCES `work_items` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `actor_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `work_id`, `occurred_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `notification_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NULL,
  `source_revision_id` BINARY(16) NULL,
  `event_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `body` TEXT NOT NULL,
  `priority` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `dedupe_key` BINARY(32) NOT NULL,
  `occurred_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dedupe_key`),
  KEY (`org_id`, `source_subject_id`, `occurred_at`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`),
  CHECK (source_revision_id IS NULL OR source_subject_id IS NOT NULL)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `notification_receipts` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `event_id` BINARY(16) NOT NULL,
  `recipient_id` BINARY(16) NOT NULL,
  `priority` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `source_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `due_on` DATE NULL,
  `created_at` DATETIME(6) NOT NULL,
  `read_at` DATETIME(6) NULL,
  `acknowledged_at` DATETIME(6) NULL,
  `archived_at` DATETIME(6) NULL,
  `snoozed_until` DATETIME(6) NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `event_id`) REFERENCES `notification_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `recipient_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `event_id`, `recipient_id`),
  KEY (`org_id`, `recipient_id`, `archived_at`, `created_at`, `id`),
  KEY (`org_id`, `recipient_id`, `read_at`, `created_at`, `id`),
  KEY (`org_id`, `recipient_id`, `snoozed_until`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `notification_preferences` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `membership_id` BINARY(16) NOT NULL,
  `preferences` JSON NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `membership_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `membership_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `discussion_threads` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  KEY (`org_id`, `source_subject_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `discussion_messages` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `thread_id` BINARY(16) NOT NULL,
  `author_id` BINARY(16) NOT NULL,
  `body` TEXT NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `thread_id`) REFERENCES `discussion_threads` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `author_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `thread_id`, `created_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `discussion_mentions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `message_id` BINARY(16) NOT NULL,
  `recipient_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `message_id`) REFERENCES `discussion_messages` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `recipient_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `message_id`, `recipient_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `notification_deliveries` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `receipt_id` BINARY(16) NULL,
  `account_token_id` BINARY(16) NULL,
  `invitation_id` BINARY(16) NULL,
  `channel` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `provider_reference` VARCHAR(200) NULL,
  `attempt_count` INT UNSIGNED NOT NULL,
  `next_attempt_at` DATETIME(6) NULL,
  `delivered_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `receipt_id`) REFERENCES `notification_receipts` (`org_id`, `id`),
  FOREIGN KEY (`account_token_id`) REFERENCES `account_tokens` (`id`),
  FOREIGN KEY (`org_id`, `invitation_id`) REFERENCES `invitations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `receipt_id`, `channel`),
  UNIQUE KEY (`org_id`, `account_token_id`, `channel`),
  UNIQUE KEY (`org_id`, `invitation_id`, `channel`),
  KEY (`state`, `next_attempt_at`, `id`),
  CHECK ((receipt_id IS NOT NULL) + (account_token_id IS NOT NULL) + (invitation_id IS NOT NULL) = 1)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `notification_delivery_secrets` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `delivery_id` BINARY(16) NOT NULL,
  `ciphertext` BLOB NOT NULL,
  `key_version` VARCHAR(96) NOT NULL,
  `expires_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `delivery_id`) REFERENCES `notification_deliveries` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `delivery_id`),
  KEY (`org_id`, `expires_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `escalation_policies` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `active_revision_id` BINARY(16) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `active_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  KEY (`org_id`, `status`, `id`),
  FOREIGN KEY (`org_id`, `id`, `active_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `escalation_policy_revisions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `policy_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `trigger_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `severity` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `clock_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `stop_condition` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `configuration` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `policy_id`) REFERENCES `escalation_policies` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `policy_id`, `revision`),
  KEY (`org_id`, `trigger_code`, `severity`, `id`),
  FOREIGN KEY (`org_id`, `policy_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `subject_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `escalation_levels` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `policy_revision_id` BINARY(16) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  `delay_minutes` INT UNSIGNED NOT NULL,
  `recipient_rule` JSON NOT NULL,
  `fallback_rule` JSON NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `policy_revision_id`) REFERENCES `escalation_policy_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `policy_revision_id`, `position`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `escalation_events` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `event_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `triggered_at` DATETIME(6) NOT NULL,
  `acknowledged_at` DATETIME(6) NULL,
  `resolved_at` DATETIME(6) NULL,
  `dedupe_key` BINARY(32) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dedupe_key`),
  KEY (`org_id`, `source_subject_id`, `triggered_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M11 · Work, notifications and escalation
CREATE TABLE `escalation_occurrences` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `event_id` BINARY(16) NOT NULL,
  `policy_revision_id` BINARY(16) NOT NULL,
  `level_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `dedupe_key` BINARY(32) NOT NULL,
  `due_at` DATETIME(6) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `event_id`) REFERENCES `escalation_events` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `policy_revision_id`) REFERENCES `escalation_policy_revisions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `level_id`) REFERENCES `escalation_levels` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `dedupe_key`),
  KEY (`status`, `due_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M12 · Monitoring and data health
CREATE TABLE `integration_configs` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `adapter_kind` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `secret_ref` VARCHAR(255) NULL,
  `settings` JSON NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  KEY (`org_id`, `adapter_kind`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M12 · Monitoring and data health
CREATE TABLE `check_definitions` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `integration_id` BINARY(16) NULL,
  `question_id` BINARY(16) NULL,
  `definition` JSON NOT NULL,
  `revision` INT UNSIGNED NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `integration_id`) REFERENCES `integration_configs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `question_id`) REFERENCES `questions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `code`, `revision`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M12 · Monitoring and data health
CREATE TABLE `check_runs` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `definition_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NULL,
  `requested_by` BINARY(16) NULL,
  `execution_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `result_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `requested_at` DATETIME(6) NOT NULL,
  `completed_at` DATETIME(6) NULL,
  `quality_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `result` JSON NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `definition_id`) REFERENCES `check_definitions` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `requested_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `definition_id`, `requested_at`, `id`),
  KEY (`org_id`, `execution_state`, `requested_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M12 · Monitoring and data health
CREATE TABLE `response_observations` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `cycle_id` BINARY(16) NOT NULL,
  `run_id` BINARY(16) NOT NULL,
  `field_key` VARCHAR(96) NOT NULL,
  `observed_at` DATETIME(6) NOT NULL,
  `value` JSON NULL,
  `quality_state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `cycle_id`) REFERENCES `assessment_cycles` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `run_id`) REFERENCES `check_runs` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `cycle_id`, `run_id`, `field_key`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M12 · Monitoring and data health
CREATE TABLE `data_quality_findings` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `source_subject_id` BINARY(16) NOT NULL,
  `finding_code` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `state` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `details` JSON NOT NULL,
  `detected_at` DATETIME(6) NOT NULL,
  `closed_at` DATETIME(6) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  KEY (`org_id`, `state`, `detected_at`, `id`),
  KEY (`org_id`, `source_subject_id`, `state`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `saved_report_views` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `perspective` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `applied_filters` JSON NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  `updated_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `updated_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `report_snapshots` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `requested_location_id` BINARY(16) NOT NULL,
  `perspective` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `filters` JSON NOT NULL,
  `clocks` JSON NOT NULL,
  `metrics` JSON NOT NULL,
  `digest` BINARY(32) NOT NULL,
  `captured_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `requested_location_id`) REFERENCES `locations` (`org_id`, `id`),
  KEY (`org_id`, `perspective`, `captured_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `report_snapshot_sources` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `snapshot_id` BINARY(16) NOT NULL,
  `source_revision_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `snapshot_id`) REFERENCES `report_snapshots` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_revision_id`) REFERENCES `subject_revisions` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `snapshot_id`, `source_revision_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `report_snapshot_scopes` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `snapshot_id` BINARY(16) NOT NULL,
  `location_id` BINARY(16) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `snapshot_id`) REFERENCES `report_snapshots` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `location_id`) REFERENCES `locations` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `snapshot_id`, `location_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `report_packs` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `snapshot_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `title` VARCHAR(200) NOT NULL,
  `audience` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `published_at` DATETIME(6) NULL,
  `published_by` BINARY(16) NULL,
  `narrative` TEXT NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `snapshot_id`) REFERENCES `report_snapshots` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `published_by`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `status`, `published_at`, `id`),
  KEY (`org_id`, `owner_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `report_decision_items` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `pack_id` BINARY(16) NOT NULL,
  `position` INT UNSIGNED NOT NULL,
  `source_subject_id` BINARY(16) NULL,
  `owner_id` BINARY(16) NULL,
  `title` VARCHAR(200) NOT NULL,
  `rationale` TEXT NOT NULL,
  `due_on` DATE NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `pack_id`) REFERENCES `report_packs` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `source_subject_id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  UNIQUE KEY (`org_id`, `pack_id`, `position`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- M13 · Reporting and guided drafts
CREATE TABLE `workspace_drafts` (
  `id` BINARY(16) NOT NULL,
  `org_id` BINARY(16) NOT NULL,
  `owner_id` BINARY(16) NOT NULL,
  `draft_type` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `step_no` INT UNSIGNED NOT NULL,
  `draft_payload` JSON NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY (`org_id`, `id`),
  FOREIGN KEY (`org_id`, `id`) REFERENCES `subjects` (`org_id`, `id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`org_id`, `owner_id`) REFERENCES `memberships` (`org_id`, `id`),
  KEY (`org_id`, `owner_id`, `draft_type`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
