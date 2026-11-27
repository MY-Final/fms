-- =====================================================================
-- V16 站点数据同步配置增加定时自动同步开关
-- =====================================================================

ALTER TABLE relay_sync_config
    ADD COLUMN auto_sync_enabled tinyint NOT NULL DEFAULT 1 COMMENT '是否开启定时自动同步 1=开启 0=关闭' AFTER excluded_users;
