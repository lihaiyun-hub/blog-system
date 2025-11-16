# Blog System API

一个基于 Go、Gin 框架和 PostgreSQL 的完整博客系统后端 API，支持用户管理、文章管理、评论系统等功能。

## 📋 目录

- [项目介绍](#项目介绍)
- [技术栈](#技术栈)
- [项目结构](#项目结构)
- [运行环境](#运行环境)
- [安装和配置](#安装和配置)
- [启动项目](#启动项目)
- [API 文档](#api-文档)
  - [用户管理](#用户管理)
  - [文章管理](#文章管理)
  - [评论管理](#评论管理)
- [测试用例](#测试用例)
- [常见问题](#常见问题)

---

## 项目介绍

Blog System API 是一个功能完整的博客后端系统，提供了以下核心功能：

- **用户管理**：注册、登录、用户信息管理
- **文章管理**：创建、编辑、删除、发布文章
- **评论系统**：添加评论、回复评论、评论审核
- **身份认证**：基于 JWT Token 的认证机制
- **数据持久化**：使用 PostgreSQL 数据库存储数据

---

## 技术栈

| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.25.3 | 编程语言 |
| Gin | v1.11.0 | Web 框架 |
| GORM | v1.31.1 | ORM 框架 |
| PostgreSQL | 12+ | 关系型数据库 |
| JWT | v4.5.2 | 身份认证 |
| crypto | v0.40.0 | 密码加密 |

---

## 项目结构

```
blog-system/
├── main.go                      # 应用入口
├── go.mod                       # Go 模块文件
├── go.sum                       # Go 依赖锁定文件
├── config/                      # 配置相关
│   ├── db_config.go            # 数据库配置
│   └── jwt.go                  # JWT 配置
├── models/                      # 数据模型
│   ├── user.go                 # 用户模型
│   ├── post.go                 # 文章模型
│   └── comment.go              # 评论模型
├── controllers/                 # 控制器层
│   ├── user_controller.go      # 用户控制器
│   ├── post_controller.go      # 文章控制器
│   └── comment_controller.go   # 评论控制器
├── services/                    # 业务逻辑层
│   ├── user_service.go         # 用户服务
│   ├── post_service.go         # 文章服务
│   └── comment_service.go      # 评论服务
├── routes/                      # 路由配置
│   ├── user_routes.go          # 用户路由
│   ├── post_routes.go          # 文章路由
│   └── comment_routes.go       # 评论路由
├── middleware/                  # 中间件
│   └── auth.go                 # 认证中间件
├── dto/                         # 数据传输对象
│   ├── user/
│   │   ├── request.go
│   │   └── response.go
│   ├── post/
│   │   ├── request.go
│   │   └── response.go
│   └── comment/
├── util/                        # 工具函数
│   └── jwt_util.go             # JWT 工具
└── README.md                    # 项目说明文档
```

---

## 运行环境

### 系统要求

- **操作系统**：Linux、macOS 或 Windows
- **Go**：1.25.3 或以上版本
- **PostgreSQL**：12 或以上版本
- **RAM**：最小 2GB（推荐 4GB+）
- **磁盘空间**：最小 500MB

### 检查环境

```bash
# 检查 Go 版本
go version

# 检查 PostgreSQL 版本
psql --version
```

---

## 安装和配置

### 第一步：克隆或下载项目

```bash
git clone <repository-url>
cd blog-system
```

### 第二步：安装 Go 依赖

```bash
# 下载项目依赖
go mod download

# 验证依赖
go mod verify
```

### 第三步：配置数据库

#### 创建 PostgreSQL 数据库

```bash
# 登录 PostgreSQL
psql -U postgres

# 创建数据库用户（如未创建）
CREATE USER lhy WITH PASSWORD 'Abc1234%';

# 创建数据库
CREATE DATABASE pgdb;

# 赋予权限
GRANT ALL PRIVILEGES ON DATABASE pgdb TO lhy;

# 退出
\q
```

#### 设置环境变量

在项目根目录创建 `.env` 文件（可选，使用默认配置或设置环境变量）：

```bash
# 数据库配置
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=lhy
export DB_PASSWORD=Abc1234%
export DB_NAME=pgdb

# JWT 配置
export JWT_SECRET=your-secret-key-here
```

或者在 Linux/macOS 终端直接设置：

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=lhy
export DB_PASSWORD=Abc1234%
export DB_NAME=pgdb
```

### 第四步：验证配置

```bash
# 测试数据库连接
psql -U lhy -d pgdb -h localhost -c "SELECT version();"
```

---

## 启动项目

### 方式一：直接运行（开发环境）

```bash
# 进入项目目录
cd /root/workspace/blog-system

# 运行项目
go run main.go
```

输出示例：
```
Server starting on :8080
Successfully connected to PostgreSQL database!
```

### 方式二：编译后运行（生产环境）

```bash
# 编译项目
go build -o blog-system

# 运行可执行文件
./blog-system
```

### 方式三：使用 Go 开发工具

```bash
# 使用热重载（需要安装 air）
air

# 或使用其他开发工具如 CompileDaemon
```

### 方式四：Docker 运行（可选）

```bash
# 构建 Docker 镜像
docker build -t blog-system .

# 运行容器
docker run -p 8080:8080 --env-file .env blog-system
```

### 验证服务是否运行

打开浏览器或使用 curl 命令：

```bash
curl http://localhost:8080/health

# 响应应该是：
# {"status":"ok"}
```

---

## API 文档

服务器地址：`http://localhost:8080/api`

### 用户管理

#### 1. 用户注册

- **请求方式**：`POST`
- **路由**：`/api/register`
- **认证**：不需要
- **请求体**：
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "Password123!",
  "first_name": "John",
  "last_name": "Doe"
}
```
- **响应成功（201）**：
```json
{
  "code": 0,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "created_at": "2024-11-16T10:00:00Z"
  }
}
```
- **响应错误（400）**：
```json
{
  "code": 400,
  "message": "Email already exists"
}
```

#### 2. 用户登录

- **请求方式**：`POST`
- **路由**：`/api/login`
- **认证**：不需要
- **请求体**：
```json
{
  "email": "john@example.com",
  "password": "Password123!"
}
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "first_name": "John",
      "last_name": "Doe"
    }
  }
}
```

#### 3. 检查用户名是否存在

- **请求方式**：`POST`
- **路由**：`/api/check-username`
- **认证**：不需要
- **请求体**：
```json
{
  "username": "john_doe"
}
```
- **响应**：
```json
{
  "code": 0,
  "message": "Username is available",
  "data": {
    "available": true
  }
}
```

#### 4. 检查邮箱是否存在

- **请求方式**：`POST`
- **路由**：`/api/check-email`
- **认证**：不需要
- **请求体**：
```json
{
  "email": "john@example.com"
}
```

---

### 文章管理

#### 1. 获取所有文章（分页）

- **请求方式**：`GET`
- **路由**：`/api/posts`
- **认证**：不需要
- **查询参数**：
  - `page`：页码（默认 1）
  - `limit`：每页数量（默认 10）
  - `status`：文章状态（published/draft/archived）
- **请求示例**：
```
GET /api/posts?page=1&limit=10&status=published
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Posts retrieved successfully",
  "data": {
    "total": 25,
    "page": 1,
    "limit": 10,
    "posts": [
      {
        "id": 1,
        "title": "My First Blog Post",
        "excerpt": "This is my first post...",
        "slug": "my-first-blog-post",
        "status": "published",
        "comment_count": 3,
        "user_id": 1,
        "created_at": "2024-11-16T10:00:00Z",
        "updated_at": "2024-11-16T10:00:00Z",
        "published_at": "2024-11-16T10:00:00Z"
      }
    ]
  }
}
```

#### 2. 获取文章详情

- **请求方式**：`GET`
- **路由**：`/api/posts/:id`
- **认证**：不需要
- **路径参数**：`id` 文章 ID
- **请求示例**：
```
GET /api/posts/1
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Post retrieved successfully",
  "data": {
    "id": 1,
    "title": "My First Blog Post",
    "content": "## Introduction\n\nThis is my first blog post...",
    "excerpt": "This is my first post...",
    "slug": "my-first-blog-post",
    "status": "published",
    "comment_count": 3,
    "comment_status": "open",
    "user": {
      "id": 1,
      "username": "john_doe",
      "first_name": "John",
      "last_name": "Doe"
    },
    "comments": [
      {
        "id": 1,
        "content": "Great post!",
        "author_name": "Jane",
        "author_email": "jane@example.com",
        "status": "approved",
        "created_at": "2024-11-16T11:00:00Z"
      }
    ],
    "created_at": "2024-11-16T10:00:00Z",
    "updated_at": "2024-11-16T10:00:00Z"
  }
}
```

#### 3. 创建新文章（需要认证）

- **请求方式**：`POST`
- **路由**：`/api/posts/create`
- **认证**：需要（在请求头中提供 JWT Token）
- **请求头**：
```
Authorization: Bearer <your_jwt_token>
```
- **请求体**：
```json
{
  "title": "My Second Blog Post",
  "content": "# Introduction\n\nThis is my second post...",
  "excerpt": "This is my second post...",
  "slug": "my-second-blog-post",
  "status": "published",
  "comment_status": "open"
}
```
- **响应成功（201）**：
```json
{
  "code": 0,
  "message": "Post created successfully",
  "data": {
    "id": 2,
    "title": "My Second Blog Post",
    "content": "# Introduction\n\nThis is my second post...",
    "slug": "my-second-blog-post",
    "status": "published",
    "user_id": 1,
    "created_at": "2024-11-16T12:00:00Z"
  }
}
```

#### 4. 更新文章（需要认证）

- **请求方式**：`PUT`
- **路由**：`/api/posts/:id`
- **认证**：需要
- **请求头**：
```
Authorization: Bearer <your_jwt_token>
```
- **请求体**：
```json
{
  "title": "Updated Blog Post Title",
  "content": "Updated content...",
  "excerpt": "Updated excerpt...",
  "status": "published"
}
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Post updated successfully",
  "data": {
    "id": 1,
    "title": "Updated Blog Post Title",
    "content": "Updated content..."
  }
}
```

#### 5. 删除文章（需要认证）

- **请求方式**：`DELETE`
- **路由**：`/api/posts/:id`
- **认证**：需要
- **请求头**：
```
Authorization: Bearer <your_jwt_token>
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Post deleted successfully"
}
```

#### 6. 获取我的文章（需要认证）

- **请求方式**：`GET`
- **路由**：`/api/my-posts`
- **认证**：需要
- **查询参数**：
  - `page`：页码（默认 1）
  - `limit`：每页数量（默认 10）
- **请求示例**：
```
GET /api/my-posts?page=1&limit=10
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "User posts retrieved successfully",
  "data": {
    "total": 5,
    "page": 1,
    "limit": 10,
    "posts": [...]
  }
}
```

---

### 评论管理

#### 1. 获取评论列表

- **请求方式**：`GET`
- **路由**：`/api/comments`
- **认证**：不需要
- **查询参数**：
  - `post_id`：文章 ID（必需）
  - `status`：评论状态（pending/approved/rejected）
  - `page`：页码（默认 1）
  - `limit`：每页数量（默认 10）
- **请求示例**：
```
GET /api/comments?post_id=1&status=approved&page=1&limit=10
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Comments retrieved successfully",
  "data": {
    "total": 5,
    "page": 1,
    "limit": 10,
    "comments": [
      {
        "id": 1,
        "content": "Great article!",
        "author_name": "Jane Doe",
        "author_email": "jane@example.com",
        "status": "approved",
        "post_id": 1,
        "created_at": "2024-11-16T11:00:00Z",
        "replies": []
      }
    ]
  }
}
```

#### 2. 创建评论（需要认证）

- **请求方式**：`POST`
- **路由**：`/api/comments`
- **认证**：需要
- **请求头**：
```
Authorization: Bearer <your_jwt_token>
```
- **请求体**：
```json
{
  "content": "This is a great article! I learned a lot.",
  "post_id": 1,
  "parent_id": null
}
```
- **响应成功（201）**：
```json
{
  "code": 0,
  "message": "Comment created successfully",
  "data": {
    "id": 2,
    "content": "This is a great article! I learned a lot.",
    "post_id": 1,
    "status": "pending",
    "created_at": "2024-11-16T12:00:00Z"
  }
}
```

#### 3. 删除评论（需要认证）

- **请求方式**：`DELETE`
- **路由**：`/api/comments/:id`
- **认证**：需要
- **请求头**：
```
Authorization: Bearer <your_jwt_token>
```
- **响应成功（200）**：
```json
{
  "code": 0,
  "message": "Comment deleted successfully"
}
```

---

## 测试用例

### 使用 Postman 进行测试

#### 第一步：导入或创建集合

1. 打开 Postman
2. 创建新的 Collection（集合）：点击 `+ New` > `Collection`
3. 命名为 "Blog System API"

#### 第二步：环境设置

创建测试环境变量：

1. 点击 `Environments` > `+ Create New`
2. 命名为 "Blog System Dev"
3. 添加以下变量：
   - `base_url`: `http://localhost:8080/api`
   - `token`: 留空（登录后会填充）
   - `user_id`: 1
   - `post_id`: 1
   - `comment_id`: 1

#### 测试用例场景

##### 场景 1：用户注册与登录

**测试 1.1：注册新用户**

```
POST {{base_url}}/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "Test1234!",
  "first_name": "Test",
  "last_name": "User"
}
```

**预期结果**：
- 状态码：201
- 响应包含用户 ID 和创建时间

**测试 1.2：用户登录**

```
POST {{base_url}}/login
Content-Type: application/json

{
  "email": "test@example.com",
  "password": "Test1234!"
}
```

**预期结果**：
- 状态码：200
- 响应包含 JWT Token
- 将 Token 保存到环境变量 `{{token}}`

**测试 1.3：用户名已存在**

```
POST {{base_url}}/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "different@example.com",
  "password": "Test1234!",
  "first_name": "Test",
  "last_name": "User"
}
```

**预期结果**：
- 状态码：400
- 错误消息：用户名已存在

---

##### 场景 2：文章管理

**测试 2.1：创建新文章**

```
POST {{base_url}}/posts/create
Authorization: Bearer {{token}}
Content-Type: application/json

{
  "title": "Go 语言快速入门",
  "content": "# Go 语言简介\n\nGo 是一门由 Google 开发的编程语言...",
  "excerpt": "学习 Go 语言基础概念",
  "slug": "go-quick-start",
  "status": "published",
  "comment_status": "open"
}
```

**预期结果**：
- 状态码：201
- 响应包含新创建的文章 ID
- 将 Post ID 保存到环境变量 `{{post_id}}`

**测试 2.2：获取所有文章**

```
GET {{base_url}}/posts?page=1&limit=10&status=published
```

**预期结果**：
- 状态码：200
- 返回文章列表和分页信息

**测试 2.3：获取文章详情**

```
GET {{base_url}}/posts/{{post_id}}
```

**预期结果**：
- 状态码：200
- 返回完整的文章信息、作者信息和评论列表

**测试 2.4：更新文章**

```
PUT {{base_url}}/posts/{{post_id}}
Authorization: Bearer {{token}}
Content-Type: application/json

{
  "title": "Go 语言快速入门 - 更新版",
  "content": "# Go 语言简介\n\n更新内容...",
  "status": "published"
}
```

**预期结果**：
- 状态码：200
- 返回更新后的文章信息

**测试 2.5：删除文章**

```
DELETE {{base_url}}/posts/{{post_id}}
Authorization: Bearer {{token}}
```

**预期结果**：
- 状态码：200
- 返回删除成功消息

**测试 2.6：获取我的文章**

```
GET {{base_url}}/my-posts?page=1&limit=10
Authorization: Bearer {{token}}
```

**预期结果**：
- 状态码：200
- 返回当前用户的文章列表

---

##### 场景 3：评论管理

**测试 3.1：添加评论**

```
POST {{base_url}}/comments
Authorization: Bearer {{token}}
Content-Type: application/json

{
  "content": "非常好的文章，学到了很多东西！",
  "post_id": {{post_id}},
  "parent_id": null
}
```

**预期结果**：
- 状态码：201
- 返回新创建的评论 ID
- 将 Comment ID 保存到环境变量 `{{comment_id}}`

**测试 3.2：获取评论列表**

```
GET {{base_url}}/comments?post_id={{post_id}}&status=approved&page=1&limit=10
```

**预期结果**：
- 状态码：200
- 返回文章的评论列表

**测试 3.3：删除评论**

```
DELETE {{base_url}}/comments/{{comment_id}}
Authorization: Bearer {{token}}
```

**预期结果**：
- 状态码：200
- 返回删除成功消息

---

### 完整测试流程脚本

如果使用 curl 命令进行测试：

```bash
#!/bin/bash

BASE_URL="http://localhost:8080/api"

# 1. 注册用户
echo "=== 1. 注册用户 ==="
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "Test1234!",
    "first_name": "Test",
    "last_name": "User"
  }')
echo $REGISTER_RESPONSE | jq .

# 2. 登录
echo -e "\n=== 2. 用户登录 ==="
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Test1234!"
  }')
echo $LOGIN_RESPONSE | jq .
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.data.token')

# 3. 创建文章
echo -e "\n=== 3. 创建文章 ==="
CREATE_POST_RESPONSE=$(curl -s -X POST "$BASE_URL/posts/create" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go 语言快速入门",
    "content": "# Go 语言简介\n\nGo 是一门由 Google 开发的编程语言...",
    "excerpt": "学习 Go 语言基础概念",
    "slug": "go-quick-start",
    "status": "published",
    "comment_status": "open"
  }')
echo $CREATE_POST_RESPONSE | jq .
POST_ID=$(echo $CREATE_POST_RESPONSE | jq -r '.data.id')

# 4. 获取所有文章
echo -e "\n=== 4. 获取所有文章 ==="
curl -s -X GET "$BASE_URL/posts?page=1&limit=10" | jq .

# 5. 获取文章详情
echo -e "\n=== 5. 获取文章详情 ==="
curl -s -X GET "$BASE_URL/posts/$POST_ID" | jq .

# 6. 创建评论
echo -e "\n=== 6. 创建评论 ==="
CREATE_COMMENT_RESPONSE=$(curl -s -X POST "$BASE_URL/comments" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"content\": \"非常好的文章！\",
    \"post_id\": $POST_ID,
    \"parent_id\": null
  }")
echo $CREATE_COMMENT_RESPONSE | jq .

# 7. 获取评论
echo -e "\n=== 7. 获取评论列表 ==="
curl -s -X GET "$BASE_URL/comments?post_id=$POST_ID" | jq .

echo -e "\n=== 测试完成 ==="
```

保存为 `test.sh`，然后运行：

```bash
chmod +x test.sh
./test.sh
```

---

### 测试结果示例

| 测试项 | 状态码 | 结果 | 备注 |
|--------|--------|------|------|
| 用户注册 | 201 | ✅ 成功 | 返回用户 ID |
| 用户登录 | 200 | ✅ 成功 | 返回 JWT Token |
| 创建文章 | 201 | ✅ 成功 | 返回文章 ID |
| 获取文章列表 | 200 | ✅ 成功 | 返回分页数据 |
| 获取文章详情 | 200 | ✅ 成功 | 包含评论列表 |
| 更新文章 | 200 | ✅ 成功 | 文章信息已更新 |
| 删除文章 | 200 | ✅ 成功 | 文章已删除 |
| 创建评论 | 201 | ✅ 成功 | 返回评论 ID |
| 获取评论列表 | 200 | ✅ 成功 | 返回分页评论 |
| 删除评论 | 200 | ✅ 成功 | 评论已删除 |

---

## 常见问题

### Q1：无法连接到数据库

**问题**：`Failed to connect to database: connection refused`

**解决方案**：
1. 检查 PostgreSQL 是否正在运行：
```bash
sudo systemctl status postgresql
```
2. 启动 PostgreSQL：
```bash
sudo systemctl start postgresql
```
3. 验证数据库连接信息（主机、端口、用户名、密码）
4. 确保已创建数据库和用户

---

### Q2：端口 8080 已被占用

**问题**：`listen tcp :8080: bind: address already in use`

**解决方案**：
1. 查找占用该端口的进程：
```bash
lsof -i :8080
```
2. 结束该进程：
```bash
kill -9 <PID>
```
3. 或使用其他端口（修改 main.go 中的端口号）

---

### Q3：JWT Token 验证失败

**问题**：`Invalid or expired token`

**解决方案**：
1. 确保在请求头中正确包含 Token：
```
Authorization: Bearer <token>
```
2. Token 可能已过期，需要重新登录获取新 Token
3. 检查 JWT 密钥配置是否正确

---

### Q4：如何重置数据库

**解决方案**：
```bash
# 登录 PostgreSQL
psql -U lhy -d pgdb

# 删除所有表
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS posts CASCADE;
DROP TABLE IF EXISTS users CASCADE;

# 退出
\q

# 重新运行应用（会自动创建表）
go run main.go
```

---

### Q5：如何修改服务器端口

**解决方案**：

编辑 `main.go`，找到以下代码：

```go
if err := r.Run(":8080"); err != nil {
    log.Fatal("Failed to start server:", err)
}
```

修改为所需的端口，例如 9000：

```go
if err := r.Run(":9000"); err != nil {
    log.Fatal("Failed to start server:", err)
}
```

然后重新运行：

```bash
go run main.go
```

---

### Q6：如何在生产环境中部署

**推荐方案**：

1. **使用 Systemd 服务**：
```bash
# 编译项目
go build -o blog-system

# 创建 systemd 服务文件
sudo nano /etc/systemd/system/blog-system.service
```

2. **服务文件内容**：
```ini
[Unit]
Description=Blog System API
After=network.target postgresql.service

[Service]
Type=simple
User=blog
WorkingDirectory=/opt/blog-system
ExecStart=/opt/blog-system/blog-system
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
```

3. **启动服务**：
```bash
sudo systemctl enable blog-system
sudo systemctl start blog-system
```

4. **使用 Nginx 反向代理**：
```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

---

## 项目依赖

### 主要依赖包

| 包名 | 版本 | 用途 |
|------|------|------|
| gin-gonic/gin | v1.11.0 | Web 框架 |
| gorm.io/gorm | v1.31.1 | ORM 框架 |
| gorm.io/driver/postgres | v1.6.0 | PostgreSQL 驱动 |
| golang-jwt/jwt | v4.5.2 | JWT 认证 |
| golang.org/x/crypto | v0.40.0 | 加密库 |

### 查看完整依赖

```bash
go list -m all
```

---

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

---

## 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。

---

## 联系方式

- 项目主页：[GitHub Repository](https://github.com/yourusername/blog-system)
- 问题反馈：[Issues](https://github.com/yourusername/blog-system/issues)
- Email：support@yourdomain.com

---

## 更新日志

### v1.0.0 (2024-11-16)

- ✨ 初始发布
- ✅ 完整的用户认证系统（注册、登录）
- ✅ 文章 CRUD 操作
- ✅ 评论系统（发布、删除）
- ✅ JWT 令牌认证
- ✅ PostgreSQL 数据库集成
- ✅ API 文档

---

**最后更新**：2024-11-16

**维护者**：Blog System Team
