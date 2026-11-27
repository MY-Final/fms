-- =====================================================================
-- V14 站点数据同步配置（NewAPI / kunrouter BaseURL 与加密 Token）
-- =====================================================================

CREATE TABLE IF NOT EXISTS relay_sync_config (
    id                bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id         bigint        NOT NULL              COMMENT '租户ID',
    site_name         varchar(100)  NOT NULL DEFAULT 'kunrouter' COMMENT '站点名称',
    provider          varchar(32)   NOT NULL DEFAULT 'newapi'    COMMENT '数据源类型 newapi',
    base_url          varchar(255)  NOT NULL DEFAULT ''          COMMENT '站点 BaseURL',
    access_token      text          NULL DEFAULT NULL            COMMENT '加密存储的访问 Token (AES-256-GCM)',
    api_user_id       varchar(64)   NOT NULL DEFAULT '1'         COMMENT 'New-Api-User 请求头标识',
    excluded_users    varchar(500)  NOT NULL DEFAULT 'final,final_test,bot' COMMENT '收入同步排除用户名(逗号分隔)',
    last_sync_at      datetime(3)   NULL DEFAULT NULL            COMMENT '最近同步时间',
    last_sync_status  varchar(32)   NULL DEFAULT NULL            COMMENT '最近同步状态 SUCCESS/FAILED',
    last_sync_message varchar(500)  NULL DEFAULT NULL            COMMENT '最近同步结果摘要',
    create_by         bigint        NOT NULL DEFAULT 0           COMMENT '创建人',
    create_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by         bigint        NOT NULL DEFAULT 0           COMMENT '更新人',
    update_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted           tinyint       NOT NULL DEFAULT 0           COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_site_deleted (tenant_id, provider, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站点数据同步配置';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(86, 'system:sync:config', '数据同步配置', 'system', 'API', 0, 1010),
(87, 'relay:sync:run',     '经营数据同步', 'relay',  'API', 0, 1020);

-- OWNER / ADMIN：全部权限
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN ('system:sync:config', 'relay:sync:run') AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：允许触发经营数据同步
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:sync:run' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';
