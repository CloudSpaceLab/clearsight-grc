CREATE TABLE IF NOT EXISTS `organizations` (
  `id` BINARY(16) NOT NULL,
  `name` VARCHAR(160) NOT NULL,
  `status` VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  KEY (`status`, `id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `accounts` (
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

CREATE TABLE IF NOT EXISTS `memberships` (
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

CREATE TABLE IF NOT EXISTS `locations` (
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

CREATE TABLE IF NOT EXISTS `password_credentials` (
  `id` BINARY(16) NOT NULL,
  `account_id` BINARY(16) NOT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `changed_at` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`),
  UNIQUE KEY (`account_id`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `sessions` (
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
  UNIQUE KEY (`token_digest`),
  KEY (`org_id`, `membership_id`, `revoked_at`, `id`),
  KEY (`absolute_expires_at`, `id`),
  CHECK (created_at <= idle_expires_at AND idle_expires_at <= absolute_expires_at)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `login_rate_buckets` (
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
CREATE TABLE IF NOT EXISTS auth_challenges (
    token_digest BINARY(32) PRIMARY KEY,
    expires_at DATETIME(6) NOT NULL,
    KEY (expires_at)
) ENGINE=InnoDB;
