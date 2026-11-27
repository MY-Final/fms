-- =====================================================================
-- V12 站点签到奖励台账（运营补贴/营销额度记录，不计入现金收支）
-- =====================================================================

CREATE TABLE IF NOT EXISTS site_checkin_reward (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    site_name       varchar(100)  NOT NULL DEFAULT 'kunrouter' COMMENT '站点名称',
    checkin_date    date          NOT NULL              COMMENT '签到日期',
    customer_name   varchar(128)  NULL DEFAULT NULL     COMMENT '用户/汇总标识',
    checkin_count   int           NOT NULL DEFAULT 1    COMMENT '签到人次',
    quota_amount    decimal(12,4) NOT NULL              COMMENT '奖励额度面值',
    quota_currency  varchar(8)    NOT NULL DEFAULT '🥚' COMMENT '额度单位',
    raw_quota       bigint        NULL DEFAULT NULL     COMMENT '原始额度(NewAPI quota)',
    estimated_cost  decimal(12,2) NULL DEFAULT NULL     COMMENT '折合参考成本(CNY)',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_checkin_date (tenant_id, checkin_date, deleted),
    KEY idx_tenant_site (tenant_id, site_name, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站点签到奖励台账';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(78, 'relay:checkin:query',  '签到奖励查询', 'relay', 'API', 0, 930),
(79, 'relay:checkin:add',    '签到奖励新增', 'relay', 'API', 0, 940),
(80, 'relay:checkin:edit',   '签到奖励修改', 'relay', 'API', 0, 950),
(81, 'relay:checkin:delete', '签到奖励删除', 'relay', 'API', 0, 960);

-- OWNER / ADMIN：全部权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'relay:checkin:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：可查看、登记、修改，不能删除
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'relay:checkin:query', 'relay:checkin:add', 'relay:checkin:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

-- VIEWER：只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:checkin:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
