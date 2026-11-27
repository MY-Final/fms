-- =====================================================================
-- V11 站点收入台账（客户充值与订阅收款，适配 kunrouter / NewAPI）
-- =====================================================================

CREATE TABLE IF NOT EXISTS site_revenue (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    site_name       varchar(100)  NOT NULL DEFAULT 'kunrouter' COMMENT '站点名称',
    source          varchar(32)   NOT NULL DEFAULT 'topup'     COMMENT '收入来源 topup=余额充值 subscription=套餐订阅 redemption=兑换码 manual=手动入账',
    customer_name   varchar(128)  NULL DEFAULT NULL     COMMENT '下单用户/客户标识',
    amount          decimal(12,2) NOT NULL              COMMENT '实收金额(CNY)',
    quota_amount    decimal(12,2) NULL DEFAULT NULL     COMMENT '发放额度/套餐面值',
    quota_currency  varchar(8)    NOT NULL DEFAULT 'USD' COMMENT '额度币种 CNY/USD',
    received_time   datetime(3)   NOT NULL              COMMENT '收款时间',
    payment_method  varchar(32)   NULL DEFAULT NULL     COMMENT '支付方式 alipay/wechat/epay/stripe/creem/waffo/redemption_code/manual',
    trade_no        varchar(128)  NULL DEFAULT NULL     COMMENT '订单号/交易流水号',
    status          varchar(16)   NOT NULL DEFAULT 'PAID' COMMENT '状态 PAID=已收款 PENDING=待支付 REFUNDED=已退款',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_received_time (tenant_id, received_time, deleted),
    KEY idx_tenant_status_received_time (tenant_id, status, received_time, deleted),
    KEY idx_tenant_site (tenant_id, site_name, deleted),
    KEY idx_tenant_trade_no (tenant_id, trade_no, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站点收入台账';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(74, 'relay:revenue:query',  '站点收入查询', 'relay', 'API', 0, 890),
(75, 'relay:revenue:add',    '站点收入新增', 'relay', 'API', 0, 900),
(76, 'relay:revenue:edit',   '站点收入修改', 'relay', 'API', 0, 910),
(77, 'relay:revenue:delete', '站点收入删除', 'relay', 'API', 0, 920);

-- OWNER / ADMIN：全部权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'relay:revenue:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：可查看、登记、修改，不能删除
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'relay:revenue:query', 'relay:revenue:add', 'relay:revenue:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

-- VIEWER：只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:revenue:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
