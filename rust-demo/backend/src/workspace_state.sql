CREATE TABLE IF NOT EXISTS `workspace_states` (
  `org_id` BINARY(16) NOT NULL,
  `state_version` BIGINT UNSIGNED NOT NULL,
  `document` JSON NOT NULL,
  `created_at` DATETIME(6) NOT NULL,
  `updated_at` DATETIME(6) NOT NULL,
  `updated_by` BINARY(16) NOT NULL,
  PRIMARY KEY (`org_id`),
  FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`),
  FOREIGN KEY (`updated_by`) REFERENCES `accounts` (`id`),
  KEY (`updated_at`, `org_id`),
  CHECK (`state_version` > 0),
  CHECK (JSON_TYPE(`document`) = 'OBJECT')
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
