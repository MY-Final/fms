-- =====================================================================
-- V24 · 客户档案（客户主数据）
-- 收入/签到里的客户名是自由文本，档案用于把同一客户的不同写法合并到一起。
-- =====================================================================

CREATE TABLE IF NOT EXISTS relay_customer (
    id          bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint        NOT NULL              COMMENT '租户ID',
    name        varchar(100)  NOT NULL              COMMENT '客户主名(展示与聚合口径)',
    aliases     varchar(1000) NULL DEFAULT NULL     COMMENT '别名,逗号分隔:收入里该客户的其他写法',
    tags        varchar(255)  NULL DEFAULT NULL     COMMENT '标签,逗号分隔',
    remark      varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    status      tinyint       NOT NULL DEFAULT 1    COMMENT '状态 1=启用 0=停用',
    create_by   bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_name (tenant_id, name, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '客户档案';
