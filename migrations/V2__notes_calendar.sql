-- =====================================================================
-- V2 · 记事本 + 日程任务
-- 数据：租户级，SELF 数据范围按 create_by 过滤
-- =====================================================================

CREATE TABLE IF NOT EXISTS note_item (
    id          bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint        NOT NULL              COMMENT '租户ID',
    title       varchar(120)  NOT NULL              COMMENT '标题',
    content     mediumtext    NULL                  COMMENT 'Markdown 内容',
    pinned      tinyint       NOT NULL DEFAULT 0    COMMENT '是否置顶 1=是 0=否',
    create_by   bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_pinned_update (tenant_id, pinned, update_time, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '记事本';

CREATE TABLE IF NOT EXISTS calendar_item (
    id          bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint        NOT NULL              COMMENT '租户ID',
    item_type   varchar(16)   NOT NULL              COMMENT '类型 EVENT=日程 TASK=任务',
    title       varchar(120)  NOT NULL              COMMENT '标题',
    description varchar(2000) NULL DEFAULT NULL     COMMENT '描述',
    start_time  datetime(3)   NOT NULL              COMMENT '开始/到期时间',
    end_time    datetime(3)   NULL DEFAULT NULL     COMMENT '结束时间',
    all_day     tinyint       NOT NULL DEFAULT 0    COMMENT '是否全天 1=是 0=否',
    status      varchar(16)   NOT NULL DEFAULT 'OPEN' COMMENT '状态 OPEN/DONE/CANCELLED',
    priority    varchar(16)   NOT NULL DEFAULT 'NORMAL' COMMENT '优先级 LOW/NORMAL/HIGH',
    color       varchar(16)   NULL DEFAULT NULL     COMMENT '颜色 #RRGGBB',
    create_by   bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_start (tenant_id, start_time, deleted),
    KEY idx_tenant_type_status (tenant_id, item_type, status, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '日程与任务';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(50, 'note:item:query',     '笔记查询', 'note',     'API', 0, 700),
(51, 'note:item:add',       '笔记新增', 'note',     'API', 0, 710),
(52, 'note:item:edit',      '笔记修改', 'note',     'API', 0, 720),
(53, 'note:item:delete',    '笔记删除', 'note',     'API', 0, 730),
(54, 'calendar:item:query', '日程查询', 'calendar', 'API', 0, 740),
(55, 'calendar:item:add',   '日程新增', 'calendar', 'API', 0, 750),
(56, 'calendar:item:edit',  '日程修改', 'calendar', 'API', 0, 760),
(57, 'calendar:item:delete','日程删除', 'calendar', 'API', 0, 770);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'note:item:query', 'note:item:add', 'note:item:edit', 'note:item:delete',
    'calendar:item:query', 'calendar:item:add', 'calendar:item:edit', 'calendar:item:delete'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'note:item:query', 'note:item:add', 'note:item:edit',
    'calendar:item:query', 'calendar:item:add', 'calendar:item:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'note:item:query', 'calendar:item:query'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
