# 故障排除指南

## 常见问题和解决方案

### 开发环境问题

#### 1. Docker 相关问题

**问题**: Docker 容器启动失败
```
Error: Docker is not running
```

**解决方案**:
- Windows: 启动 Docker Desktop
- Linux: `sudo systemctl start docker`
- 检查 Docker 版本: `docker --version`

**问题**: 端口被占用
```
Error: Port 8080 is already in use
```

**解决方案**:
```cmd
# Windows - 查找占用端口的进程
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# Linux - 查找并终止进程
lsof -ti:8080 | xargs kill -9
```

#### 2. 数据库连接问题

**问题**: 无法连接到数据库
```
Error: failed to connect to database
```

**解决方案**:
1. 检查数据库容器是否运行: `docker-compose ps`
2. 检查数据库日志: `docker-compose logs postgres`
3. 验证环境变量配置
4. 等待数据库完全启动（通常需要10-30秒）

**问题**: 数据库迁移失败
```
Error: relation "users" does not exist
```

**解决方案**:
```cmd
# 手动运行迁移
docker-compose exec postgres psql -U postgres -d video_course_platform -f /docker-entrypoint-initdb.d/migrate.sql

# 或者重新创建数据库
docker-compose down -v
docker-compose up postgres -d
```

#### 3. Go 后端问题

**问题**: Go 模块下载失败
```
Error: go mod download failed
```

**解决方案**:
```cmd
# 清理模块缓存
go clean -modcache
go mod tidy

# 设置代理（中国用户）
go env -w GOPROXY=https://goproxy.cn,direct
```

**问题**: 编译错误
```
Error: undefined: echo
```

**解决方案**:
```cmd
# 确保所有依赖已安装
go mod tidy
go mod download

# 检查 Go 版本
go version  # 需要 1.21+
```

#### 4. 前端问题

**问题**: npm 安装失败
```
Error: npm install failed
```

**解决方案**:
```cmd
# 清理缓存
npm cache clean --force
rm -rf node_modules package-lock.json
npm install

# 使用国内镜像（中国用户）
npm config set registry https://registry.npmmirror.com
```

**问题**: Vite 开发服务器无法访问
```
Error: This site can't be reached
```

**解决方案**:
1. 检查端口是否正确（默认3000）
2. 确保 Vite 配置中设置了 `host: '0.0.0.0'`
3. 检查防火墙设置
4. 在 Docker 中确保端口映射正确

### 生产环境问题

#### 1. 性能问题

**问题**: 应用响应缓慢

**解决方案**:
1. 检查容器资源使用: `docker stats`
2. 优化数据库查询
3. 启用 Nginx 缓存
4. 增加容器内存限制

#### 2. 安全问题

**问题**: JWT 令牌泄露

**解决方案**:
1. 立即更改 JWT_SECRET
2. 重启所有服务
3. 通知用户重新登录
4. 检查访问日志

#### 3. 数据库问题

**问题**: 数据库连接池耗尽
```
Error: too many connections
```

**解决方案**:
1. 增加 PostgreSQL 最大连接数
2. 优化应用连接池配置
3. 检查是否有连接泄露

### 调试技巧

#### 1. 查看日志

```cmd
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f postgres

# 生产环境
docker-compose -f docker-compose.prod.yml logs -f
```

#### 2. 进入容器调试

```cmd
# 进入后端容器
docker-compose exec backend sh

# 进入数据库容器
docker-compose exec postgres psql -U postgres -d video_course_platform

# 进入前端容器
docker-compose exec frontend sh
```

#### 3. 健康检查

```cmd
# 运行健康检查脚本
.\scripts\health-check.ps1

# 手动检查各服务
curl http://localhost:8080/api/health
curl http://localhost:3000
```

#### 4. 网络调试

```cmd
# 检查容器网络
docker network ls
docker network inspect video-course-platform_video-course-network

# 测试容器间连接
docker-compose exec backend ping postgres
docker-compose exec frontend ping backend
```

### 常用命令

#### 开发环境
```cmd
# 启动开发环境
docker-compose up --build

# 重启特定服务
docker-compose restart backend

# 查看容器状态
docker-compose ps

# 清理环境
docker-compose down -v
docker system prune -f
```

#### 生产环境
```cmd
# 部署
.\scripts\deploy.ps1

# 更新应用（不重建）
.\scripts\deploy.ps1 -SkipBuild

# 仅重启服务
docker-compose -f docker-compose.prod.yml restart

# 备份数据库
docker-compose -f docker-compose.prod.yml exec postgres pg_dump -U postgres video_course_platform > backup.sql
```

### 获取帮助

如果以上解决方案都无法解决问题，请：

1. 收集错误日志
2. 记录重现步骤
3. 检查系统环境信息
4. 提交 Issue 或联系技术支持

### 系统要求

#### 最低要求
- CPU: 2核
- 内存: 4GB
- 磁盘: 10GB
- Docker: 20.10+
- Docker Compose: 2.0+

#### 推荐配置
- CPU: 4核+
- 内存: 8GB+
- 磁盘: 50GB+ SSD
- 网络: 100Mbps+