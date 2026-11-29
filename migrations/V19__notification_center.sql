-- =====================================================================
-- V19 · 统一提醒中心（站内通知收件箱 + 自定义提醒 + 多渠道）
-- =====================================================================

-- 1. 幂等扩展 sys_notification_config
SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN wecom_enabled tinyint NOT NULL DEFAULT 0 COMMENT ''企业微信开关 1=开 0=关'' AFTER gotify_priority',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'wecom_enabled'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN wecom_webhook varchar(500) NULL DEFAULT NULL COMMENT ''企业微信机器人 Webhook'' AFTER wecom_enabled',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'wecom_webhook'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN telegram_enabled tinyint NOT NULL DEFAULT 0 COMMENT ''Telegram 开关 1=开 0=关'' AFTER wecom_webhook',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'telegram_enabled'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN telegram_bot_token varchar(255) NULL DEFAULT NULL COMMENT ''Telegram Bot Token'' AFTER telegram_enabled',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'telegram_bot_token'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN telegram_chat_id varchar(100) NULL DEFAULT NULL COMMENT ''Telegram Chat ID'' AFTER telegram_bot_token',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'telegram_chat_id'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN bark_enabled tinyint NOT NULL DEFAULT 0 COMMENT ''Bark 开关 1=开 0=关'' AFTER telegram_chat_id',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'bark_enabled'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN bark_url varchar(255) NULL DEFAULT NULL COMMENT ''Bark 服务地址'' AFTER bark_enabled',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'bark_url'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN bark_device_key varchar(255) NULL DEFAULT NULL COMMENT ''Bark Device Key'' AFTER bark_url',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'bark_device_key'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN ntfy_enabled tinyint NOT NULL DEFAULT 0 COMMENT ''ntfy 开关 1=开 0=关'' AFTER bark_device_key',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'ntfy_enabled'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN ntfy_server varchar(255) NULL DEFAULT NULL COMMENT ''ntfy 服务地址'' AFTER ntfy_enabled',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'ntfy_server'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN ntfy_topic varchar(100) NULL DEFAULT NULL COMMENT ''ntfy Topic'' AFTER ntfy_server',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'ntfy_topic'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN ntfy_token varchar(255) NULL DEFAULT NULL COMMENT ''ntfy Token'' AFTER ntfy_topic',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'ntfy_token'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN webhook_enabled tinyint NOT NULL DEFAULT 0 COMMENT ''通用 Webhook 开关 1=开 0=关'' AFTER ntfy_token',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'webhook_enabled'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN webhook_url varchar(500) NULL DEFAULT NULL COMMENT ''通用 Webhook URL'' AFTER webhook_enabled',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'webhook_url'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE sys_notification_config ADD COLUMN webhook_secret varchar(255) NULL DEFAULT NULL COMMENT ''通用 Webhook 签名密钥'' AFTER webhook_url',
              'SELECT 1')
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_notification_config' AND COLUMN_NAME = 'webhook_secret'
);
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 2. 初始化事件 × 渠道默认规则（已存在则忽略）
INSERT IGNORE INTO sys_notification_rule (id, event_type, channel, enabled, create_by, update_by)
SELECT UUID_SHORT(), e.event_type, c.channel, 0, 1, 1
FROM (
    SELECT 'USER_REGISTERED' AS event_type
    UNION ALL SELECT 'PASSWORD_RESET'
    UNION ALL SELECT 'ASSET_EXPIRING'
    UNION ALL SELECT 'SUBSCRIPTION_EXPIRING'
    UNION ALL SELECT 'BILL_DUE'
    UNION ALL SELECT 'OPERATING_COST_EXPIRING'
    UNION ALL SELECT 'MEDICAL_FOLLOW_UP'
    UNION ALL SELECT 'CUSTOM_REMINDER'
) e
CROSS JOIN (
    SELECT 'EMAIL' AS channel
    UNION ALL SELECT 'GOTIFY'
    UNION ALL SELECT 'WECOM'
    UNION ALL SELECT 'TELEGRAM'
    UNION ALL SELECT 'BARK'
    UNION ALL SELECT 'NTFY'
    UNION ALL SELECT 'WEBHOOK'
) c;

