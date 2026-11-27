-- =====================================================================
-- V6 · 到期提醒与通知事件
-- Gotify / Resend 双通道，事件可勾选
-- =====================================================================

CREATE TABLE IF NOT EXISTS sys_notification_config (
    id             bigint       NOT NULL              COMMENT '主键，固定为1',
    email_enabled  tinyint      NOT NULL DEFAULT 0    COMMENT '邮件通知开关 1=开 0=关',
    notify_email   varchar(255) NULL DEFAULT NULL     COMMENT '管理员接收通知的邮箱',
    reminder_days  int          NOT NULL DEFAULT 7    COMMENT '提前提醒天数',
    gotify_enabled tinyint      NOT NULL DEFAULT 0    COMMENT 'Gotify 开关 1=开 0=关',
    gotify_url     varchar(255) NULL DEFAULT NULL     COMMENT 'Gotify 服务地址',
    gotify_token   varchar(255) NULL DEFAULT NULL     COMMENT 'Gotify App Token，只写不读',
    gotify_priority int         NOT NULL DEFAULT 5    COMMENT 'Gotify 消息优先级',
    create_by      bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time    datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by      bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time    datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted        tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '通知提醒配置';

CREATE TABLE IF NOT EXISTS sys_notification_rule (
    id          bigint      NOT NULL              COMMENT '主键(雪花ID)',
    event_type  varchar(32) NOT NULL              COMMENT '事件类型',
    channel     varchar(16) NOT NULL              COMMENT '通道 EMAIL/GOTIFY',
    enabled     tinyint     NOT NULL DEFAULT 0    COMMENT '是否启用 1=是 0=否',
    create_by   bigint      NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint      NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint     NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_event_channel (event_type, channel)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '通知事件订阅';

INSERT IGNORE INTO sys_notification_config (
    id, email_enabled, notify_email, reminder_days,
    gotify_enabled, gotify_url, gotify_token, gotify_priority, create_by, update_by
) VALUES (1, 0, NULL, 7, 0, NULL, NULL, 5, 1, 1);

INSERT IGNORE INTO sys_notification_rule (id, event_type, channel, enabled, create_by, update_by) VALUES
(1, 'USER_REGISTERED',      'EMAIL',  0, 1, 1),
(2, 'USER_REGISTERED',      'GOTIFY', 0, 1, 1),
(3, 'PASSWORD_RESET',       'EMAIL',  0, 1, 1),
(4, 'PASSWORD_RESET',       'GOTIFY', 0, 1, 1),
(5, 'ASSET_EXPIRING',       'EMAIL',  0, 1, 1),
(6, 'ASSET_EXPIRING',       'GOTIFY', 0, 1, 1),
(7, 'SUBSCRIPTION_EXPIRING','EMAIL',  0, 1, 1),
(8, 'SUBSCRIPTION_EXPIRING','GOTIFY', 0, 1, 1);

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(60, 'system:notify:config', '通知提醒配置', 'system', 'API', 0, 660);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:notify:config' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'OWNER';
