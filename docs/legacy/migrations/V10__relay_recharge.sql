-- =====================================================================
-- V10 中转充值台账（进货支出）
-- 记录向上游平台充值的每一笔采购；客户充值收入后续再建表
-- =====================================================================

CREATE TABLE IF NOT EXISTS relay_recharge (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    platform        varchar(100)  NOT NULL              COMMENT '上游平台/中转站名称',
    account_label   varchar(128)  NULL DEFAULT NULL     COMMENT '充值账号/分组',
    amount          decimal(12,2) NOT NULL              COMMENT '实付金额(CNY)',
    credit_amount   decimal(12,2) NULL DEFAULT NULL     COMMENT '到账额度',
    credit_currency varchar(8)    NOT NULL DEFAULT 'USD' COMMENT '到账币种 CNY/USD/USDT',
    paid_time       datetime(3)   NOT NULL              COMMENT '充值时间',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '支付方式, 字典 payment_channel',
    transaction_no  varchar(64)   NULL DEFAULT NULL     COMMENT '订单号/交易号',
    status          varchar(16)   NOT NULL DEFAULT 'PAID' COMMENT '状态 PAID=已到账 PENDING=待到账 REFUNDED=已退款',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_paid_time (tenant_id, paid_time, deleted),
    KEY idx_tenant_status_paid_time (tenant_id, status, paid_time, deleted),
    KEY idx_tenant_platform (tenant_id, platform, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '中转充值台账';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(70, 'relay:recharge:query',  '中转充值查询', 'relay', 'API', 0, 850),
(71, 'relay:recharge:add',    '中转充值新增', 'relay', 'API', 0, 860),
(72, 'relay:recharge:edit',   '中转充值修改', 'relay', 'API', 0, 870),
(73, 'relay:recharge:delete', '中转充值删除', 'relay', 'API', 0, 880);

-- OWNER / ADMIN：全部权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'relay:recharge:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：可查看、登记、修改，不能删除
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'relay:recharge:query', 'relay:recharge:add', 'relay:recharge:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

-- VIEWER：只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:recharge:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
