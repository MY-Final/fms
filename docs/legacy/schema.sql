-- =====================================================================
-- FMS 资产管理系统 · 表结构
-- 目标库: MySQL 8.0+   字符集: utf8mb4   排序规则: utf8mb4_general_ci
-- 版本: v0.17.0  日期: 2026-11-27
-- 说明: 全部 CREATE TABLE IF NOT EXISTS，可重复执行；示例数据在文件末尾
-- ---------------------------------------------------------------------
-- 通用字段约定（所有业务表一致，AI 生成代码时必须遵守）
--   id           bigint      雪花ID，应用层生成（MyBatis-Plus IdType.ASSIGN_ID）
--   tenant_id    bigint      租户ID，非 0；由多租户插件自动注入，SQL 里不要手写
--   create_by    bigint      创建人用户ID（0=系统）
--   create_time  datetime(3) 创建时间
--   update_by    bigint      更新人用户ID
--   update_time  datetime(3) 更新时间
--   deleted      tinyint     逻辑删除 0=正常 1=已删除
--   version      int         乐观锁版本号（仅并发敏感表）
-- 其他约定
--   金额 decimal(12,2) / 数量 decimal(12,3) / 时间 datetime(3)
--   枚举列用 varchar 存大写下划线 code（如 DURABLE、IN_USE），不用数字魔法值
--   索引一律以 tenant_id 打头
--   逻辑删除表上的唯一索引只加在"业务编码"类可空列上；重名校验在应用层做
--   关系表 / 流水表物理删除，不设 deleted
-- ---------------------------------------------------------------------
-- 权限模型（细粒度 RBAC）
--   sys_permission        权限点字典（全局，不区分租户）
--   sys_role              角色（租户内自定义 + 内置系统角色）
--   sys_role_permission   角色 ↔ 权限点
--   sys_user_tenant_role  成员 ↔ 角色（同一租户内可多角色）
-- =====================================================================

SET NAMES utf8mb4;

-- =====================================================================
-- 一、租户与账号
-- =====================================================================

