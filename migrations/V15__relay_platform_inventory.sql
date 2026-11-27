-- =====================================================================
-- V15 上游平台库存盘点表（记录各中转平台剩余额度与折合人民币成本）
-- =====================================================================

CREATE TABLE IF NOT EXISTS relay_platform_inventory (
    id                 bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id          bigint        NOT NULL              COMMENT '租户ID',
    platform           varchar(64)   NOT NULL              COMMENT '上游平台名称',
    credit_currency    varchar(8)    NOT NULL DEFAULT 'USD' COMMENT '额度币种 USD/CNY',
    remaining_credit   decimal(14,4) NOT NULL DEFAULT 0.0000 COMMENT '当前剩余额度',
    remaining_cny      decimal(12,2) NOT NULL DEFAULT 0.00   COMMENT '当前剩余库存折合人民币(CNY)',
    low_threshold_cny  decimal(12,2) NOT NULL DEFAULT 0.00   COMMENT '低库存预警阈值(CNY, 0=不预警)',
    last_checked_at    datetime(3)   NULL DEFAULT NULL     COMMENT '最近盘点时间',
    remark             varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by          bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time        datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by          bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time        datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted            tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_platform_deleted (tenant_id, platform, deleted),
    KEY idx_tenant_platform (tenant_id, platform)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '上游平台库存盘点';
