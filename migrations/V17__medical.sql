-- =====================================================================
-- V17 健康档案与医疗消费模块
-- =====================================================================

CREATE TABLE IF NOT EXISTS medical_member (
    id                 bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id          bigint       NOT NULL              COMMENT '租户ID',
    name               varchar(64)  NOT NULL              COMMENT '成员姓名/称呼',
    relation           varchar(16)  NOT NULL DEFAULT 'SELF' COMMENT '关系 SELF/SPOUSE/PARENT/CHILD/OTHER',
    bound_user_id      bigint       NULL DEFAULT NULL     COMMENT '关联系统用户ID',
    gender             tinyint      NOT NULL DEFAULT 0    COMMENT '性别 0=未知 1=男 2=女',
    birth_date         date         NULL DEFAULT NULL     COMMENT '出生日期',
    blood_type         varchar(16)  NOT NULL DEFAULT 'UNKNOWN' COMMENT '血型 A/B/AB/O/UNKNOWN',
    allergies          varchar(500) NULL DEFAULT NULL     COMMENT '过敏史',
    chronic_conditions varchar(500) NULL DEFAULT NULL     COMMENT '慢性病/基础病',
    remark             varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by          bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time        datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by          bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time        datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted            tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_deleted (tenant_id, deleted),
    KEY idx_tenant_user (tenant_id, bound_user_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '健康档案成员';

CREATE TABLE IF NOT EXISTS medical_visit (
    id                bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id         bigint        NOT NULL              COMMENT '租户ID',
    member_id         bigint        NOT NULL              COMMENT '就诊人ID',
    visit_type        varchar(16)   NOT NULL DEFAULT 'OUTPATIENT' COMMENT '就诊类型 OUTPATIENT/EMERGENCY/INPATIENT/CHECKUP/ONLINE',
    visit_date        date          NOT NULL              COMMENT '就诊日期',
    hospital          varchar(128)  NOT NULL              COMMENT '医院名称',
    department        varchar(64)   NULL DEFAULT NULL     COMMENT '科室',
    doctor            varchar(64)   NULL DEFAULT NULL     COMMENT '接诊医生',
    diagnosis         varchar(500)  NULL DEFAULT NULL     COMMENT '诊断/主诉',
    treatment_summary varchar(1000) NULL DEFAULT NULL     COMMENT '医嘱与用药摘要',
    follow_up_date    date          NULL DEFAULT NULL     COMMENT '复诊日期',
    remind_days       int           NOT NULL DEFAULT 3    COMMENT '复诊提前提醒天数',
    total_amount      decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '总费用',
    insurance_amount  decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '医保支付金额',
    self_pay_amount   decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '个人自付金额',
    commercial_amount decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '商业保险报销金额',
    reimburse_status  varchar(16)   NOT NULL DEFAULT 'NONE' COMMENT '报销状态 NONE/PENDING/REIMBURSED/REJECTED',
    visibility        varchar(16)   NOT NULL DEFAULT 'FAMILY' COMMENT '可见性 FAMILY/PRIVATE',
    remark            varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by         bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by         bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted           tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_date (tenant_id, visit_date, deleted),
    KEY idx_tenant_member (tenant_id, member_id, deleted),
    KEY idx_tenant_reimburse (tenant_id, reimburse_status, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '医院就诊记录';

CREATE TABLE IF NOT EXISTS medical_expense (
    id           bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id    bigint        NOT NULL              COMMENT '租户ID',
    member_id    bigint        NOT NULL              COMMENT '就诊人ID',
    visit_id     bigint        NULL DEFAULT NULL     COMMENT '关联就诊记录ID',
    fee_type     varchar(24)   NOT NULL DEFAULT 'OTHER' COMMENT '费用分类 REGISTRATION/EXAM/MEDICINE/TREATMENT/HOSPITALIZATION/CHECKUP/OTHER',
    item_name    varchar(128)  NOT NULL              COMMENT '消费项目名称',
    amount       decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '金额',
    pay_channel  varchar(32)   NULL DEFAULT NULL     COMMENT '支付方式',
    paid_date    date          NOT NULL              COMMENT '发生日期',
    reimbursable tinyint       NOT NULL DEFAULT 1    COMMENT '是否可报销 1=是 0=否',
    remark       varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by    bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time  datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by    bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time  datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted      tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_visit (tenant_id, visit_id, deleted),
    KEY idx_tenant_member_paid (tenant_id, member_id, paid_date, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '医疗消费明细';

-- 权限点（雪花/UUID_SHORT 避免固定 ID 冲突）
INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'medical:member:query',  '健康档案查询', 'medical', 'API', 0, 1100),
(UUID_SHORT(), 'medical:member:add',    '健康档案新增', 'medical', 'API', 0, 1110),
(UUID_SHORT(), 'medical:member:edit',   '健康档案修改', 'medical', 'API', 0, 1120),
(UUID_SHORT(), 'medical:member:delete', '健康档案删除', 'medical', 'API', 0, 1130),
(UUID_SHORT(), 'medical:visit:query',   '就诊记录查询', 'medical', 'API', 0, 1140),
(UUID_SHORT(), 'medical:visit:add',     '就诊记录新增', 'medical', 'API', 0, 1150),
(UUID_SHORT(), 'medical:visit:edit',    '就诊记录修改', 'medical', 'API', 0, 1160),
(UUID_SHORT(), 'medical:visit:delete',  '就诊记录删除', 'medical', 'API', 0, 1170),
(UUID_SHORT(), 'medical:expense:query', '医疗消费查询', 'medical', 'API', 0, 1180),
(UUID_SHORT(), 'medical:expense:add',   '医疗消费新增', 'medical', 'API', 0, 1190),
(UUID_SHORT(), 'medical:expense:edit',  '医疗消费修改', 'medical', 'API', 0, 1200),
(UUID_SHORT(), 'medical:expense:delete','医疗消费删除', 'medical', 'API', 0, 1210);

-- OWNER / ADMIN 全量权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.module = 'medical' AND p.status = 1 AND p.deleted = 0
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER 仅授予查询/新增/修改（不含删除，且受 PRIVATE 可见性隔离；VIEWER 不自动授权）
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.module = 'medical' AND p.status = 1 AND p.deleted = 0
    AND (p.perm_code LIKE '%:query' OR p.perm_code LIKE '%:add' OR p.perm_code LIKE '%:edit')
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code = 'MEMBER';
