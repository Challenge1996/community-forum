-- 社区论坛数据库初始化脚本
-- 创建数据库
CREATE DATABASE IF NOT EXISTS community_forum DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE community_forum;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '用户ID',
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名',
    email VARCHAR(100) NOT NULL UNIQUE COMMENT '邮箱',
    password_hash VARCHAR(255) NOT NULL COMMENT '密码哈希值',
    nickname VARCHAR(50) COMMENT '昵称',
    avatar VARCHAR(255) COMMENT '头像URL',
    bio TEXT COMMENT '个人简介',
    role ENUM('user', 'admin') DEFAULT 'user' COMMENT '角色',
    status ENUM('active', 'banned', 'deleted') DEFAULT 'active' COMMENT '状态',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_username (username),
    INDEX idx_email (email),
    INDEX idx_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 分类表（板块）
CREATE TABLE IF NOT EXISTS categories (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '分类ID',
    parent_id BIGINT NOT NULL DEFAULT 0 COMMENT '父分类ID（0表示一级分类）',
    name VARCHAR(100) NOT NULL COMMENT '分类名称',
    slug VARCHAR(100) NOT NULL COMMENT '分类标识（URL友好）',
    description TEXT COMMENT '分类详细描述',
    icon VARCHAR(255) COMMENT '分类图标URL',
    sort INT NOT NULL DEFAULT 0 COMMENT '排序序号（越小越靠前）',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '状态',
    post_count INT NOT NULL DEFAULT 0 COMMENT '帖子数量',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_parent_id (parent_id),
    INDEX idx_slug (slug),
    INDEX idx_sort (sort),
    UNIQUE KEY uk_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='分类表（板块）';

-- 帖子表
CREATE TABLE IF NOT EXISTS posts (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '帖子ID',
    user_id BIGINT NOT NULL COMMENT '作者ID',
    category_id BIGINT NOT NULL DEFAULT 0 COMMENT '分类ID',
    title VARCHAR(200) NOT NULL COMMENT '帖子标题',
    content TEXT NOT NULL COMMENT '帖子内容(Markdown格式)',
    cover_image VARCHAR(255) COMMENT '封面图片URL',
    images JSON COMMENT '帖子图片列表',
    status ENUM('draft', 'published', 'archived', 'deleted') DEFAULT 'published' COMMENT '状态',
    view_count INT DEFAULT 0 COMMENT '浏览次数',
    like_count INT DEFAULT 0 COMMENT '点赞数',
    comment_count INT DEFAULT 0 COMMENT '评论数',
    is_top TINYINT(1) DEFAULT 0 COMMENT '是否置顶（0:否 1:是）',
    last_commented_at DATETIME DEFAULT NULL COMMENT '最后评论时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_user_id (user_id),
    INDEX idx_category_id (category_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at DESC),
    INDEX idx_is_top (is_top),
    INDEX idx_last_commented_at (last_commented_at DESC),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='帖子表';

-- 评论表
CREATE TABLE IF NOT EXISTS comments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '评论ID',
    post_id BIGINT NOT NULL COMMENT '帖子ID',
    user_id BIGINT NOT NULL COMMENT '评论者ID',
    parent_id BIGINT DEFAULT 0 COMMENT '父评论ID(0表示顶级评论)',
    reply_to_user_id BIGINT DEFAULT 0 COMMENT '回复的用户ID',
    content TEXT NOT NULL COMMENT '评论内容',
    status ENUM('active', 'deleted') DEFAULT 'active' COMMENT '状态',
    like_count INT DEFAULT 0 COMMENT '点赞数',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_post_id (post_id),
    INDEX idx_user_id (user_id),
    INDEX idx_parent_id (parent_id),
    INDEX idx_created_at (created_at DESC),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='评论表';

-- 点赞表(帖子和评论通用)
CREATE TABLE IF NOT EXISTS likes (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '点赞ID',
    user_id BIGINT NOT NULL COMMENT '点赞者ID',
    target_type ENUM('post', 'comment') NOT NULL COMMENT '点赞目标类型',
    target_id BIGINT NOT NULL COMMENT '点赞目标ID',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_user_target (user_id, target_type, target_id),
    INDEX idx_target (target_type, target_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='点赞表';

-- 插入初始分类数据
-- 一级分类
INSERT INTO categories (parent_id, name, slug, description, sort, status) VALUES
(0, '开发专区', 'development', '技术开发相关的讨论板块，包括各种编程语言、框架和开发工具', 1, 'active'),
(0, '技术交流', 'technical-discussion', '技术问题讨论、经验分享、最佳实践交流', 2, 'active'),
(0, '资源分享', 'resource-sharing', '开源项目、学习资料、工具推荐等资源分享', 3, 'active'),
(0, '求职招聘', 'job-hunting', '求职经验分享、招聘信息发布、职业规划讨论', 4, 'active'),
(0, '闲聊灌水', 'off-topic', '非技术话题讨论，生活分享、娱乐八卦等', 5, 'active');

-- 二级分类 - 开发专区
INSERT INTO categories (parent_id, name, slug, description, sort, status) VALUES
(1, 'Android开发', 'android', 'Android应用开发相关讨论', 1, 'active'),
(1, 'iOS开发', 'ios', 'iOS应用开发相关讨论', 2, 'active'),
(1, 'Java开发', 'java', 'Java编程语言及相关技术讨论', 3, 'active'),
(1, 'Python开发', 'python', 'Python编程语言及相关技术讨论', 4, 'active'),
(1, '前端开发', 'frontend', 'HTML/CSS/JavaScript及前端框架讨论', 5, 'active'),
(1, '后端开发', 'backend', '服务端开发、数据库、微服务等讨论', 6, 'active'),
(1, 'DevOps', 'devops', '运维、容器、CI/CD等讨论', 7, 'active');

-- 二级分类 - 技术交流
INSERT INTO categories (parent_id, name, slug, description, sort, status) VALUES
(2, '架构设计', 'architecture', '系统架构、设计模式、性能优化讨论', 1, 'active'),
(2, '算法与数据结构', 'algorithms', '算法题目、数据结构、面试准备', 2, 'active'),
(2, '安全技术', 'security', '网络安全、渗透测试、安全开发', 3, 'active');

-- 二级分类 - 资源分享
INSERT INTO categories (parent_id, name, slug, description, sort, status) VALUES
(3, '开源项目', 'opensource', '开源项目推荐、贡献经验分享', 1, 'active'),
(3, '学习资料', 'learning', '教程、书籍、课程等学习资源分享', 2, 'active'),
(3, '工具推荐', 'tools', '开发工具、效率工具推荐', 3, 'active');

-- 二级分类 - 求职招聘
INSERT INTO categories (parent_id, name, slug, description, sort, status) VALUES
(4, '求职经验', 'job-experience', '面试经验、简历制作、职业规划', 1, 'active'),
(4, '招聘信息', 'job-posting', '公司招聘信息发布', 2, 'active'),
(4, '薪资讨论', 'salary', '薪资待遇、行业薪酬讨论', 3, 'active');

-- 插入管理员用户(默认密码: admin123)
-- 注意: 首次启动后需要通过注册接口创建管理员账号，
-- 或者手动修改数据库中的 password_hash 字段
-- 可以使用以下命令生成 bcrypt 哈希:
--   cd backend && go run tools/gen_admin_pwd.go
-- 然后将生成的哈希值替换到下面的 INSERT 语句中
-- 或者使用注册接口先注册一个普通用户，再通过 UPDATE 语句修改其 role 为 'admin'
