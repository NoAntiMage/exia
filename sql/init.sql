CREATE TABLE `user` (
    `id` bigint AUTO_INCREMENT,
    `created_at` datetime(3) NULL,
    `updated_at` datetime(3) NULL,
    `deleted_at` datetime(3) NULL,
    `is_del` bigint unsigned,
    `username` longtext,
    `realname` longtext,
    `user_type` longtext,
    `password` longtext,
    `email` longtext,
    `phone` longtext,
    `gender` longtext,
    PRIMARY KEY (`id`)
);

-- 创建管理员用户
INSERT INTO `user` (`id`,`is_del`, `username`, `realname`, `user_type`, `password`, `email`, `phone`, `gender`) VALUES
(1,0, 'admin', '管理员', 'admin', 'admin123', 'admin@example.com', '13800000000', '男');

-- 创建游客用户
INSERT INTO `user` (`id`,`is_del`, `username`, `realname`, `user_type`, `password`, `email`, `phone`, `gender`) VALUES
(2,0, 'guest', '游客', 'user', 'guest123', 'guest@example.com', '13900000000', '男');

CREATE TABLE `user__role` (
    `user_id` bigint,
    `role_id` bigint,
    `is_blocked` boolean DEFAULT false,
    PRIMARY KEY (`user_id`,`role_id`)
);

-- 绑定用户与角色
INSERT INTO `user__role` (`user_id`, `role_id`, `is_blocked`) VALUES
(1, 1, false), -- admin 用户绑定管理员角色
(2, 2, false); -- guest 用户绑定游客角色

CREATE TABLE `role` (
    `id` bigint AUTO_INCREMENT,
    `created_at` datetime(3) NULL,
    `updated_at` datetime(3) NULL,
    `deleted_at` datetime(3) NULL,
    `is_del` bigint unsigned,
    `role_name` longtext,
    `role_key` longtext,
    `is_active` bigint,
    PRIMARY KEY (`id`)
);

-- 创建角色
INSERT INTO `role` (`id`,`is_del`, `role_name`, `role_key`, `is_active`) VALUES
(1,0, '管理员', 'admin', 1),
(2,0, '游客', 'guest', 1);

CREATE TABLE `perm` (
    `id` bigint AUTO_INCREMENT,
    `created_at` datetime(3) NULL,
    `updated_at` datetime(3) NULL,
    `deleted_at` datetime(3) NULL,
    `is_del` bigint unsigned,
    `perm_name` longtext,
    `perm_id` bigint,
    `parent_perm_id` bigint,
    `perm_key` longtext,
    PRIMARY KEY (`id`)
);

-- 系统用户权限
INSERT INTO `perm` (`is_del`, `perm_name`, `perm_id`, `parent_perm_id`, `perm_key`) VALUES
(0, '用户管理', 1, 0, 'system:users'),
(0, '创建用户', 2, 1, 'system:users:create'),
(0, '查询用户列表', 3, 1, 'system:users:json'),
(0, '删除用户', 4, 1, 'system:users:delete'),
(0, '查询用户详情', 5, 1, 'system:user:json'),
(0, '更新用户', 6, 1, 'system:user:update'),
(0, '删除单个用户', 7, 1, 'system:user:delete');

-- 系统角色权限
INSERT INTO `perm` (`is_del`, `perm_name`, `perm_id`, `parent_perm_id`, `perm_key`) VALUES
(0, '角色管理', 8, 0, 'system:roles'),
(0, '创建角色', 9, 8, 'system:roles:create'),
(0, '查询角色列表', 10, 8, 'system:roles:json'),
(0, '删除角色', 11, 8, 'system:roles:delete'),
(0, '查询角色详情', 12, 8, 'system:role:json'),
(0, '更新角色', 13, 8, 'system:role:update'),
(0, '删除单个角色', 14, 8, 'system:role:delete');

-- 系统权限管理权限
INSERT INTO `perm` (`is_del`, `perm_name`, `perm_id`, `parent_perm_id`, `perm_key`) VALUES
(0, '权限管理', 15, 0, 'system:permissions'),
(0, '创建权限', 16, 15, 'system:permissions:create'),
(0, '查询权限列表', 17, 15, 'system:permissions:json'),
(0, '删除权限', 18, 15, 'system:permissions:delete'),
(0, '查询权限详情', 19, 15, 'system:permission:json'),
(0, '更新权限', 20, 15, 'system:permission:update'),
(0, '删除单个权限', 21, 15, 'system:permission:delete');

CREATE TABLE `role__perm` (
    `role_id` bigint,
    `perm_id` bigint,
    `is_blocked` boolean DEFAULT false,
    PRIMARY KEY (`role_id`,`perm_id`)
);