-- =====================================================================
-- V3 · 附件存储策略
-- 记录每个附件实际存放的存储类型与 bucket，切换存储后历史附件仍可读取
-- =====================================================================

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE asset_attachment ADD COLUMN storage_provider varchar(32) NOT NULL DEFAULT ''MINIO'' COMMENT ''存储类型 MINIO/LOCAL/OSS'' AFTER remark',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'asset_attachment'
      AND COLUMN_NAME = 'storage_provider'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE asset_attachment ADD COLUMN bucket varchar(100) NULL DEFAULT NULL COMMENT ''bucket/容器名'' AFTER storage_provider',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'asset_attachment'
      AND COLUMN_NAME = 'bucket'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(58, 'asset:attachment:query', '附件查看', 'asset', 'API', 0, 190);

-- 能查看资产的成员，都应能查看附件
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), rp.tenant_id, rp.role_id, p_query.id, 1
FROM sys_role_permission rp
JOIN sys_permission p_item ON p_item.id = rp.perm_id AND p_item.perm_code = 'asset:item:query'
JOIN sys_permission p_query ON p_query.perm_code = 'asset:attachment:query' AND p_query.status = 1;
