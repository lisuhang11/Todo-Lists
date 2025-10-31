-- Todo应用数据库SQL语句

-- 创建todos表
CREATE TABLE IF NOT EXISTS `todos` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `done` tinyint(1) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_todos_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 查询所有未删除的任务
SELECT * FROM `todos` WHERE `deleted_at` IS NULL;

-- 根据ID查询任务
SELECT * FROM `todos` WHERE `id` = ? AND `deleted_at` IS NULL;

-- 创建新任务
INSERT INTO `todos` (`title`, `done`, `created_at`, `updated_at`) VALUES (?, ?, ?, ?);

-- 更新任务
UPDATE `todos` SET `title` = ?, `done` = ?, `updated_at` = ? WHERE `id` = ? AND `deleted_at` IS NULL;

-- 软删除任务
UPDATE `todos` SET `deleted_at` = ? WHERE `id` = ?;

-- 批量删除已完成的任务
UPDATE `todos` SET `deleted_at` = ? WHERE `done` = 1 AND `deleted_at` IS NULL;

-- 查询任务总数
SELECT COUNT(*) FROM `todos` WHERE `deleted_at` IS NULL;

-- 查询已完成任务数量
SELECT COUNT(*) FROM `todos` WHERE `done` = 1 AND `deleted_at` IS NULL;

-- 查询未完成任务数量
SELECT COUNT(*) FROM `todos` WHERE `done` = 0 AND `deleted_at` IS NULL;