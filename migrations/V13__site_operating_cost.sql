-- =====================================================================
-- V13 站点运营成本台账（服务器、域名、证书等固定基础设施支出）
-- =====================================================================

CREATE TABLE IF NOT EXISTS site_operating_cost (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    cost_type       varchar(32)   NOT NULL DEFAULT 'server' COMMENT '成本类型 server=服务器 domain=域名 ssl=证书安全 storage=存储CDN other=其他',
    name            varchar(128)  NOT NULL              COMMENT '项目名称',
    provider        varchar(100)  NULL DEFAULT NULL     COMMENT '服务商/厂商',
    billing_cycle   varchar(16)   NOT NULL DEFAULT 'MONTHLY' COMMENT '计费周期 MONTHLY/QUARTERLY/YEARLY/ONCE',
    amount          decimal(12,2) NOT NULL              COMMENT '原币金额',
    currency        varchar(8)    NOT NULL DEFAULT 'CNY' COMMENT '币种 CNY/USD',
    cny_amount      decimal(12,2) NOT NULL              COMMENT '折合人民币(CNY)',
    paid_date       date          NOT NULL              COMMENT '付款日期',
    expire_date     date          NULL DEFAULT NULL     COMMENT '到期日期',
    status          varchar(16)   NOT NULL DEFAULT 'ACTIVE' COMMENT '状态 ACTIVE=生效中 EXPIRED=已到期 CANCELLED=已停用',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注(配置/IP/地区等)',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_paid_date (tenant_id, paid_date, deleted),
    KEY idx_tenant_type (tenant_id, cost_type, deleted),
    KEY idx_tenant_expire (tenant_id, expire_date, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站点运营成本台账';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(82, 'relay:cost:query',  '运营成本查询', 'relay', 'API', 0, 970),
(83, 'relay:cost:add',    '运营成本新增', 'relay', 'API', 0, 980),
(84, 'relay:cost:edit',   '运营成本修改', 'relay', 'API', 0, 990),
(85, 'relay:cost:delete', '运营成本删除', 'relay', 'API', 0, 1000);

-- OWNER / ADMIN：全部权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'relay:cost:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：可查看、登记、修改，不能删除
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'relay:cost:query', 'relay:cost:add', 'relay:cost:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

-- VIEWER：只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:cost:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
