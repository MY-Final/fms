-- =====================================================================
-- V22 · 数据导入导出与全量备份权限点
-- =====================================================================

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'system:backup:export', '全量备份导出', 'system', 'API', 0, 690);

-- 全量备份导出：授予 OWNER 与 ADMIN
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:backup:export' AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN');
