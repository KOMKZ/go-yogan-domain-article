-- 文章表
CREATE TABLE IF NOT EXISTS `articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `title` varchar(255) NOT NULL COMMENT '文章标题',
    `article_type` varchar(50) NOT NULL DEFAULT 'markdown' COMMENT '文章类型：markdown, rich_text, table',
    `folder_id` bigint unsigned COMMENT '文件夹ID',
    `owner_id` bigint unsigned NOT NULL COMMENT '所有者ID',
    `owner_type` varchar(50) NOT NULL DEFAULT 'admin' COMMENT '所有者类型：admin, user, team',
    `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0=草稿，1=已发布，2=已删除',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_owner` (`owner_id`, `owner_type`),
    KEY `idx_status` (`status`),
    KEY `idx_article_type` (`article_type`),
    KEY `idx_folder_id` (`folder_id`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文章表';

-- Markdown文章内容表
CREATE TABLE IF NOT EXISTS `markdown_articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `article_id` bigint unsigned NOT NULL COMMENT '文章ID',
    `content` longtext COMMENT 'Markdown内容',
    `html_content` longtext COMMENT 'HTML内容（缓存）',
    `format_version` varchar(20) DEFAULT '1.0' COMMENT '格式版本',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_article_id` (`article_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Markdown文章内容表';

-- 富文本文章内容表
CREATE TABLE IF NOT EXISTS `rich_text_articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `article_id` bigint unsigned NOT NULL COMMENT '文章ID',
    `content` longtext COMMENT '富文本内容',
    `format_version` varchar(20) DEFAULT '1.0' COMMENT '格式版本',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_article_id` (`article_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='富文本文章内容表';

-- 表格文章表
CREATE TABLE IF NOT EXISTS `table_articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `article_id` bigint unsigned NOT NULL COMMENT '文章ID',
    `table_id` varchar(100) NOT NULL COMMENT '表格ID',
    `structure` json DEFAULT NULL COMMENT '表格结构定义',
    `column_order` json DEFAULT NULL COMMENT '列顺序',
    `filters` json DEFAULT NULL COMMENT '过滤条件',
    `version` int DEFAULT 1 COMMENT '版本号',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_article_id` (`article_id`),
    UNIQUE KEY `uk_table_id` (`table_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='表格文章表';

-- 表格文章行数据表
CREATE TABLE IF NOT EXISTS `table_article_rows` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `article_id` bigint unsigned NOT NULL COMMENT '文章ID',
    `row_data` json DEFAULT NULL COMMENT '行数据',
    `row_index` int DEFAULT 0 COMMENT '行索引',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_article_id` (`article_id`),
    KEY `idx_row_index` (`row_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='表格文章行数据表';