-- 3. 站内通知收件箱
CREATE TABLE IF NOT EXISTS sys_inbox_notification (
    id          bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint        NOT NULL              COMMENT '租户ID',
    user_id     bigint        NOT NULL              COMMENT '接收用户ID',
    event_type  varchar(32)   NOT NULL              COMMENT '事件类型',
    title       varchar(200)  NOT NULL              COMMENT '通知标题',
    content     varchar(2000) NOT NULL              COMMENT '通知内容',
    biz_type    varchar(32)   NULL DEFAULT NULL     COMMENT '业务类型(ASSET/SUBSCRIPTION/BILL/OPERATING_COST/MEDICAL_VISIT/REMINDER)',
    biz_id      bigint        NULL DEFAULT NULL     COMMENT '业务主键ID',
    read_at     datetime(3)   NULL DEFAULT NULL     COMMENT '已读时间',
    create_by   bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_inbox_user_read (tenant_id, user_id, deleted, read_at, create_time),
    KEY idx_inbox_user_time (tenant_id, user_id, deleted, create_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '站内通知收件箱';

-- 4. 自定义提醒
CREATE TABLE IF NOT EXISTS sys_custom_reminder (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    creator_user_id bigint        NOT NULL              COMMENT '创建用户ID',
    title           varchar(120)  NOT NULL              COMMENT '提醒标题',
    content         varchar(1000) NOT NULL DEFAULT ''   COMMENT '提醒内容',
    next_fire_at    datetime(3)   NOT NULL              COMMENT '下次触发时间',
    repeat_type     varchar(16)   NOT NULL DEFAULT 'NONE' COMMENT '重复类型 NONE/DAILY/WEEKLY/MONTHLY/YEARLY',
    repeat_until    date          NULL DEFAULT NULL     COMMENT '重复截止日期',
    notify_scope    varchar(16)   NOT NULL DEFAULT 'SELF' COMMENT '通知范围 SELF/TENANT',
    enabled         tinyint       NOT NULL DEFAULT 1    COMMENT '是否启用 1=启用 0=停用',
    last_fired_at   datetime(3)   NULL DEFAULT NULL     COMMENT '上次触发时间',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_reminder_due (tenant_id, enabled, next_fire_at, deleted),
    KEY idx_reminder_creator (tenant_id, creator_user_id, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '自定义提醒';

-- 5. 权限点与角色授权
INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(UUID_SHORT(), 'system:inbox:query',    '站内通知查看',   'system', 'API', 0, 670),
(UUID_SHORT(), 'system:inbox:edit',     '站内通知操作',   'system', 'API', 0, 671),
(UUID_SHORT(), 'system:reminder:query', '自定义提醒查看', 'system', 'API', 0, 672),
(UUID_SHORT(), 'system:reminder:add',   '自定义提醒新增', 'system', 'API', 0, 673),
(UUID_SHORT(), 'system:reminder:edit',  '自定义提醒修改', 'system', 'API', 0, 674),
(UUID_SHORT(), 'system:reminder:delete','自定义提醒删除', 'system', 'API', 0, 675),
(UUID_SHORT(), 'system:reminder:tenant','全租户提醒创建', 'system', 'API', 0, 676);

-- 收件箱与个人提醒：所有内置角色（OWNER/ADMIN/MEMBER/VIEWER）均授予
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'system:inbox:query',
    'system:inbox:edit',
    'system:reminder:query',
    'system:reminder:add',
    'system:reminder:edit',
    'system:reminder:delete'
) AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN', 'MEMBER', 'VIEWER');

-- 全租户提醒权限：仅 OWNER/ADMIN
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:reminder:tenant' AND p.status = 1
WHERE r.is_system = 1 AND r.deleted = 0 AND r.role_code IN ('OWNER', 'ADMIN');
