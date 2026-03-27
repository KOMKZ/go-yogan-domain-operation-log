DROP INDEX `idx_signature` ON `operation_logs`;
DROP INDEX `idx_resource_id` ON `operation_logs`;
DROP INDEX `idx_resource_type` ON `operation_logs`;

ALTER TABLE `operation_logs`
    DROP COLUMN `signature`,
    DROP COLUMN `result_summary`,
    DROP COLUMN `change_diff`,
    DROP COLUMN `after_snapshot`,
    DROP COLUMN `before_snapshot`,
    DROP COLUMN `resource_name`,
    DROP COLUMN `resource_id`,
    DROP COLUMN `resource_type`;
