-- =====================================================================
-- V21 · 统一回收站权限点
-- =====================================================================

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'system:recycle:query',   '回收站查看',     'system', 'API', 0, 680),
(UUID_SHORT(), 'system:recycle:restore', '回收站恢复',     'system', 'API', 0, 681),
(UUID_SHORT(), 'system:recycle:delete',  '回收站彻底删除', 'system', 'API', 0, 682);

-- 查看与恢复：授予 OWNER 与 ADMIN
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN ('system:recycle:query', 'system:recycle:restore') AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN');

-- 彻底删除：仅授予 OWNER
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:recycle:delete' AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code = 'OWNER';