-- 租户（一个租户 = 一个数据空间，如"我家""爸妈家""我的工作室"）
CREATE TABLE IF NOT EXISTS sys_tenant (
    id            bigint       NOT NULL                COMMENT '主键(雪花ID)',
    tenant_code   varchar(32)  NOT NULL                COMMENT '租户编码，全局唯一',
    tenant_name   varchar(64)  NOT NULL                COMMENT '租户名称',
    owner_user_id bigint       NULL     DEFAULT NULL   COMMENT '租户所有者用户ID',
    contact_name  varchar(32)  NULL     DEFAULT NULL   COMMENT '联系人',
    contact_phone varchar(20)  NULL     DEFAULT NULL   COMMENT '联系电话',
    status        tinyint      NOT NULL DEFAULT 1      COMMENT '状态 1=正常 0=停用',
    expire_time   datetime(3)  NULL     DEFAULT NULL   COMMENT '到期时间，NULL=永久',
    sort          int          NOT NULL DEFAULT 0      COMMENT '排序',
    remark        varchar(500) NULL     DEFAULT NULL   COMMENT '备注',
    create_by     bigint       NOT NULL DEFAULT 0      COMMENT '创建人',
    create_time   datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by     bigint       NOT NULL DEFAULT 0      COMMENT '更新人',
    update_time   datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted       tinyint      NOT NULL DEFAULT 0      COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_code (tenant_code)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '租户';

-- 用户（全局账号，不区分租户；一个账号可加入任意多个租户）
-- 注意：本表参与登录，必须加入多租户插件忽略清单
CREATE TABLE IF NOT EXISTS sys_user (
    id              bigint       NOT NULL              COMMENT '主键(雪花ID)',
    username        varchar(32)  NOT NULL              COMMENT '登录账号，全局唯一',
    password        varchar(100) NOT NULL              COMMENT '密码，BCrypt 密文（$2a$ 前缀）',
    nickname        varchar(32)  NOT NULL DEFAULT ''   COMMENT '昵称',
    real_name       varchar(32)  NULL     DEFAULT NULL COMMENT '真实姓名',
    phone           varchar(20)  NULL     DEFAULT NULL COMMENT '手机号',
    email           varchar(64)  NULL     DEFAULT NULL COMMENT '邮箱（注册验证用，唯一，可空）',
    email_verified_at datetime(3) NULL    DEFAULT NULL COMMENT '邮箱验证时间',
    avatar          varchar(500) NULL     DEFAULT NULL COMMENT '头像地址',
    gender          tinyint      NOT NULL DEFAULT 0    COMMENT '性别 0=未知 1=男 2=女',
    status          tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=正常 0=停用',
    is_platform_admin tinyint    NOT NULL DEFAULT 0    COMMENT '是否平台超管 1=是（跨租户，不受租户权限约束）',
    last_login_time datetime(3)  NULL     DEFAULT NULL COMMENT '最后登录时间',
    last_login_ip   varchar(45)  NULL     DEFAULT NULL COMMENT '最后登录IP',
    pwd_update_time datetime(3)  NULL     DEFAULT NULL COMMENT '密码最后修改时间',
    remark          varchar(500) NULL     DEFAULT NULL COMMENT '备注',
    create_by       bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_username (username),
    UNIQUE KEY uk_user_email (email),
    KEY idx_user_phone (phone)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户';

-- 成员关系（账号 ↔ 租户）。一个账号可同时属于多个租户，角色在 sys_user_tenant_role 里
-- 说明：关系表物理删除（退出租户即删行），禁用成员用 status = 0
CREATE TABLE IF NOT EXISTS sys_user_tenant (
    id                 bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id          bigint       NOT NULL              COMMENT '租户ID',
    user_id            bigint       NOT NULL              COMMENT '用户ID',
    nickname_in_tenant varchar(32)  NULL DEFAULT NULL     COMMENT '租户内显示名（如"老爸"）',
    status             tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=正常 0=已禁用/已移除',
    join_time          datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '加入时间',
    last_active_time   datetime(3)  NULL DEFAULT NULL     COMMENT '最后活跃时间',
    create_by          bigint       NOT NULL DEFAULT 0    COMMENT '创建人(邀请人)',
    create_time        datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by          bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time        datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_user (tenant_id, user_id),
    KEY idx_user (user_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户-租户关系(成员)';

-- 登录日志（追加写，不更新不删除；tenant_id 可空，因为登录时可能还没选租户）
CREATE TABLE IF NOT EXISTS sys_login_log (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NULL DEFAULT NULL     COMMENT '登录时选择的租户ID，未选为空',
    user_id     bigint       NULL DEFAULT NULL     COMMENT '用户ID，账号不存在时为空',
    username    varchar(32)  NOT NULL DEFAULT ''   COMMENT '登录账号（原样记录，便于排查）',
    login_type  varchar(16)  NOT NULL DEFAULT 'PASSWORD' COMMENT '登录方式 PASSWORD/SMS/REFRESH',
    success     tinyint      NOT NULL DEFAULT 1    COMMENT '是否成功 1=成功 0=失败',
    message     varchar(200) NULL DEFAULT NULL     COMMENT '失败原因/备注',
    ip          varchar(45)  NULL DEFAULT NULL     COMMENT '客户端IP',
    ip_location varchar(64)  NULL DEFAULT NULL     COMMENT 'IP归属地',
    user_agent  varchar(500) NULL DEFAULT NULL     COMMENT 'UA',
    login_time  datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '登录时间',
    PRIMARY KEY (id),
    KEY idx_user_time (user_id, login_time),
    KEY idx_tenant_time (tenant_id, login_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '登录日志';

-- 租户邀请（邀请注册 / 已有账号加入）。一个邀请对应一个角色，可限制次数与有效期
CREATE TABLE IF NOT EXISTS sys_tenant_invite (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NOT NULL              COMMENT '租户ID',
    invite_code varchar(32)  NOT NULL              COMMENT '邀请码（URL 安全，全局唯一）',
    role_id     bigint       NOT NULL              COMMENT '加入后分配的角色ID',
    max_uses    int          NOT NULL DEFAULT 1    COMMENT '最大使用次数',
    used_count  int          NOT NULL DEFAULT 0    COMMENT '已使用次数',
    expire_time datetime(3)  NOT NULL              COMMENT '过期时间',
    status      tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=有效 0=已撤销',
    remark      varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_invite_code (invite_code),
    KEY idx_tenant_status (tenant_id, status, expire_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '租户邀请';

-- =====================================================================
-- 二、角色与权限（细粒度 RBAC）
-- =====================================================================

-- 权限点字典（全局，所有租户共用一套 code；由开发在加接口时登记）
CREATE TABLE IF NOT EXISTS sys_permission (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    perm_code   varchar(64)  NOT NULL              COMMENT '权限码 {模块}:{资源}:{动作}，如 asset:item:add',
    perm_name   varchar(64)  NOT NULL              COMMENT '权限名称',
    module      varchar(32)  NOT NULL              COMMENT '所属模块 asset/system',
    perm_type   varchar(16)  NOT NULL DEFAULT 'API' COMMENT '类型 MENU=菜单 BUTTON=按钮 API=接口',
    parent_id   bigint       NOT NULL DEFAULT 0    COMMENT '父权限ID，0=根',
    sort        int          NOT NULL DEFAULT 0    COMMENT '排序',
    status      tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=启用 0=停用',
    remark      varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_perm_code (perm_code),
    KEY idx_module (module, status)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '权限点字典';

-- 角色（每个租户自带一套；内置角色 is_system=1 不可删改 code）
CREATE TABLE IF NOT EXISTS sys_role (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NOT NULL              COMMENT '租户ID',
    role_code   varchar(32)  NOT NULL              COMMENT '角色编码，租户内唯一，如 OWNER/MEMBER/CHILD',
    role_name   varchar(32)  NOT NULL              COMMENT '角色名称，如 所有者/成员/孩子',
    data_scope  varchar(16)  NOT NULL DEFAULT 'ALL' COMMENT '数据范围 ALL=租户内全部 SELF=仅本人相关',
    is_system   tinyint      NOT NULL DEFAULT 0    COMMENT '是否内置角色 1=是(不可删除) 0=自定义',
    sort        int          NOT NULL DEFAULT 0    COMMENT '排序',
    status      tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=启用 0=停用',
    remark      varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_role_code (tenant_id, role_code),
    KEY idx_tenant_status (tenant_id, status)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色';

-- 角色-权限点（物理删除）
CREATE TABLE IF NOT EXISTS sys_role_permission (
    id          bigint      NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint      NOT NULL              COMMENT '租户ID',
    role_id     bigint      NOT NULL              COMMENT '角色ID',
    perm_id     bigint      NOT NULL              COMMENT '权限点ID',
    create_by   bigint      NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_role_perm (role_id, perm_id),
    KEY idx_tenant_perm (tenant_id, perm_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '角色-权限点';

-- 成员-角色（同一租户内一个成员可挂多个角色；物理删除）
CREATE TABLE IF NOT EXISTS sys_user_tenant_role (
    id          bigint      NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint      NOT NULL              COMMENT '租户ID',
    user_id     bigint      NOT NULL              COMMENT '用户ID',
    role_id     bigint      NOT NULL              COMMENT '角色ID（必须属于同一 tenant_id）',
    create_by   bigint      NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_user_role (tenant_id, user_id, role_id),
    KEY idx_tenant_role (tenant_id, role_id),
    KEY idx_user (user_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '成员-角色';

-- =====================================================================
-- 三、资产基础数据
-- =====================================================================

-- 物品分类（树结构，如 3C数码/手机、食品/零食、家居/清洁）
CREATE TABLE IF NOT EXISTS asset_category (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NOT NULL              COMMENT '租户ID',
    parent_id   bigint       NOT NULL DEFAULT 0    COMMENT '父分类ID，0=根节点',
    name        varchar(64)  NOT NULL              COMMENT '分类名称',
    code        varchar(32)  NULL DEFAULT NULL     COMMENT '分类编码（可空，业务标识，如 PHONE）',
    level       tinyint      NOT NULL DEFAULT 1    COMMENT '层级，从1开始',
    path        varchar(500) NOT NULL DEFAULT ''   COMMENT '层级路径，如 /1001/1002/（含自身ID）',
    icon        varchar(64)  NULL DEFAULT NULL     COMMENT '图标',
    sort        int          NOT NULL DEFAULT 0    COMMENT '同级排序，越小越前',
    remark      varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_category_code (tenant_id, code),
    KEY idx_tenant_parent (tenant_id, parent_id, sort)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '物品分类';

-- 存放位置（树结构，如 家/次卧/衣柜、公司/工位）
CREATE TABLE IF NOT EXISTS asset_location (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NOT NULL              COMMENT '租户ID',
    parent_id   bigint       NOT NULL DEFAULT 0    COMMENT '父位置ID，0=根节点',
    name        varchar(64)  NOT NULL              COMMENT '位置名称',
    level       tinyint      NOT NULL DEFAULT 1    COMMENT '层级，从1开始',
    path        varchar(500) NOT NULL DEFAULT ''   COMMENT '层级路径，如 /2001/2002/',
    sort        int          NOT NULL DEFAULT 0    COMMENT '同级排序',
    remark      varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_parent (tenant_id, parent_id, sort)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '存放位置';

-- =====================================================================
-- 四、资产主表
-- =====================================================================

-- 资产/物品（一张表两种形态）
--   kind = DURABLE    耐用品：3C、家电、家具。quantity 恒为 1，关心 sn / 保修 / 当前估值
--   kind = CONSUMABLE 消耗品：食品、日化。关心 quantity / unit / expire_date / warn_quantity
CREATE TABLE IF NOT EXISTS asset_item (
    id               bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id        bigint        NOT NULL              COMMENT '租户ID',
    asset_code       varchar(32)   NULL DEFAULT NULL     COMMENT '资产编号（可空，如 3C-2026-001）',
    kind             varchar(16)   NOT NULL              COMMENT '类型 DURABLE=耐用品 CONSUMABLE=消耗品',
    category_id      bigint        NOT NULL DEFAULT 0    COMMENT '分类ID，0=未分类',
    location_id      bigint        NOT NULL DEFAULT 0    COMMENT '存放位置ID，0=未指定',
    name             varchar(100)  NOT NULL              COMMENT '名称，如 iPhone 15 Pro',
    search_pinyin    varchar(255)  NULL DEFAULT NULL     COMMENT '名称/品牌/型号/规格的全拼（小写，无空格），用于拼音搜索',
    search_initials  varchar(128)  NULL DEFAULT NULL     COMMENT '名称/品牌/型号/规格的拼音首字母，用于简拼搜索',
    brand            varchar(64)   NULL DEFAULT NULL     COMMENT '品牌',
    model            varchar(100)  NULL DEFAULT NULL     COMMENT '型号',
    spec             varchar(200)  NULL DEFAULT NULL     COMMENT '规格，如 256G 原色钛金属',
    barcode          varchar(64)   NULL DEFAULT NULL     COMMENT '条码，扫码录入用',
    sn               varchar(100)  NULL DEFAULT NULL     COMMENT '序列号/IMEI，耐用品必填（应用层校验）',
    unit             varchar(16)   NOT NULL DEFAULT '个' COMMENT '单位 个/瓶/袋/g/kg',
    quantity         decimal(12,3) NOT NULL DEFAULT 1    COMMENT '当前数量（耐用品固定 1）',
    warn_quantity    decimal(12,3) NULL DEFAULT NULL     COMMENT '库存预警阈值，消耗品用',
    purchase_date    date          NULL DEFAULT NULL     COMMENT '购买日期',
    purchase_price   decimal(12,2) NULL DEFAULT NULL     COMMENT '购买单价',
    currency         char(3)       NOT NULL DEFAULT 'CNY' COMMENT '币种',
    purchase_channel varchar(64)   NULL DEFAULT NULL     COMMENT '购买渠道，如 京东/淘宝/线下',
    current_value    decimal(12,2) NULL DEFAULT NULL     COMMENT '当前估值（手动维护，可选）',
    warranty_end     date          NULL DEFAULT NULL     COMMENT '保修截止日，耐用品用',
    expire_date      date          NULL DEFAULT NULL     COMMENT '过期日，消耗品用',
    status           varchar(16)   NOT NULL DEFAULT 'IN_USE' COMMENT '状态 IN_USE=在用 IDLE=闲置 LENT=借出 REPAIRING=维修中 SOLD=已出售 SCRAPPED=已报废 LOST=已丢失 DEPLETED=已耗尽',
    owner_user_id    bigint        NULL DEFAULT NULL     COMMENT '使用人/持有人用户ID',
    cover_url        varchar(500)  NULL DEFAULT NULL     COMMENT '封面图地址（详细图片见 asset_attachment）',
    tags             varchar(255)  NULL DEFAULT NULL     COMMENT '标签，英文逗号分隔，如 工作,出差',
    attrs            json          NULL DEFAULT NULL     COMMENT '扩展属性，如 {"color":"原色","capacity":"256G"}',
    remark           varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    version          int           NOT NULL DEFAULT 0    COMMENT '乐观锁版本号',
    create_by        bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time      datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by        bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time      datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted          tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    UNIQUE KEY uk_item_code (tenant_id, asset_code),
    KEY idx_tenant_category (tenant_id, category_id, deleted),
    KEY idx_tenant_location (tenant_id, location_id, deleted),
    KEY idx_tenant_kind_status (tenant_id, kind, status, deleted),
    KEY idx_tenant_pinyin (tenant_id, search_pinyin),
    KEY idx_tenant_expire (tenant_id, expire_date),
    KEY idx_tenant_sn (tenant_id, sn),
    KEY idx_tenant_barcode (tenant_id, barcode)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '资产/物品';

-- 库存与状态流水（追加写，只增不改不删）
-- 耐用品：IN 购入 / ADJUST 盘点修正 / BORROW 借出 / RETURN 归还 / REPAIR 送修 / REPAIR_BACK 修回 / SOLD 出售 / SCRAP 报废 / LOST 丢失
-- 消耗品：IN 入库 / OUT 消耗 / ADJUST 盘点修正 / SCRAP 丢弃
CREATE TABLE IF NOT EXISTS asset_stock_log (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    item_id         bigint        NOT NULL              COMMENT '资产ID',
    biz_type        varchar(24)   NOT NULL              COMMENT '业务类型 见上方注释',
    change_quantity decimal(12,3) NOT NULL DEFAULT 0    COMMENT '数量变动，入库为正，消耗/丢弃为负',
    before_quantity decimal(12,3) NOT NULL DEFAULT 0    COMMENT '变动前数量',
    after_quantity  decimal(12,3) NOT NULL DEFAULT 0    COMMENT '变动后数量',
    before_status   varchar(16)   NULL DEFAULT NULL     COMMENT '变动前状态',
    after_status    varchar(16)   NULL DEFAULT NULL     COMMENT '变动后状态',
    unit_price      decimal(12,2) NULL DEFAULT NULL     COMMENT '单价（入库/出售时有意义）',
    amount          decimal(12,2) NULL DEFAULT NULL     COMMENT '金额 = 单价 * 数量',
    oper_user_id    bigint        NULL DEFAULT NULL     COMMENT '操作人用户ID',
    oper_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '操作时间',
    target_user_id  bigint        NULL DEFAULT NULL     COMMENT '借出/归还/使用对象用户ID',
    ref_type        varchar(32)   NULL DEFAULT NULL     COMMENT '关联单据类型，如 ORDER / BORROW',
    ref_id          bigint        NULL DEFAULT NULL     COMMENT '关联单据ID',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_tenant_item_time (tenant_id, item_id, oper_time),
    KEY idx_tenant_type_time (tenant_id, biz_type, oper_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '资产流水';

-- 附件（发票、实拍图、说明书）
CREATE TABLE IF NOT EXISTS asset_attachment (
    id           bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id    bigint       NOT NULL              COMMENT '租户ID',
    biz_type     varchar(32)  NOT NULL              COMMENT '业务类型 ASSET_ITEM / ASSET_STOCK_LOG',
    biz_id       bigint       NOT NULL              COMMENT '业务主键ID',
    file_name    varchar(200) NOT NULL              COMMENT '原始文件名',
    file_key     varchar(500) NOT NULL              COMMENT '存储键/相对路径（本地、OSS、MinIO 通用）',
    file_url     varchar(500) NULL DEFAULT NULL     COMMENT '可访问地址',
    file_size    bigint       NOT NULL DEFAULT 0    COMMENT '字节数',
    content_type varchar(100) NULL DEFAULT NULL     COMMENT 'MIME 类型',
    file_md5     char(32)     NULL DEFAULT NULL     COMMENT '文件MD5，用于秒传/去重',
    sort         int          NOT NULL DEFAULT 0    COMMENT '排序',
    remark       varchar(500) NULL DEFAULT NULL     COMMENT '备注',
    storage_provider varchar(32) NOT NULL DEFAULT 'MINIO' COMMENT '存储类型 MINIO/LOCAL/OSS',
    bucket       varchar(100) NULL DEFAULT NULL     COMMENT 'bucket/容器名',
    create_by    bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time  datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by    bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time  datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted      tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_biz (tenant_id, biz_type, biz_id),
    KEY idx_tenant_md5 (tenant_id, file_md5, file_size)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '附件';

-- 附件分片上传会话（断点续传 / 秒传）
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

-- =====================================================================
-- 五、会员订阅
-- =====================================================================

-- 会员/订阅主表
--   category      AI / CLOUD / DEVTOOL / ENTERTAINMENT / PRODUCTIVITY / OTHER
--   billing_cycle MONTHLY / QUARTERLY / HALF_YEARLY / YEARLY / LIFETIME
--   status        ACTIVE / PAUSED / CANCELLED（临期、过期由 end_date 与应用层计算）
CREATE TABLE IF NOT EXISTS subscription_item (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    name            varchar(100)  NOT NULL              COMMENT '订阅名称，如 ChatGPT Plus',
    vendor          varchar(64)   NOT NULL              COMMENT '服务商，如 OpenAI / 夸克',
    category        varchar(32)   NOT NULL DEFAULT 'OTHER' COMMENT '分类 AI/CLOUD/DEVTOOL/ENTERTAINMENT/PRODUCTIVITY/OTHER',
    plan            varchar(64)   NULL DEFAULT NULL     COMMENT '套餐/版本，如 Plus / Pro / SVIP',
    account_label   varchar(128)  NULL DEFAULT NULL     COMMENT '账号标识，如邮箱/手机号（仅展示，不存密码）',
    owner_name      varchar(64)   NULL DEFAULT NULL     COMMENT '使用人/共享对象',
    billing_cycle   varchar(16)   NOT NULL DEFAULT 'MONTHLY' COMMENT '计费周期 MONTHLY/QUARTERLY/HALF_YEARLY/YEARLY/LIFETIME',
    price           decimal(12,2) NOT NULL DEFAULT 0    COMMENT '每周期价格',
    currency        varchar(8)    NOT NULL DEFAULT 'CNY' COMMENT '币种 CNY/USD 等',
    exchange_rate   decimal(10,4) NOT NULL DEFAULT 1.0000 COMMENT '折算 CNY 汇率',
    fee             decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '每次缴费手续费（CNY）',
    start_date      date          NOT NULL              COMMENT '订阅开始日期',
    end_date        date          NULL DEFAULT NULL     COMMENT '本周期结束/下次续费日期，买断为空',
    auto_renew      tinyint       NOT NULL DEFAULT 0    COMMENT '是否自动续费 1=是 0=否',
    status          varchar(16)   NOT NULL DEFAULT 'ACTIVE' COMMENT '状态 ACTIVE/PAUSED/CANCELLED',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '默认支付渠道，如 支付宝/微信/App Store',
    remind_days     int           NOT NULL DEFAULT 7    COMMENT '提前提醒天数',
    seats           int           NOT NULL DEFAULT 1    COMMENT '席位数/共享人数',
    website         varchar(255)  NULL DEFAULT NULL     COMMENT '官网/管理地址',
    tags            varchar(255)  NULL DEFAULT NULL     COMMENT '标签，英文逗号分隔',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    version         int           NOT NULL DEFAULT 0    COMMENT '乐观锁版本号',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_status_end (tenant_id, status, end_date, deleted),
    KEY idx_tenant_category (tenant_id, category, deleted),
    KEY idx_tenant_vendor (tenant_id, vendor),
    KEY idx_tenant_end (tenant_id, end_date)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '会员订阅';

-- 订阅费用记录（每笔实际支付，金额统一折算 CNY 便于统计）
CREATE TABLE IF NOT EXISTS subscription_payment (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    subscription_id bigint        NOT NULL              COMMENT '订阅ID',
    amount          decimal(12,2) NOT NULL              COMMENT '支付金额（原币种）',
    currency        varchar(8)    NOT NULL DEFAULT 'CNY' COMMENT '币种',
    exchange_rate   decimal(10,4) NOT NULL DEFAULT 1.0000 COMMENT '折算 CNY 汇率',
    fee             decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '本次缴费手续费（CNY）',
    amount_cny      decimal(12,2) NOT NULL              COMMENT '折合 CNY 金额（含手续费）',
    paid_date       date          NOT NULL              COMMENT '支付日期',
    period_start    date          NULL DEFAULT NULL     COMMENT '本笔费用对应周期开始',
    period_end      date          NULL DEFAULT NULL     COMMENT '本笔费用对应周期结束',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '支付渠道',
    transaction_no  varchar(64)   NULL DEFAULT NULL     COMMENT '交易流水号/订单号',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_sub_paid (tenant_id, subscription_id, paid_date, deleted),
    KEY idx_tenant_paid (tenant_id, paid_date, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '订阅费用记录';

-- =====================================================================
-- 六、字典
-- =====================================================================

-- 租户级字典项：服务商 / 订阅分类 / 支付渠道等可运营配置
--   dict_type  具体字典类型，见 system/enums/DictType
--   item_value 业务存储值，创建后不可修改
--   item_label 展示名称，可随时调整
CREATE TABLE IF NOT EXISTS sys_dict_item (
    id          bigint       NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id   bigint       NOT NULL              COMMENT '租户ID',
    dict_type   varchar(64)  NOT NULL              COMMENT '字典类型 subscription_vendor/subscription_category/payment_channel',
    item_value  varchar(64)  NOT NULL              COMMENT '业务值，创建后不可修改',
    item_label  varchar(64)  NOT NULL              COMMENT '展示名称',
    color       varchar(16)  NULL DEFAULT NULL     COMMENT '展示色，如 #2563EB',
    sort        int          NOT NULL DEFAULT 0    COMMENT '排序',
    status      tinyint      NOT NULL DEFAULT 1    COMMENT '状态 1=启用 0=停用',
    is_system   tinyint      NOT NULL DEFAULT 0    COMMENT '是否内置 1=是(不可删除，可停用)',
    remark      varchar(255) NULL DEFAULT NULL     COMMENT '备注',
    create_by   bigint       NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by   bigint       NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time datetime(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted     tinyint      NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_type_status (tenant_id, dict_type, status, deleted),
    KEY idx_tenant_type_value (tenant_id, dict_type, item_value)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '字典项';

-- =====================================================================
-- 七、操作审计
-- =====================================================================

-- 业务操作日志（追加写，只增不改不删）
CREATE TABLE IF NOT EXISTS sys_operation_log (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    user_id         bigint        NULL DEFAULT NULL     COMMENT '操作人用户ID',
    username        varchar(32)   NULL DEFAULT NULL     COMMENT '操作人账号快照',
    module          varchar(32)   NOT NULL              COMMENT '模块，如 会员订阅',
    action          varchar(64)   NOT NULL              COMMENT '动作，如 新增/修改/删除/续费',
    method          varchar(8)    NOT NULL              COMMENT 'HTTP 方法',
    path            varchar(255)  NOT NULL              COMMENT '请求路径',
    ip              varchar(45)   NULL DEFAULT NULL     COMMENT '客户端IP',
    user_agent      varchar(500)  NULL DEFAULT NULL     COMMENT 'UA',
    request_summary varchar(1000) NULL DEFAULT NULL     COMMENT '请求参数摘要',
    success         tinyint       NOT NULL DEFAULT 1    COMMENT '是否成功 1=是 0=否',
    error_message   varchar(500)  NULL DEFAULT NULL     COMMENT '失败原因',
    duration_ms     int           NOT NULL DEFAULT 0    COMMENT '耗时毫秒',
    oper_time       datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '操作时间',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_tenant_time (tenant_id, oper_time),
    KEY idx_user_time (user_id, oper_time),
    KEY idx_module_time (module, oper_time)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '操作日志';

-- 全局邮件服务配置（Resend）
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

-- 通知提醒配置（Gotify / 邮件）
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

-- =====================================================================
-- 八、记事本与日程任务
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

-- =====================================================================
-- 九、初始化数据
-- 默认租户: default   默认账号: admin / Admin@123（请登录后立即修改）
-- 内置角色: OWNER 所有者 / ADMIN 管理员 / MEMBER 成员 / VIEWER 只读
-- =====================================================================

INSERT IGNORE INTO sys_tenant (id, tenant_code, tenant_name, owner_user_id, status, remark, create_by, update_by)
VALUES (1, 'default', '默认空间', 1, 1, '初始化租户', 1, 1);

INSERT IGNORE INTO sys_user (id, username, password, nickname, status, remark, create_by, update_by)
VALUES (1, 'admin', '$2a$10$VDc9.FYA33lIUtKcs3vdSOUCjnMlWYIGOiASN6nj3YgwOhtz2xzDm', '管理员', 1, '初始化账号，密码 Admin@123', 1, 1);

INSERT IGNORE INTO sys_user_tenant (id, tenant_id, user_id, nickname_in_tenant, create_by, update_by)
VALUES (1, 1, 1, '管理员', 1, 1);

-- 权限点字典
INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(1,  'asset:item:query',        '资产查询',     'asset',  'API', 0, 10),
(2,  'asset:item:add',          '资产新增',     'asset',  'API', 0, 20),
(3,  'asset:item:edit',         '资产修改',     'asset',  'API', 0, 30),
(4,  'asset:item:delete',       '资产删除',     'asset',  'API', 0, 40),
(5,  'asset:item:import',       '资产导入',     'asset',  'API', 0, 50),
(6,  'asset:item:export',       '资产导出',     'asset',  'API', 0, 60),
(7,  'asset:log:query',         '流水查询',     'asset',  'API', 0, 70),
(8,  'asset:log:add',           '流水登记',     'asset',  'API', 0, 80),
(9,  'asset:category:query',    '分类查询',     'asset',  'API', 0, 90),
(10, 'asset:category:add',      '分类新增',     'asset',  'API', 0, 100),
(11, 'asset:category:edit',     '分类修改',     'asset',  'API', 0, 110),
(12, 'asset:category:delete',   '分类删除',     'asset',  'API', 0, 120),
(13, 'asset:location:query',    '位置查询',     'asset',  'API', 0, 130),
(14, 'asset:location:add',      '位置新增',     'asset',  'API', 0, 140),
(15, 'asset:location:edit',     '位置修改',     'asset',  'API', 0, 150),
(16, 'asset:location:delete',   '位置删除',     'asset',  'API', 0, 160),
(17, 'asset:attachment:upload', '附件上传',     'asset',  'API', 0, 170),
(18, 'asset:attachment:delete', '附件删除',     'asset',  'API', 0, 180),
(19, 'system:tenant:query',     '租户信息查看', 'system', 'API', 0, 200),
(20, 'system:tenant:edit',      '租户信息修改', 'system', 'API', 0, 210),
(21, 'system:member:query',     '成员列表查看', 'system', 'API', 0, 220),
(22, 'system:member:add',       '成员添加',     'system', 'API', 0, 230),
(23, 'system:member:edit',      '成员角色调整', 'system', 'API', 0, 240),
(24, 'system:member:delete',    '成员移除',     'system', 'API', 0, 250),
(25, 'system:role:query',       '角色查询',     'system', 'API', 0, 260),
(26, 'system:role:add',         '角色新增',     'system', 'API', 0, 270),
(27, 'system:role:edit',        '角色修改',     'system', 'API', 0, 280),
(28, 'system:role:delete',      '角色删除',     'system', 'API', 0, 290),
(29, 'system:user:query',       '用户查询',     'system', 'API', 0, 300),
(30, 'system:user:edit',        '用户资料修改', 'system', 'API', 0, 310),
(31, 'system:user:resetpwd',    '重置密码',     'system', 'API', 0, 320),
(32, 'system:log:login:query',  '登录日志查看', 'system', 'API', 0, 330),
(37, 'subscription:item:query',    '订阅查询',     'subscription', 'API', 0, 500),
(38, 'subscription:item:add',      '订阅新增',     'subscription', 'API', 0, 510),
(39, 'subscription:item:edit',     '订阅修改',     'subscription', 'API', 0, 520),
(40, 'subscription:item:delete',   '订阅删除',     'subscription', 'API', 0, 530),
(41, 'subscription:payment:query', '费用查询',     'subscription', 'API', 0, 540),
(42, 'subscription:payment:add',   '费用登记',     'subscription', 'API', 0, 550),
(43, 'subscription:payment:edit',  '费用修改',     'subscription', 'API', 0, 560),
(44, 'subscription:payment:delete','费用删除',     'subscription', 'API', 0, 570),
(45, 'system:dict:query',        '字典查看',     'system', 'API', 0, 600),
(46, 'system:dict:add',          '字典新增',     'system', 'API', 0, 610),
(47, 'system:dict:edit',         '字典修改',     'system', 'API', 0, 620),
(48, 'system:dict:delete',       '字典删除',     'system', 'API', 0, 630),
(49, 'system:log:operation:view','操作日志查看', 'system', 'API', 0, 640),
(50, 'note:item:query',          '笔记查询',     'note',     'API', 0, 700),
(51, 'note:item:add',            '笔记新增',     'note',     'API', 0, 710),
(52, 'note:item:edit',           '笔记修改',     'note',     'API', 0, 720),
(53, 'note:item:delete',         '笔记删除',     'note',     'API', 0, 730),
(54, 'calendar:item:query',      '日程查询',     'calendar', 'API', 0, 740),
(55, 'calendar:item:add',        '日程新增',     'calendar', 'API', 0, 750),
(56, 'calendar:item:edit',       '日程修改',     'calendar', 'API', 0, 760),
(57, 'calendar:item:delete',     '日程删除',     'calendar', 'API', 0, 770),
(58, 'asset:attachment:query',   '附件查看',     'asset',    'API', 0, 190),
(59, 'system:mail:config',       '邮件配置',     'system',   'API', 0, 650),
(60, 'system:notify:config',     '通知提醒配置', 'system',   'API', 0, 660);

-- 平台超管权限点：只挂在 is_platform_admin=1 的账号上，不分配给任何租户角色
INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(33, 'platform:tenant:query',   '平台租户查看',     'platform', 'API', 0, 400),
(34, 'platform:tenant:add',     '平台租户创建',     'platform', 'API', 0, 410),
(35, 'platform:tenant:edit',    '平台租户修改停用', 'platform', 'API', 0, 420),
(36, 'platform:user:query',     '平台账号查看',     'platform', 'API', 0, 430);

-- 默认租户的 4 个内置角色
INSERT IGNORE INTO sys_role (id, tenant_id, role_code, role_name, data_scope, is_system, sort, remark) VALUES
(1, 1, 'OWNER',  '所有者', 'ALL', 1, 10, '租户所有者，拥有全部权限'),
(2, 1, 'ADMIN',  '管理员', 'ALL', 1, 20, '除角色管理与租户信息修改外的全部权限'),
(3, 1, 'MEMBER', '成员',   'ALL', 1, 30, '资产日常增改与流水登记'),
(4, 1, 'VIEWER', '只读',   'ALL', 1, 40, '仅查看');

-- 角色-权限：OWNER 全部（平台权限点不分配给租户角色）
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT 1000 + ROW_NUMBER() OVER (ORDER BY p.id), 1, 1, p.id, 1
FROM sys_permission p WHERE p.status = 1 AND p.perm_code NOT LIKE 'platform:%';

-- 角色-权限：ADMIN 除「角色管理」和「租户信息修改」外全部
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT 2000 + ROW_NUMBER() OVER (ORDER BY p.id), 1, 2, p.id, 1
FROM sys_permission p
WHERE p.status = 1 AND p.perm_code NOT LIKE 'platform:%'
  AND p.perm_code NOT LIKE 'system:role:%' AND p.perm_code <> 'system:tenant:edit';

-- 角色-权限：MEMBER 资产日常操作
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT 3000 + ROW_NUMBER() OVER (ORDER BY p.id), 1, 3, p.id, 1
FROM sys_permission p
WHERE p.status = 1 AND p.perm_code IN (
    'asset:item:query', 'asset:item:add', 'asset:item:edit',
    'asset:log:query', 'asset:log:add',
    'asset:category:query', 'asset:location:query',
    'asset:attachment:upload', 'asset:attachment:delete',
    'asset:attachment:query',
    'subscription:item:query', 'subscription:item:add', 'subscription:item:edit',
    'subscription:payment:query', 'subscription:payment:add', 'subscription:payment:edit',
    'note:item:query', 'note:item:add', 'note:item:edit',
    'calendar:item:query', 'calendar:item:add', 'calendar:item:edit',
    'system:member:query', 'system:user:query', 'system:dict:query'
);

-- 角色-权限：VIEWER 只读
INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT 4000 + ROW_NUMBER() OVER (ORDER BY p.id), 1, 4, p.id, 1
FROM sys_permission p WHERE p.status = 1 AND p.perm_code LIKE '%:query' AND p.perm_code NOT LIKE 'platform:%';

-- admin 在默认租户内是 OWNER
INSERT IGNORE INTO sys_user_tenant_role (id, tenant_id, user_id, role_id, create_by)
VALUES (1, 1, 1, 1, 1);

-- 字典默认值：服务商 / 订阅分类 / 支付渠道
-- 新租户会从默认空间复制一份；已有租户由 migrations 脚本补齐
INSERT INTO sys_dict_item (id, tenant_id, dict_type, item_value, item_label, color, sort, status, is_system, create_by, update_by)
SELECT UUID_SHORT(), t.id, d.dict_type, d.item_value, d.item_label, d.color, d.sort, 1, 1, 1, 1
FROM sys_tenant t
CROSS JOIN (
    SELECT 'subscription_category' AS dict_type, 'AI' AS item_value, '人工智能' AS item_label, '#2563EB' AS color, 10 AS sort
    UNION ALL SELECT 'subscription_category', 'CLOUD', '云存储', '#0EA5E9', 20
    UNION ALL SELECT 'subscription_category', 'DEVTOOL', '开发工具', '#7C3AED', 30
    UNION ALL SELECT 'subscription_category', 'ENTERTAINMENT', '影音娱乐', '#DB2777', 40
    UNION ALL SELECT 'subscription_category', 'PRODUCTIVITY', '办公效率', '#16A34A', 50
    UNION ALL SELECT 'subscription_category', 'OTHER', '其他', '#64748B', 60
    UNION ALL SELECT 'subscription_vendor', 'OpenAI', 'OpenAI', '#10A37F', 10
    UNION ALL SELECT 'subscription_vendor', 'Google', 'Google', '#4285F4', 20
    UNION ALL SELECT 'subscription_vendor', 'Anthropic', 'Anthropic', '#D97706', 30
    UNION ALL SELECT 'subscription_vendor', 'OpenCode', 'OpenCode', '#0F172A', 40
    UNION ALL SELECT 'subscription_vendor', '夸克', '夸克', '#2563EB', 50
    UNION ALL SELECT 'subscription_vendor', '阿里云', '阿里云', '#FF6A00', 60
    UNION ALL SELECT 'subscription_vendor', '腾讯云', '腾讯云', '#006EFF', 70
    UNION ALL SELECT 'subscription_vendor', 'Apple', 'Apple', '#64748B', 80
    UNION ALL SELECT 'subscription_vendor', 'Microsoft', 'Microsoft', '#0EA5E9', 90
    UNION ALL SELECT 'subscription_vendor', 'Adobe', 'Adobe', '#DC2626', 100
    UNION ALL SELECT 'subscription_vendor', 'Netflix', 'Netflix', '#E50914', 110
    UNION ALL SELECT 'subscription_vendor', 'Spotify', 'Spotify', '#16A34A', 120
    UNION ALL SELECT 'subscription_vendor', 'Notion', 'Notion', '#111827', 130
    UNION ALL SELECT 'subscription_vendor', 'GitHub', 'GitHub', '#24292F', 140
    UNION ALL SELECT 'payment_channel', '支付宝', '支付宝', NULL, 10
    UNION ALL SELECT 'payment_channel', '微信', '微信', NULL, 20
    UNION ALL SELECT 'payment_channel', '信用卡', '信用卡', NULL, 30
    UNION ALL SELECT 'payment_channel', 'App Store', 'App Store', NULL, 40
    UNION ALL SELECT 'payment_channel', 'Google Play', 'Google Play', NULL, 50
    UNION ALL SELECT 'payment_channel', 'PayPal', 'PayPal', NULL, 60
    UNION ALL SELECT 'payment_channel', '公司报销', '公司报销', NULL, 70
    UNION ALL SELECT 'payment_channel', '其他', '其他', NULL, 80
) d
WHERE NOT EXISTS (
    SELECT 1 FROM sys_dict_item x
    WHERE x.tenant_id = t.id AND x.dict_type = d.dict_type
      AND x.item_value = d.item_value AND x.deleted = 0
);

-- =====================================================================
-- V7 · 购物 / 补货清单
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

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'shopping:item:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'shopping:item:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'shopping:item:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';

-- =====================================================================
-- V8 · 周期账单 / 缴费
-- =====================================================================

CREATE TABLE IF NOT EXISTS bill_item (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    name            varchar(100)  NOT NULL              COMMENT '账单名称，如 物业费、电费',
    category        varchar(32)   NOT NULL DEFAULT 'OTHER' COMMENT '账单分类，字典 bill_category',
    amount          decimal(12,2) NULL DEFAULT NULL     COMMENT '预计/上次缴费金额',
    cycle           varchar(16)   NOT NULL DEFAULT 'MONTHLY' COMMENT '周期 MONTHLY/QUARTERLY/YEARLY/ONCE',
    next_due_date   date          NOT NULL              COMMENT '下次到期日',
    remind_days     int           NOT NULL DEFAULT 7    COMMENT '提前提醒天数',
    auto_pay        tinyint       NOT NULL DEFAULT 0    COMMENT '自动扣费 1=是 0=否',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '默认缴费方式，字典 payment_channel',
    status          varchar(16)   NOT NULL DEFAULT 'ACTIVE' COMMENT '状态 ACTIVE/PAUSED/FINISHED',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_status_due (tenant_id, status, next_due_date, deleted),
    KEY idx_tenant_category (tenant_id, category, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '周期账单';

CREATE TABLE IF NOT EXISTS bill_payment (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    bill_id         bigint        NOT NULL              COMMENT '账单ID',
    bill_name       varchar(100)  NOT NULL              COMMENT '账单名称快照，删除账单后仍可查历史',
    due_date        date          NOT NULL              COMMENT '本次缴费对应的到期日',
    amount          decimal(12,2) NOT NULL              COMMENT '实缴金额',
    paid_date       date          NOT NULL              COMMENT '缴费日期',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '缴费方式，字典 payment_channel',
    paid_by         bigint        NULL DEFAULT NULL     COMMENT '缴费人用户ID',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_tenant_paid (tenant_id, paid_date),
    KEY idx_tenant_bill_paid (tenant_id, bill_id, paid_date)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '账单缴费记录';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(65, 'bill:item:query',    '账单查询',   'bill', 'API', 0, 800),
(66, 'bill:item:add',      '账单新增',   'bill', 'API', 0, 810),
(67, 'bill:item:edit',     '账单修改',   'bill', 'API', 0, 820),
(68, 'bill:item:delete',   '账单删除',   'bill', 'API', 0, 830),
(69, 'bill:payment:add',   '账单缴费',   'bill', 'API', 0, 840);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'bill:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'bill:item:query', 'bill:item:add', 'bill:item:edit', 'bill:payment:add'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'bill:item:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';

INSERT INTO sys_dict_item (id, tenant_id, dict_type, item_value, item_label, color, sort, status, is_system, create_by, update_by)
SELECT UUID_SHORT(), t.id, 'bill_category', d.item_value, d.item_label, d.color, d.sort, 1, 1, 1, 1
FROM sys_tenant t
CROSS JOIN (
    SELECT 'WATER' AS item_value, '水费' AS item_label, '#0EA5E9' AS color, 10 AS sort
    UNION ALL SELECT 'ELECTRICITY', '电费', '#F59E0B', 20
    UNION ALL SELECT 'GAS', '燃气费', '#F97316', 30
    UNION ALL SELECT 'PROPERTY', '物业费', '#2563EB', 40
    UNION ALL SELECT 'RENT', '房租', '#7C3AED', 50
    UNION ALL SELECT 'INTERNET', '宽带', '#16A34A', 60
    UNION ALL SELECT 'PHONE', '话费', '#DB2777', 70
    UNION ALL SELECT 'INSURANCE', '保险', '#64748B', 80
    UNION ALL SELECT 'OTHER', '其他', '#94A3B8', 90
) d
WHERE NOT EXISTS (
    SELECT 1 FROM sys_dict_item x
    WHERE x.tenant_id = t.id AND x.dict_type = 'bill_category'
      AND x.item_value = d.item_value AND x.deleted = 0
);

INSERT IGNORE INTO sys_notification_rule (id, event_type, channel, enabled, create_by, update_by) VALUES
(9,  'BILL_DUE', 'EMAIL',  0, 1, 1),
(10, 'BILL_DUE', 'GOTIFY', 0, 1, 1);

-- =====================================================================
-- V10 中转充值台账（进货支出）
-- =====================================================================

CREATE TABLE IF NOT EXISTS relay_recharge (
    id              bigint        NOT NULL              COMMENT '主键(雪花ID)',
    tenant_id       bigint        NOT NULL              COMMENT '租户ID',
    platform        varchar(100)  NOT NULL              COMMENT '上游平台/中转站名称',
    account_label   varchar(128)  NULL DEFAULT NULL     COMMENT '充值账号/分组',
    amount          decimal(12,2) NOT NULL              COMMENT '实付金额(CNY)',
    credit_amount   decimal(12,2) NULL DEFAULT NULL     COMMENT '到账额度',
    credit_currency varchar(8)    NOT NULL DEFAULT 'USD' COMMENT '到账币种 CNY/USD/USDT',
    paid_time       datetime(3)   NOT NULL              COMMENT '充值时间',
    payment_channel varchar(32)   NULL DEFAULT NULL     COMMENT '支付方式, 字典 payment_channel',
    transaction_no  varchar(64)   NULL DEFAULT NULL     COMMENT '订单号/交易号',
    status          varchar(16)   NOT NULL DEFAULT 'PAID' COMMENT '状态 PAID=已到账 PENDING=待到账 REFUNDED=已退款',
    remark          varchar(500)  NULL DEFAULT NULL     COMMENT '备注',
    create_by       bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
    create_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    update_by       bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
    update_time     datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    deleted         tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
    PRIMARY KEY (id),
    KEY idx_tenant_paid_time (tenant_id, paid_time, deleted),
    KEY idx_tenant_status_paid_time (tenant_id, status, paid_time, deleted),
    KEY idx_tenant_platform (tenant_id, platform, deleted)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '中转充值台账';

INSERT IGNORE INTO sys_permission (id, perm_code, perm_name, module, perm_type, parent_id, sort) VALUES
(70, 'relay:recharge:query',  '中转充值查询', 'relay', 'API', 0, 850),
(71, 'relay:recharge:add',    '中转充值新增', 'relay', 'API', 0, 860),
(72, 'relay:recharge:edit',   '中转充值修改', 'relay', 'API', 0, 870),
(73, 'relay:recharge:delete', '中转充值删除', 'relay', 'API', 0, 880);

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code LIKE 'relay:recharge:%' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code IN ('OWNER', 'ADMIN');

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code IN (
    'relay:recharge:query', 'relay:recharge:add', 'relay:recharge:edit'
) AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'MEMBER';

INSERT IGNORE INTO sys_role_permission (id, tenant_id, role_id, perm_id, create_by)
SELECT UUID_SHORT(), r.tenant_id, r.id, p.id, 1
FROM sys_role r
JOIN sys_permission p ON p.perm_code = 'relay:recharge:query' AND p.status = 1
WHERE r.is_system = 1 AND r.role_code = 'VIEWER';
