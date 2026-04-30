# community-forum

社区论坛系统

## 项目简介

这是一个基于 Go (go-zero) + Vue 3 的社区论坛平台，支持用户注册登录、发布帖子、评论、点赞等功能。

## 技术栈

### 后端
- Go 1.19+
- go-zero 框架
- GORM (ORM)
- MySQL 数据库
- Redis 缓存
- JWT 认证

### 前端
- Vue 3
- Element Plus
- Vue Router
- Pinia
- Axios
- Vite

## 功能特性

- 用户管理：注册、登录、个人资料修改、头像上传
- 帖子管理：发布、编辑、删除、草稿箱、分类浏览
- 图片上传：支持本地上传图片，包括头像、帖子封面、帖子图片列表
- 评论系统：支持多级评论回复
- 点赞功能：帖子和评论点赞
- 权限控制：普通用户和管理员权限区分

## 项目结构

```
community-forum/
├── backend/                    # 后端代码
│   ├── etc/                    # 配置文件
│   │   └── forum-api.yaml      # API 配置
│   ├── internal/
│   │   ├── config/             # 配置结构
│   │   ├── handler/            # HTTP 处理器
│   │   ├── logic/              # 业务逻辑
│   │   ├── middleware/         # 中间件
│   │   ├── model/              # 数据模型
│   │   ├── svc/                # 服务上下文
│   │   └── utils/              # 工具函数
│   ├── logs/                   # 日志目录
│   ├── uploads/                # 上传文件目录
│   ├── main.go                 # 入口文件
│   └── go.mod                  # Go 模块
├── frontend/                   # 前端代码
│   ├── src/
│   │   ├── api/                # API 接口
│   │   ├── components/         # 组件
│   │   ├── router/             # 路由配置
│   │   ├── stores/             # 状态管理
│   │   ├── styles/             # 样式
│   │   ├── utils/              # 工具函数
│   │   └── views/              # 页面视图
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
├── database/                   # 数据库
│   └── init.sql                # 初始化脚本
├── start.sh                    # 启动脚本
├── stop.sh                     # 停止脚本
└── README.md
```

## 图片上传功能

### 功能说明

系统支持本地上传图片，包括：
- 用户头像上传
- 帖子封面图片上传
- 帖子内容图片列表上传（最多 9 张）

### 后端 API

#### 单张图片上传
```
POST /api/upload/image
Content-Type: multipart/form-data
Authorization: Bearer <token>

参数:
- image: 图片文件

返回:
{
  "code": 200,
  "message": "success",
  "data": {
    "url": "/uploads/abc123.jpg",
    "filename": "abc123.jpg",
    "size": 102400,
    "type": "image/jpeg"
  }
}
```

#### 多张图片上传
```
POST /api/upload/images
Content-Type: multipart/form-data
Authorization: Bearer <token>

参数:
- images: 图片文件数组（最多 9 张）

返回:
{
  "code": 200,
  "message": "success",
  "data": {
    "success": 3,
    "failed": 1,
    "images": [
      {"url": "/uploads/1.jpg", "filename": "1.jpg", "size": 102400, "type": "image/jpeg"},
      {"url": "/uploads/2.jpg", "filename": "2.jpg", "size": 204800, "type": "image/png"},
      {"url": "/uploads/3.jpg", "filename": "3.jpg", "size": 307200, "type": "image/gif"}
    ],
    "errors": ["4.webp: 文件大小超过限制"]
  }
}
```

#### 静态文件访问
```
GET /uploads/<filename>

示例: GET /uploads/abc123.jpg
```

### 配置项

在 `backend/etc/forum-api.yaml` 中配置图片上传：

```yaml
Upload:
  Path: ./uploads           # 上传文件存储路径
  MaxSize: 10485760         # 单文件最大大小（字节），默认 10MB
  AllowedTypes:             # 允许的图片类型
    - image/jpeg
    - image/png
    - image/gif
    - image/webp
  MaxFiles: 9               # 一次最多上传文件数
  URLPrefix: /uploads       # 访问 URL 前缀
```

### 安全特性

