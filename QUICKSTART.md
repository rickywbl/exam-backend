# 🚀 公考备考 App - 后端快速开始

## ✅ 已完成的工作

### 1. 项目结构
```
backend/
├── cmd/server/main.go           # 主入口 ✅
├── internal/
│   ├── config/config.go         # 配置管理 ✅
│   ├── handler/
│   │   ├── auth.go             # 认证接口 ✅
│   │   └── question.go         # 题目接口 ✅
│   ├── middleware/
│   │   ├── auth.go             # JWT 认证 ✅
│   │   ├── cors.go             # 跨域 ✅
│   │   └── logger.go           # 日志 ✅
│   ├── model/models.go          # 数据模型 ✅
│   └── repository/database.go   # 数据库连接 ✅
├── configs/config.yaml          # 配置文件 ✅
├── go.mod                       # 依赖管理 ✅
└── README.md                    # 文档 ✅
```

### 2. 已实现的功能

#### 用户认证
- ✅ POST /api/v1/auth/login - 用户登录
- ✅ POST /api/v1/auth/register - 用户注册
- ✅ POST /api/v1/auth/logout - 用户登出
- ✅ GET /api/v1/user/profile - 获取用户信息
- ✅ PUT /api/v1/user/profile - 更新用户信息

#### 题目管理
- ✅ GET /api/v1/questions - 获取题目列表
- ✅ GET /api/v1/questions/:id - 获取单题详情
- ✅ POST /api/v1/questions/answer - 提交答案
- ✅ GET /api/v1/wrong/questions - 获取错题
- ✅ DELETE /api/v1/wrong/questions/:id - 删除错题

#### 管理后台
- ✅ GET /api/v1/admin/questions - 题目列表
- ✅ POST /api/v1/admin/questions - 创建题目
- ✅ PUT /api/v1/admin/questions/:id - 更新题目
- ✅ DELETE /api/v1/admin/questions/:id - 删除题目
- ✅ GET /api/v1/admin/users - 用户列表
- ✅ GET /api/v1/admin/stats/overview - 统计概览

---

## 📋 下一步操作

### 第 1 步：安装 Go

```bash
# Ubuntu/Debian
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

### 第 2 步：安装 PostgreSQL

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install postgresql postgresql-contrib

# 启动服务
sudo systemctl start postgresql
sudo systemctl enable postgresql

# 创建数据库
sudo -u postgres psql
CREATE DATABASE exam_db;
\q
```

### 第 3 步：安装 Redis

```bash
# Ubuntu/Debian
sudo apt install redis-server

# 启动服务
sudo systemctl start redis
sudo systemctl enable redis

# 测试连接
redis-cli ping
```

### 第 4 步：初始化数据库

```bash
cd /root/.openclaw/workspace/projects/exam-app

# 执行 SQL 脚本
psql -U postgres -d exam_db < database/schema.sql
```

### 第 5 步：配置后端

```bash
cd backend

# 编辑配置文件
vim configs/config.yaml

# 修改数据库连接信息
database:
  host: localhost
  port: 5432
  user: postgres
  password: YOUR_PASSWORD  # 改成你的密码
  dbname: exam_db
```

### 第 6 步：安装依赖

```bash
cd backend
go mod download
```

### 第 7 步：启动服务

```bash
# 方式 1：直接运行
go run cmd/server/main.go

# 方式 2：使用启动脚本
./start.sh

# 方式 3：构建后运行
go build -o bin/server cmd/server/main.go
./bin/server
```

### 第 8 步：测试接口

```bash
# 健康检查
curl http://localhost:8080/health

# 用户注册
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "123456",
    "nickname": "测试用户"
  }'

# 用户登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "123456"
  }'
```

---

## 🎯 后续开发计划

### Phase 1 - 完善后端（1-2 周）
- [ ] 安装 Go 环境
- [ ] 安装 PostgreSQL + Redis
- [ ] 执行数据库迁移
- [ ] 启动后端服务
- [ ] 测试基础 API

### Phase 2 - 管理后台（2 周）
- [ ] 初始化 Vue3 项目
- [ ] 实现登录页面
- [ ] 实现 Dashboard
- [ ] 实现题目管理页面
- [ ] 对接后端 API

### Phase 3 - 小程序（3 周）
- [ ] 初始化 UniApp 项目
- [ ] 实现首页
- [ ] 实现刷题页面
- [ ] 实现工具集合
- [ ] 实现错题本
- [ ] 对接后端 API

### Phase 4 - 优化上线（2 周）
- [ ] 性能优化
- [ ] Bug 修复
- [ ] 部署上线
- [ ] 录入题库数据

---

## 📞 需要帮助？

遇到问题可以：
1. 查看 `README.md` 详细文档
2. 检查日志输出
3. 查看 Go 错误信息

---

**当前状态：后端框架已完成，等待环境安装后启动！** 🚀
