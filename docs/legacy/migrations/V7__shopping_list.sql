-- =====================================================================
-- V7 · 购物 / 补货清单
-- 与资产库存打通：低库存/临期可一键进清单，买回后可按关联资产入库
-- =====================================================================

CREATE TABLE IF NOT EXISTS shopping_item (
    id            bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id     bigint        NOT NULL              COMMENT '租户ID',
    name          varchar(100)  NOT NULL              COMMENT '物品名称',
    category_id   bigint        NOT NULL DEFAULT 0    COMMENT '分类ID，复用 asset_category，0=未分类',
    quantity      decimal(12,3) NOT NULL DEFAULT 1    COMMENT '计划购买数量',
    unit          varchar(16)   NOT NULL DEFAULT '个' COMMENT '单位 个/袋/瓶/盒',
    status        varchar(16)   NOT NULL DEFAULT 'TODO' COMMENT '状态 TODO=待买 DONE=已购',
    source        varchar(16)   NOT NULL DEFAULT 'MANUAL' COMMENT '来源 MANUAL=手动 LOW_STOCK=库存不足 EXPIRING=临期',
    asset_id      bigint        NULL DEFAULT NULL     COMMENT '关联资产ID，补货建议进入清单时写入',
    stocked_in    tinyint       NOT NULL DEFAULT 0    COMMENT '是否已入库 1=是 0=否',
    stocked_at    datetime(3)   NULL DEFAULT NULL     COMMENT '入库时间',
    purchased_at  datetime(3)   NULL DEFAULT NULL     COMMENT '勾选已购时间',
    purchased_by  bigint        NULL DEFAULT NULL     COMMENT '勾选已购用户ID',
    remark        varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by     bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time   datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by     bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time   datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted       tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_status (tenant_id, status, deleted),
    KEY idx_tenant_category (tenant_id, category_id, deleted),
    KEY idx_tenant_asset (tenant_id, asset_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '购物/补货清单';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(61, 'shopping:item:query',  '购物清单查看', 'shopping', 'API', 0, 700),
(62, 'shopping:item:add',    '购物清单新增', 'shopping', 'API', 0, 710),
(63, 'shopping:item:edit',   '购物清单修改', 'shopping', 'API', 0, 720),
(64, 'shopping:item:delete', '购物清单删除', 'shopping', 'API', 0, 730);

-- OWNER / ADMIN：全部
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'shopping:item:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

-- MEMBER：家庭共享清单，允许增改删
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'shopping:item:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

-- VIEWER：只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'shopping:item:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