1. **文件类型验证**：只允许上传指定的图片类型（JPEG、PNG、GIF、WEBP）
2. **文件大小限制**：单文件最大 10MB（可配置）
3. **文件名重命名**：使用 MD5 哈希 + 时间戳生成唯一文件名，防止文件名冲突
4. **路径遍历防护**：防止通过 `..` 访问上级目录
5. **子目录检查**：确保文件只能保存在指定的上传目录内

## 安装与运行

### 环境要求

- Go 1.19+
- Node.js 16+
- MySQL 5.7+
- Redis

### 后端配置

1. 创建数据库并导入初始化脚本：
```sql
CREATE DATABASE community_forum CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE community_forum;
-- 执行 database/init.sql 中的脚本
```

2. 修改配置文件 `backend/etc/forum-api.yaml`：
```yaml
Mysql:
  DataSource: 用户名:密码@tcp(127.0.0.1:3306)/community_forum?charset=utf8mb4&parseTime=true&loc=Local

Redis:
  Host: 127.0.0.1:6379
```

3. 运行后端：
```bash
cd backend
go run main.go -f etc/forum-api.yaml
```

### 前端配置

1. 安装依赖：
```bash
cd frontend
npm install
```

2. 修改 API 地址（如果需要）：
编辑 `frontend/src/utils/request.js` 中的 `baseURL`

3. 运行前端开发服务器：
```bash
npm run dev
```

4. 构建生产版本：
```bash
npm run build
```

### 使用启动脚本

```bash
# 启动服务
./start.sh

# 停止服务
./stop.sh
```

## API 文档

### 认证接口

#### 用户注册
```
POST /api/user/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "nickname": "测试用户"
}
```

#### 用户登录
```
POST /api/user/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}

返回:
{
  "code": 200,
  "data": {
    "user_id": 1,
    "username": "testuser",
    "nickname": "测试用户",
    "avatar": "/uploads/avatar.jpg",
    "role": "user",
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "expire_time": 1714567890
  }
}
```

### 需要认证的接口（需要 Authorization 头）

```
Authorization: Bearer <access_token>
```

#### 获取当前用户信息
```
GET /api/user/current
```

#### 更新用户信息
```
PUT /api/user/update
Content-Type: application/json

{
  "nickname": "新昵称",
  "avatar": "/uploads/new-avatar.jpg",
  "bio": "个人简介"
}
```

#### 创建帖子
```
POST /api/post/create
Content-Type: application/json

{
  "title": "帖子标题",
  "content": "帖子内容（支持 Markdown）",
  "cover_image": "/uploads/cover.jpg",
  "images": ["/uploads/1.jpg", "/uploads/2.jpg"],
  "status": "published"  // 或 "draft"
}
```

#### 获取帖子详情
```
GET /api/post/detail?post_id=1
```

#### 获取帖子列表
```
GET /api/post/list?page=1&page_size=10&user_id=1&status=published
```

#### 更新帖子
```
PUT /api/post/update?post_id=1
Content-Type: application/json

{
  "title": "新标题",
  "content": "新内容"
}
```

#### 删除帖子
```
DELETE /api/post/delete?post_id=1
```

#### 创建评论
```
POST /api/comment/create
Content-Type: application/json

{
  "post_id": 1,
  "parent_id": 0,
  "reply_to_user_id": 0,
  "content": "评论内容"
}
```

#### 获取评论列表
```
GET /api/comment/list?post_id=1&page=1&page_size=10
```

#### 删除评论
```
DELETE /api/comment/delete?comment_id=1
```

#### 点赞/取消点赞
```
POST /api/like/toggle
Content-Type: application/json

{
  "target_type": "post",  // 或 "comment"
  "target_id": 1
}
```

## 单元测试

运行后端单元测试：

```bash
cd backend
go test ./internal/utils/ -v
```

测试覆盖范围：
- JWT 令牌生成和解析
- 密码哈希和验证
- 文件扩展名识别
- 唯一文件名生成
- 路径遍历防护
- 子目录检查
- 文件类型验证

## 开发计划

- [x] 用户注册登录
- [x] JWT 认证
- [x] 帖子 CRUD
- [x] 评论系统
- [x] 点赞功能
- [x] 图片本地上传
- [ ] 搜索功能
- [ ] 标签系统
- [ ] 消息通知
- [ ] 管理员面板
- [ ] 数据统计

## 许可证

MIT License
