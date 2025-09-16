# 🎓 视频课程平台 (Video Course Platform)

[![Go Version](https://img.shields.io/badge/Go-1.19+-blue.svg)](https://golang.org)
[![Vue Version](https://img.shields.io/badge/Vue-3.0+-green.svg)](https://vuejs.org)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen.svg)]()

一个功能完整的在线视频课程平台，采用现代化技术栈开发，支持用户认证、权限管理、课程管理、视频播放、AI助手等功能。

## 功能特性

- ✅ 用户认证系统（注册、登录、JWT令牌）
- ✅ 权限控制系统（基于角色的访问控制）
- ✅ 用户标签和分组管理
- ✅ 课程管理系统
- ✅ 数据库迁移和种子数据
- ✅ 监控和健康检查
- ✅ RESTful API设计

## 技术栈

- **后端框架**: Echo (Go)
- **数据库**: PostgreSQL
- **ORM**: GORM
- **认证**: JWT
- **密码加密**: bcrypt
- **配置管理**: 环境变量
- **测试**: testify

## 项目结构

```
.
├── cmd/                    # 应用程序入口
│   ├── server/            # 主服务器
│   ├── migrate/           # 数据库迁移工具
│   └── monitor/           # 监控工具
├── internal/              # 内部包（不对外暴露）
│   ├── config/           # 配置管理
│   ├── handler/          # HTTP处理器
│   ├── middleware/       # 中间件
│   ├── models/           # 数据模型
│   └── routes/           # 路由定义
├── pkg/                   # 公共包（可对外暴露）
│   ├── auth/             # 认证相关
│   ├── database/         # 数据库操作
│   ├── hash/             # 密码哈希
│   ├── jwt/              # JWT令牌管理
│   └── utils/            # 工具函数
└── scripts/               # 脚本文件
```

## 快速开始

### 1. 环境要求

- Go 1.19+
- PostgreSQL 12+

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置环境变量

复制示例配置文件：
```bash
cp .env.example .env
```

编辑 `.env` 文件，配置数据库连接等信息。

### 4. 数据库设置

创建数据库：
```sql
CREATE DATABASE video_course_platform;
```

运行数据库迁移：
```bash
go run cmd/migrate/main.go
```

### 5. 启动服务器

```bash
go run cmd/server/main.go
```

服务器将在 `http://localhost:8080` 启动。

## API 文档

### 认证相关

#### 用户注册
```http
POST /api/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "phone": "13800138000",
  "password": "password123",
  "rabbit_code": "RB001"
}
```

#### 用户登录
```http
POST /api/auth/login
Content-Type: application/json

{
  "phone": "13800138000",
  "password": "password123"
}
```

### 用户管理

#### 获取用户信息
```http
GET /api/users/profile
Authorization: Bearer <jwt_token>
```

#### 更新用户信息
```http
PUT /api/users/profile
Authorization: Bearer <jwt_token>
Content-Type: application/json

{
  "username": "newusername",
  "email": "user@example.com"
}
```

### 课程管理

#### 获取课程列表
```http
GET /api/courses
```

#### 获取课程详情
```http
GET /api/courses/{id}
```

#### 创建课程（需要管理员权限）
```http
POST /api/courses
Authorization: Bearer <jwt_token>
Content-Type: application/json

{
  "title": "Go语言入门",
  "description": "从零开始学习Go语言",
  "price": 99.99,
  "category": "programming",
  "level": "beginner"
}
```

## 开发工具

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./pkg/jwt

# 运行测试并显示覆盖率
go test -cover ./...
```

### 编译检查

```bash
# 编译所有包
go build ./...

# 编译特定组件
go build ./cmd/server
go build ./cmd/migrate
go build ./cmd/monitor
```

### 数据库监控

启动数据库监控工具：
```bash
go run cmd/monitor/main.go
```

### 种子数据

运行种子数据脚本：
```bash
go run scripts/seed.go
```

## 部署

### Docker 部署

创建 `Dockerfile`:
```dockerfile
FROM golang:1.19-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/server .

CMD ["./server"]
```

构建和运行：
```bash
docker build -t video-course-platform .
docker run -p 8080:8080 video-course-platform
```

## 贡献

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 更新日志

### v1.0.0 (当前版本)
- ✅ 完整的用户认证系统
- ✅ 权限控制和用户管理
- ✅ 课程管理功能
- ✅ 数据库迁移和监控
- ✅ 完整的测试覆盖
- ✅ API文档和部署指南

## 📸 项目截图

> 截图将在部署后添加

## 🤝 贡献

欢迎贡献代码！请遵循以下步骤：

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- [Echo](https://echo.labstack.com/) - 高性能Go Web框架
- [Vue.js](https://vuejs.org/) - 渐进式JavaScript框架
- [GORM](https://gorm.io/) - Go语言ORM库
- [Video.js](https://videojs.com/) - HTML5视频播放器

## 📞 联系方式

如果您有任何问题或建议，请通过以下方式联系：

- 创建 [Issue](https://github.com/your-username/video-course-platform/issues)
- 发送邮件到：your-email@example.com

## ⭐ Star History

如果这个项目对你有帮助，请给它一个 ⭐️！