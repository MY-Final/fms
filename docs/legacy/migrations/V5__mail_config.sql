-- =====================================================================
-- V5 · 后台邮件配置（Resend）
-- 全局单例配置，不再通过改 application.yml / 重启来换 API Key
-- =====================================================================

CREATE TABLE IF NOT EXISTS sys_mail_config (
    id                    bigint       NOT NULL              COMMENT '主键，固定为1',
    enabled               tinyint      NOT NULL DEFAULT 0    COMMENT '是否启用 1=是 0=否',
    provider              varchar(16)  NOT NULL DEFAULT 'RESEND' COMMENT '邮件服务商',
    from_address          varchar(255) NOT NULL              COMMENT '发件人，如 FMS <no-reply@example.com>',
    reply_to              varchar(255) NULL DEFAULT NULL     COMMENT '回复地址',
    api_key               varchar(512) NULL DEFAULT NULL     COMMENT 'Resend API Key，只写不读',
    base_url              varchar(255) NOT NULL DEFAULT 'https://api.resend.com' COMMENT 'API 地址',
    daily_limit           int          NOT NULL DEFAULT 90   COMMENT '每日全局发送上限',
    per_email_daily_limit int          NOT NULL DEFAULT 5    COMMENT '单邮箱每日上限',
    per_ip_daily_limit    int          NOT NULL DEFAULT 20   COMMENT '单 IP 每日上限',
    cooldown_seconds      int          NOT NULL DEFAULT 60   COMMENT '同邮箱同场景冷却秒数',
    code_ttl_seconds      int          NOT NULL DEFAULT 600  COMMENT '验证码有效期秒数',
    max_attempts          int          NOT NULL DEFAULT 5    COMMENT '验证码最大错误次数',
    create_by             bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time           datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by             bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time           datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted               tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '邮件服务配置';

INSERT IGNORE INTO sys_mail_config (
    id, enabled, provider, from_address, reply_to, api_key, base_url,
    daily_limit, per_email_daily_limit, per_ip_daily_limit,
    cooldown_seconds, code_ttl_seconds, max_attempts, create_by, update_by
) VALUES (
    1, 0, 'RESEND', 'FMS <no-reply@example.com>', NULL, NULL, 'https://api.resend.com',
    90, 5, 20, 60, 600, 5, 1, 1
);

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(59, 'system:mail:config', '邮件配置', 'system', 'API', 0, 650);

-- 敏感配置只给租户所有者
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'system:mail:config' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'OWNER';
