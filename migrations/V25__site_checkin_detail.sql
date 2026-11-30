-- =====================================================================
-- V25 站点签到人员明细（记录同步自上游日志的每次用户签到明细，支持当日名单与签到排行榜）
-- =====================================================================

CREATE TABLE IF NOT EXISTS site_checkin_detail (
    id               bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id        bigint        NOT NULL              COMMENT '租户ID',
    site_name        varchar(100)  NOT NULL DEFAULT 'kunrouter' COMMENT '站点名称',
    checkin_date     date          NOT NULL              COMMENT '签到日期',
    checkin_time     datetime      NULL DEFAULT NULL     COMMENT '签到时间',
    username         varchar(128)  NOT NULL              COMMENT '上游用户名',
    upstream_user_id bigint        NULL DEFAULT NULL     COMMENT '上游用户ID',
    quota_amount     decimal(12,4) NOT NULL              COMMENT '奖励额度面值',
    quota_currency   varchar(8)    NOT NULL DEFAULT '🥚' COMMENT '额度单位',
    raw_quota        bigint        NULL DEFAULT NULL     COMMENT '原始额度(NewAPI quota)',
    estimated_cost   decimal(12,2) NULL DEFAULT NULL     COMMENT '折合参考成本(CNY)',
    external_id      bigint        NOT NULL              COMMENT '上游日志ID(去重)',
    create_by        bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time      datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by        bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time      datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted          tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_site_date (tenant_id, site_name, checkin_date, deleted),
    KEY idx_tenant_username (tenant_id, username, deleted),
    KEY idx_tenant_site_ext (tenant_id, site_name, external_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站点签到人员明细';
