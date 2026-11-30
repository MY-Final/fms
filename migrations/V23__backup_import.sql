-- =====================================================================
-- V23 · 全量备份恢复权限点
-- 恢复会写入数据并占用原始 ID，属于破坏性操作，只授予 OWNER。
-- =====================================================================

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'system:backup:import', '备份恢复', 'system', 'API', 0, 683);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:backup:import' AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code = 'OWNER';
