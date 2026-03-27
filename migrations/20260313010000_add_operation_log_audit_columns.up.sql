SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'resource_type'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `resource_type` VARCHAR(100) NOT NULL DEFAULT '' AFTER `module`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'resource_id'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `resource_id` VARCHAR(128) NOT NULL DEFAULT '' AFTER `resource_type`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'resource_name'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `resource_name` VARCHAR(255) NOT NULL DEFAULT '' AFTER `resource_id`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'before_snapshot'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `before_snapshot` LONGTEXT NULL AFTER `request_summary`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'after_snapshot'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `after_snapshot` LONGTEXT NULL AFTER `before_snapshot`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'change_diff'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `change_diff` LONGTEXT NULL AFTER `after_snapshot`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'result_summary'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `result_summary` TEXT NULL AFTER `change_diff`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND COLUMN_NAME = 'signature'
);
SET @sql := IF(@exists = 0,
  "ALTER TABLE `operation_logs` ADD COLUMN `signature` VARCHAR(128) NOT NULL DEFAULT '' AFTER `trace_id`",
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @idx_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND INDEX_NAME = 'idx_resource_type'
);
SET @sql := IF(@idx_exists = 0,
  'CREATE INDEX `idx_resource_type` ON `operation_logs`(`resource_type`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @idx_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND INDEX_NAME = 'idx_resource_id'
);
SET @sql := IF(@idx_exists = 0,
  'CREATE INDEX `idx_resource_id` ON `operation_logs`(`resource_id`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @idx_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'operation_logs'
    AND INDEX_NAME = 'idx_signature'
);
SET @sql := IF(@idx_exists = 0,
  'CREATE INDEX `idx_signature` ON `operation_logs`(`signature`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
