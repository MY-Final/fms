-- =====================================================================
-- V4 · 附件分片上传、断点续传与秒传
-- 分片先以独立对象暂存，完成后由 MinIO composeObject 合并
-- =====================================================================

CREATE TABLE IF NOT EXISTS asset_upload_session (
    id             bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id      bigint       NOT NULL              COMMENT '租户ID',
    biz_type       varchar(32)  NOT NULL              COMMENT '业务类型',
    biz_id         bigint       NOT NULL              COMMENT '业务主键ID',
    file_name      varchar(200) NOT NULL              COMMENT '原始文件名',
    file_size      bigint       NOT NULL              COMMENT '文件字节数',
    content_type   varchar(100) NULL DEFAULT NULL     COMMENT 'MIME 类型',
    file_md5       char(32)     NOT NULL              COMMENT '文件MD5，用于秒传和续传匹配',
    storage_provider varchar(32) NOT NULL             COMMENT '存储类型 MINIO/LOCAL/OSS',
    bucket         varchar(100) NULL DEFAULT NULL     COMMENT 'bucket/容器名',
    part_size      bigint       NOT NULL              COMMENT '分片大小（字节）',
    total_parts    int          NOT NULL              COMMENT '分片总数',
    part_prefix    varchar(500) NOT NULL              COMMENT '分片对象前缀',
    final_file_key varchar(500) NOT NULL              COMMENT '合并后的对象 key',
    status         varchar(16)  NOT NULL DEFAULT 'UPLOADING' COMMENT 'UPLOADING/COMPLETED/ABORTED',
    attachment_id  bigint       NULL DEFAULT NULL     COMMENT '完成后生成的附件ID',
    expire_time    datetime(3)  NOT NULL              COMMENT '过期时间',
    create_by      bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time    datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by      bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time    datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted        tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_user_file (tenant_id, create_by, biz_type, biz_id, file_md5, file_size, status),
    KEY idx_status_expire (status, expire_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '附件分片上传会话';

CREATE TABLE IF NOT EXISTS asset_upload_part (
    id          bigint      NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint      NOT NULL              COMMENT '租户ID',
    session_id  bigint      NOT NULL              COMMENT '上传会话ID',
    part_number int         NOT NULL              COMMENT '分片序号，从1开始',
    part_size   bigint      NOT NULL              COMMENT '分片字节数',
    create_time datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_session_part (tenant_id, session_id, part_number),
    KEY idx_session (tenant_id, session_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '附件分片记录';

SET @ddl = (
    SELECT IF(COUNT(*) = 0,
              'ALTER TABLE asset_attachment ADD INDEX idx_tenant_md5 (tenant_id, file_md5, file_size)',
              'SELECT 1')
    FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'asset_attachment'
      AND INDEX_NAME = 'idx_tenant_md5'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
