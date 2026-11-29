-- =====================================================================
-- V18 身材管理（体重/体脂/腰围打卡与减重目标）
-- =====================================================================

CREATE TABLE IF NOT EXISTS medical_body_goal (
    id               bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id        bigint       NOT NULL              COMMENT '租户ID',
    member_id        bigint       NOT NULL              COMMENT '成员ID',
    height_cm        decimal(5,1) NULL DEFAULT NULL     COMMENT '身高(cm)，用于自动计算BMI',
    start_weight_kg  decimal(5,2) NULL DEFAULT NULL     COMMENT '起始体重(kg)',
    target_weight_kg decimal(5,2) NULL DEFAULT NULL     COMMENT '目标体重(kg)',
    target_date      date         NULL DEFAULT NULL     COMMENT '目标日期',
    remark           varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by        bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time      datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by        bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time      datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted          tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_member (tenant_id, member_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '身材管理目标';

CREATE TABLE IF NOT EXISTS medical_body_log (
    id           bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id    bigint       NOT NULL              COMMENT '租户ID',
    member_id    bigint       NOT NULL              COMMENT '成员ID',
    record_date  date         NOT NULL              COMMENT '记录日期',
    weight_kg    decimal(5,2) NOT NULL              COMMENT '体重(kg)',
    body_fat_pct decimal(4,1) NULL DEFAULT NULL     COMMENT '体脂率(%)',
    waist_cm     decimal(5,1) NULL DEFAULT NULL     COMMENT '腰围(cm)',
    bmi          decimal(4,1) NULL DEFAULT NULL     COMMENT 'BMI指数',
    remark       varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by    bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time  datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by    bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time  datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted      tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_member_date (tenant_id, member_id, record_date, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '身材打卡记录';

-- 权限点
INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'medical:body:query',  '身材管理查询', 'medical', 'API', 0, 1220),
(UUID_SHORT(), 'medical:body:add',    '身材打卡新增', 'medical', 'API', 0, 1230),
(UUID_SHORT(), 'medical:body:edit',   '身材目标修改', 'medical', 'API', 0, 1240),
(UUID_SHORT(), 'medical:body:delete', '身材打卡删除', 'medical', 'API', 0, 1250);

-- OWNER / ADMIN 全量权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'medical:body:%' AND p.status = 1 AND p.deleted = 0
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER 仅授予查询/新增/修改
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN ('medical:body:query', 'medical:body:add', 'medical:body:edit')
    AND p.status = 1 AND p.deleted = 0
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code = 'MEMBER';
