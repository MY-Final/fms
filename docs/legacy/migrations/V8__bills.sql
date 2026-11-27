-- =====================================================================
-- V8 · 周期账单 / 缴费
-- 水电燃气、物业、房租、宽带等固定缴费；不复用订阅，也不做日常记账
-- =====================================================================

CREATE TABLE IF NOT EXISTS bill_item (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    name            varchar(100)  NOT NULL              COMMENT '账单名称，如 物业费、电费',
    category        varchar(32)   NOT NULL DEFAULT 'OTHER' COMMENT '账单分类，字典 bill_category',
    amount          decimal(12,2) NULL DEFAULT NULL     COMMENT '预计/上次缴费金额',
    cycle           varchar(16)   NOT NULL DEFAULT 'MONTHLY' COMMENT '周期 MONTHLY/QUARTERLY/YEARLY/ONCE',
    next_due_date   date          NOT NULL              COMMENT '下次到期日',
    remind_days     int           NOT NULL DEFAULT 7    COMMENT '提前提醒天数',
    auto_pay        tinyint       NOT NULL DEFAULT 0    COMMENT '自动扣费 1=是 0=否',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '默认缴费方式，字典 payment_channel',
    status          varchar(16)   NOT NULL DEFAULT 'ACTIVE' COMMENT '状态 ACTIVE/PAUSED/FINISHED',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_status_due (tenant_id, status, next_due_date, deleted),
    KEY idx_tenant_category (tenant_id, category, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '周期账单';

CREATE TABLE IF NOT EXISTS bill_payment (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    bill_id         bigint        NOT NULL              COMMENT '账单ID',
    bill_name       varchar(100)  NOT NULL              COMMENT '账单名称快照，删除账单后仍可查历史',
    due_date        date          NOT NULL              COMMENT '本次缴费对应的到期日',
    amount          decimal(12,2) NOT NULL              COMMENT '实缴金额',
    paid_date       date          NOT NULL              COMMENT '缴费日期',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '缴费方式，字典 payment_channel',
    paid_by         bigint        NULL DEFAULT NULL     COMMENT '缴费人用户ID',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_tenant_paid (tenant_id, paid_date),
    KEY idx_tenant_bill_paid (tenant_id, bill_id, paid_date)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '账单缴费记录';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(65, 'bill:item:query',    '账单查询',   'bill', 'API', 0, 800),
(66, 'bill:item:add',      '账单新增',   'bill', 'API', 0, 810),
(67, 'bill:item:edit',     '账单修改',   'bill', 'API', 0, 820),
(68, 'bill:item:delete',   '账单删除',   'bill', 'API', 0, 830),
(69, 'bill:payment:add',   '账单缴费',   'bill', 'API', 0, 840);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'bill:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'bill:item:query', 'bill:item:add', 'bill:item:edit', 'bill:payment:add'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'bill:item:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';

-- 账单分类字典，已有租户补齐；新租户会从默认空间复制
INSERT INTO sys_dict_item (id, tenant_id, dict_type, item_value, item_label, color, sort, status, is_system, create_by, update_by)
SELECT UUID_SHORT(), t.id, 'bill_category', d.item_value, d.item_label, d.color, d.sort, 1, 1, 1, 1
FROM sys_tenant t
CROSS JOIN (
    SELECT 'WATER' AS item_value, '水费' AS item_label, '#0EA5E9' AS color, 10 AS sort
    UNION ALL SELECT 'ELECTRICITY', '电费', '#F59E0B', 20
    UNION ALL SELECT 'GAS', '燃气费', '#F97316', 30
    UNION ALL SELECT 'PROPERTY', '物业费', '#2563EB', 40
    UNION ALL SELECT 'RENT', '房租', '#7C3AED', 50
    UNION ALL SELECT 'INTERNET', '宽带', '#16A34A', 60
    UNION ALL SELECT 'PHONE', '话费', '#DB2777', 70
    UNION ALL SELECT 'INSURANCE', '保险', '#64748B', 80
    UNION ALL SELECT 'OTHER', '其他', '#94A3B8', 90
) d
WHERE NOT EXISTS (
    SELECT 1 FROM sys_dict_item x
    WHERE x.tenant_id = t.id AND x.dict_type = 'bill_category'
      AND x.item_value = d.item_value AND x.deleted = 0
);

-- 账单到期通知事件，默认关闭
INSERT IGNORE INTO sys_notification_rule (id, event_type, channel, enabled, create_by, update_by) VALUES
(9,  'BILL_DUE', 'EMAIL',  0, 1, 1),
(10, 'BILL_DUE', 'GOTIFY', 0, 1, 1);
