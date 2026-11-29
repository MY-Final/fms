-- =====================================================================
-- V20 · 中转充值支持供应商垫资月结与批量结算
-- =====================================================================

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE relay_recharge ADD COLUMN settlement_type varchar(16) NOT NULL DEFAULT ''PREPAID'' COMMENT ''结算方式 PREPAID=现结 CREDIT=供应商垫资月结'' AFTER status',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'relay_recharge' AND COLUMN_NAME = 'settlement_type'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE relay_recharge ADD COLUMN settlement_month varchar(7) NULL DEFAULT NULL COMMENT ''月结账期 YYYY-MM'' AFTER settlement_type',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'relay_recharge' AND COLUMN_NAME = 'settlement_month'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE relay_recharge ADD COLUMN settled_time datetime(3) NULL DEFAULT NULL COMMENT ''实际结算付款时间'' AFTER settlement_month',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'relay_recharge' AND COLUMN_NAME = 'settled_time'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @idx = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE relay_recharge ADD INDEX idx_relay_settlement (tenant_id, settlement_type, status, settlement_month, deleted)',
              'SELECT 1')
    FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'relay_recharge' AND INDEX_NAME = 'idx_relay_settlement'
);
PREPARE stmt FROM @idx; EXECUTE stmt; DEALLOCATE PREPARE stmt;
