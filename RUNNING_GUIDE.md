# 🚀 视频课程平台运行指南

## 📋 前置要求

### 后端要求
- Go 1.19+ 
- PostgreSQL 12+
- Git

### 前端要求
- Node.js 16+
- npm 或 yarn

## 🛠️ 环境准备

### 1. 数据库设置

#### 安装 PostgreSQL
```bash
# Windows (使用 Chocolatey)
choco install postgresql

# 或者下载安装包
# https://www.postgresql.org/download/windows/
```

#### 创建数据库
```sql
-- 连接到 PostgreSQL
psql -U postgres

-- 创建数据库
CREATE DATABASE video_course_platform;

-- 创建用户（可选）
CREATE USER course_user WITH PASSWORD 'password';
GRANT ALL PRIVILEGES ON DATABASE video_course_platform TO course_user;
```

### 2. 环境变量配置

检查并修改 `.env` 文件：
```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password  # 修改为你的密码
DB_NAME=video_course_platform
DB_SSLMODE=disable

# JWT配置
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production

# 服务器配置
PORT=8080

# 环境
ENV=development
```

## 🎯 后端运行

### 1. 安装依赖
```bash
go mod download
go mod tidy
```

### 2. 数据库迁移
```bash
# 运行数据库迁移
go run cmd/migrate/main.go

# 或者使用编译后的程序
go build -o migrate.exe cmd/migrate/main.go
./migrate.exe
```

### 3. 运行种子数据（可选）
```bash
# 添加测试数据
go run scripts/seed.go

# 或者使用编译后的程序
go build -o scripts.exe scripts/seed.go
./scripts.exe
```

### 4. 启动后端服务器
```bash
# 开发模式运行
go run cmd/server/main.go

# 或者编译后运行
go build -o server.exe cmd/server/main.go
./server.exe
```

服务器将在 `http://localhost:8080` 启动

### 5. 验证后端运行
```bash
# 检查健康状态
curl http://localhost:8080/health

# 或者在浏览器中访问
# http://localhost:8080/health
```

## 🎨 前端运行

### 1. 进入前端目录
```bash
cd frontend
```

### 2. 安装依赖
```bash
# 使用 npm
npm install

# 或使用 yarn
yarn install
```

### 3. 配置前端环境变量
检查 `frontend/.env` 文件：
```bash
# API 基础URL
VITE_API_BASE_URL=http://localhost:8080/api

# 应用标题
VITE_APP_TITLE=视频课程平台

# 环境
VITE_ENV=development
```

### 4. 启动前端开发服务器
```bash
# 使用 npm
npm run dev

# 或使用 yarn
yarn dev
```

前端将在 `http://localhost:5173` 启动

## 🧪 运行测试

### 后端测试
```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./pkg/jwt
go test ./pkg/auth
go test ./pkg/database

# 运行测试并显示覆盖率
go test -cover ./...

# 运行测试并生成详细报告
go test -v ./...
```

### 前端测试
```bash
cd frontend

# 运行 ESLint 检查
npm run lint

# 如果有测试文件，运行测试
npm test
```

## 🔧 开发工具

### 1. 热重载开发（推荐）

#### 安装 Air（Go 热重载工具）
```bash
go install github.com/cosmtrek/air@latest
```

#### 使用 Air 运行后端
```bash
# 在项目根目录运行
air

# Air 会监控文件变化并自动重启服务器
```

### 2. 数据库监控
```bash
# 启动数据库监控工具
go run cmd/monitor/main.go

# 或者使用编译后的程序
go build -o monitor.exe cmd/monitor/main.go
./monitor.exe
```

### 3. API 测试

#### 使用 curl 测试 API
```bash
# 用户注册
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "rabbit_code": "RB001",
    "password": "password123",
    "username": "testuser"
  }'

# 用户登录
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "login": "13800138000",
    "password": "password123"
  }'

# 获取课程列表
curl http://localhost:8080/api/courses
```

#### 使用 Postman 或 Insomnia
导入 API 文档或手动创建请求来测试各个端点。

## 🐳 Docker 运行（可选）

### 1. 使用 Docker Compose
```bash
# 启动所有服务（包括数据库）
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

### 2. 单独构建镜像
```bash
# 构建后端镜像
docker build -f Dockerfile.backend -t video-course-backend .

# 构建前端镜像
docker build -f frontend/Dockerfile.frontend -t video-course-frontend ./frontend
```

## 📊 监控和日志

### 1. 查看应用日志
```bash
# 后端日志会输出到控制台
# 前端日志在浏览器开发者工具中查看
```

### 2. 数据库连接测试
```bash
# 测试数据库连接
psql -h localhost -p 5432 -U postgres -d video_course_platform -c "SELECT version();"
```

## 🚨 常见问题排查

### 1. 后端启动失败
```bash
# 检查端口是否被占用
netstat -ano | findstr :8080

# 检查数据库连接
go run cmd/migrate/main.go
```

### 2. 前端启动失败
```bash
# 清除 node_modules 重新安装
cd frontend
rm -rf node_modules package-lock.json
npm install
```

### 3. 数据库连接问题
```bash
# 检查 PostgreSQL 服务状态
# Windows: 服务管理器中查看 postgresql 服务
# 或者检查配置文件中的数据库连接信息
```

### 4. API 请求失败
- 检查后端服务是否正常运行
- 检查前端的 API 基础URL 配置
- 查看浏览器网络面板的错误信息

## 🎯 完整启动流程

### 开发环境快速启动
```bash
# 1. 启动数据库（确保 PostgreSQL 运行）

# 2. 后端（在项目根目录）
go run cmd/migrate/main.go  # 运行迁移
go run cmd/server/main.go   # 启动后端服务器

# 3. 前端（新开终端窗口）
cd frontend
npm run dev                 # 启动前端开发服务器

# 4. 访问应用
# 前端: http://localhost:5173
# 后端API: http://localhost:8080
# 健康检查: http://localhost:8080/health
```

### 生产环境部署
```bash
# 1. 构建前端
cd frontend
npm run build

# 2. 构建后端
go build -o server.exe cmd/server/main.go

# 3. 运行迁移
go run cmd/migrate/main.go

# 4. 启动服务器
./server.exe
```

## 📝 开发建议

1. **使用 Air 进行热重载开发**，提高开发效率
2. **定期运行测试**，确保代码质量
3. **使用 Git 进行版本控制**，及时提交代码
4. **查看日志**，及时发现和解决问题
5. **使用 API 测试工具**，验证接口功能

现在你可以按照这个指南来运行和测试你的视频课程平台了！🚀