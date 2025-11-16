# 快速启动指南

## 开发环境快速启动（3分钟）

### 前置条件

```bash
# 检查 Go 版本（需要 1.20+）
go version

# 检查 PostgreSQL（需要 12+）
psql --version
```

### 一键启动

#### 1. 数据库初始化

```bash
# 使用默认配置启动数据库（如果已安装 PostgreSQL）
# Linux/macOS
sudo systemctl start postgresql

# 创建用户和数据库
psql -U postgres << EOF
CREATE USER lhy WITH PASSWORD 'Abc1234%';
CREATE DATABASE pgdb;
GRANT ALL PRIVILEGES ON DATABASE pgdb TO lhy;
\q
EOF
```

#### 2. 启动应用

```bash
# 进入项目目录
cd /root/workspace/blog-system

# 下载依赖
go mod download

# 运行应用
go run main.go
```

**预期输出**：
```
Successfully connected to PostgreSQL database!
Server starting on :8080
```

#### 3. 验证服务

```bash
# 新开一个终端，测试健康检查
curl http://localhost:8080/health

# 输出：{"status":"ok"}
```

---

## 使用 Docker 启动（推荐生产环境）

### 前置条件

```bash
# 检查 Docker 和 Docker Compose
docker --version
docker-compose --version
```

### 一键部署

```bash
# 进入项目目录
cd /root/workspace/blog-system

# 启动所有服务（包括 PostgreSQL）
docker-compose up -d

# 查看日志
docker-compose logs -f blog-api

# 验证服务
curl http://localhost:8080/health
```

### 停止服务

```bash
docker-compose down
```

---

## 常用命令

### 开发相关

```bash
# 运行应用（开发模式）
go run main.go

# 编译应用
go build -o blog-system

# 运行编译后的应用
./blog-system

# 运行测试
go test ./...

# 查看测试覆盖率
go test -cover ./...
```

### 数据库相关

```bash
# 连接数据库
psql -U lhy -d pgdb -h localhost

# 重置数据库
psql -U lhy -d pgdb << EOF
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS posts CASCADE;
DROP TABLE IF EXISTS users CASCADE;
\q
EOF

# 备份数据库
pg_dump -U lhy -d pgdb > backup.sql

# 恢复数据库
psql -U lhy -d pgdb < backup.sql
```

### 依赖管理

```bash
# 更新所有依赖
go get -u ./...

# 清理未使用的依赖
go mod tidy

# 查看依赖树
go mod graph
```

---

## 环境变量配置

### 方式一：.env 文件

1. 复制 `.env.example` 文件：
```bash
cp .env.example .env
```

2. 编辑 `.env` 文件：
```bash
nano .env
```

3. 修改所需配置后保存

### 方式二：系统环境变量

```bash
# Linux/macOS
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=lhy
export DB_PASSWORD=Abc1234%
export DB_NAME=pgdb

# Windows (PowerShell)
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
# 其他变量类似
```

### 方式三：Docker 环境变量

在 `docker-compose.yml` 中配置：
```yaml
environment:
  DB_HOST: postgres
  DB_PORT: 5432
  DB_USER: lhy
  DB_PASSWORD: Abc1234%
  DB_NAME: pgdb
```

---

## 故障排除

### 问题 1：端口被占用

```bash
# 查看占用 8080 端口的进程
lsof -i :8080

# 杀死进程
kill -9 <PID>

# 或使用其他端口
go run main.go -port 9000
```

### 问题 2：数据库连接失败

```bash
# 检查 PostgreSQL 服务状态
sudo systemctl status postgresql

# 启动 PostgreSQL
sudo systemctl start postgresql

# 测试连接
psql -U lhy -d pgdb -h localhost -c "SELECT version();"
```

### 问题 3：JWT Token 过期

```bash
# 重新登录获取新 Token
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!"}'
```

---

## 性能优化建议

1. **数据库优化**
   - 为经常查询的字段添加索引
   - 使用连接池管理数据库连接
   - 定期清理软删除的数据

2. **API 优化**
   - 添加缓存层（Redis）
   - 实现请求速率限制
   - 使用 GZIP 压缩响应

3. **应用优化**
   - 启用 Gin 生产模式
   - 添加日志聚合
   - 实现性能监控

---

## 下一步

- [ ] 部署到测试环境
- [ ] 进行性能测试
- [ ] 配置 HTTPS
- [ ] 设置自动备份
- [ ] 添加监控告警
- [ ] 编写 API 文档

---

**需要帮助？**参考主 README.md 文件中的常见问题部分。
