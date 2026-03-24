# 公考备考 App - Go 后端

## 📦 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── config/                  # 配置管理
│   ├── handler/                 # HTTP 处理器
│   ├── service/                 # 业务逻辑
│   ├── repository/              # 数据访问
│   ├── model/                   # 数据模型
│   ├── middleware/              # 中间件
│   └── utils/                   # 工具函数
├── api/                         # API 定义
├── pkg/                         # 公共包
├── migrations/                  # 数据库迁移
├── configs/                     # 配置文件
└── scripts/                     # 脚本
```

## 🚀 快速开始

### 1. 环境要求

- Go 1.21+
- PostgreSQL 15+
- Redis 7+

### 2. 安装依赖

```bash
cd backend
go mod download
```

### 3. 配置数据库

编辑 `configs/config.yaml`：

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: your_password
  dbname: exam_db
```

### 4. 创建数据库

```bash
psql -U postgres
CREATE DATABASE exam_db;
\q
```

### 5. 执行数据库迁移

```bash
psql -U postgres -d exam_db < ../database/schema.sql
```

### 6. 启动服务

```bash
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动

## 📡 API 接口

### 用户认证

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/login | 用户登录 |
| POST | /api/v1/auth/register | 用户注册 |
| POST | /api/v1/auth/logout | 用户登出 |

### 用户管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/user/profile | 获取用户信息 |
| PUT | /api/v1/user/profile | 更新用户信息 |

### 题目管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/questions | 获取题目列表 |
| GET | /api/v1/questions/:id | 获取单题详情 |
| POST | /api/v1/questions/answer | 提交答案 |

### 练习管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/practice/start | 开始练习 |
| POST | /api/v1/practice/submit | 提交练习 |
| GET | /api/v1/practice/history | 练习历史 |

### 错题本

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/wrong/questions | 获取错题列表 |
| DELETE | /api/v1/wrong/questions/:id | 移除错题 |

### 工具

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/tools/idioms | 获取成语 |
| GET | /api/v1/tools/events | 获取时政 |

### 管理后台

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/admin/questions | 题目列表 |
| POST | /api/v1/admin/questions | 创建题目 |
| PUT | /api/v1/admin/questions/:id | 更新题目 |
| DELETE | /api/v1/admin/questions/:id | 删除题目 |
| GET | /api/v1/admin/users | 用户列表 |
| GET | /api/v1/admin/stats/overview | 统计概览 |

## 🔧 开发

### 运行测试

```bash
go test ./...
```

### 代码格式化

```bash
go fmt ./...
```

### 代码检查

```bash
go vet ./...
```

### 构建

```bash
go build -o exam-backend cmd/server/main.go
```

## 📝 配置说明

### 配置文件位置

- 开发环境：`configs/config.yaml`
- 生产环境：通过环境变量覆盖

### 环境变量

| 变量 | 说明 | 示例 |
|------|------|------|
| SERVER_PORT | 服务端口 | 8080 |
| DATABASE_HOST | 数据库主机 | localhost |
| DATABASE_PORT | 数据库端口 | 5432 |
| DATABASE_USER | 数据库用户 | postgres |
| DATABASE_PASSWORD | 数据库密码 | password |
| DATABASE_NAME | 数据库名称 | exam_db |
| REDIS_HOST | Redis 主机 | localhost |
| REDIS_PORT | Redis 端口 | 6379 |
| JWT_SECRET | JWT 密钥 | your-secret-key |

## 🛠️ 技术栈

- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL
- **缓存**: Redis
- **认证**: JWT
- **配置**: Viper
- **日志**: Zap

## 📄 License

MIT
