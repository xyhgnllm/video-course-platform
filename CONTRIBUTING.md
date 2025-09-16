# 🤝 贡献指南

感谢您对视频课程平台项目的关注！我们欢迎所有形式的贡献。

## 📋 贡献方式

### 🐛 报告Bug
- 使用 [Issue模板](https://github.com/your-username/video-course-platform/issues/new) 报告bug
- 提供详细的复现步骤
- 包含错误信息和日志
- 说明您的环境信息（操作系统、Go版本、Node.js版本等）

### 💡 功能建议
- 使用 [Feature Request模板](https://github.com/your-username/video-course-platform/issues/new) 提出建议
- 详细描述功能需求和使用场景
- 如果可能，提供设计草图或原型

### 🔧 代码贡献

#### 开发环境设置
1. Fork 本仓库
2. 克隆您的fork到本地
```bash
git clone https://github.com/your-username/video-course-platform.git
cd video-course-platform
```

3. 安装依赖
```bash
# 后端依赖
go mod download

# 前端依赖
cd frontend
npm install
```

4. 设置环境变量
```bash
cp .env.example .env
# 编辑 .env 文件，配置数据库等信息
```

#### 开发流程
1. 创建功能分支
```bash
git checkout -b feature/your-feature-name
```

2. 进行开发
- 遵循现有的代码风格
- 添加必要的测试
- 更新相关文档

3. 运行测试
```bash
# 后端测试
go test ./...

# 前端测试
cd frontend
npm run lint
```

4. 提交代码
```bash
git add .
git commit -m "feat: add your feature description"
```

5. 推送到您的fork
```bash
git push origin feature/your-feature-name
```

6. 创建Pull Request
- 使用清晰的标题和描述
- 关联相关的Issue
- 确保所有检查都通过

## 📝 代码规范

### Go代码规范
- 使用 `go fmt` 格式化代码
- 使用 `go vet` 检查代码
- 遵循 [Effective Go](https://golang.org/doc/effective_go.html) 指南
- 为公共函数和结构体添加注释
- 使用有意义的变量和函数名

### Vue.js代码规范
- 使用 ESLint 检查代码
- 遵循 [Vue.js风格指南](https://vuejs.org/style-guide/)
- 使用组合式API（Composition API）
- 组件名使用PascalCase

### 提交信息规范
使用 [Conventional Commits](https://www.conventionalcommits.org/) 格式：

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

类型包括：
- `feat`: 新功能
- `fix`: 修复bug
- `docs`: 文档更新
- `style`: 代码格式化
- `refactor`: 代码重构
- `test`: 添加测试
- `chore`: 构建过程或辅助工具的变动

示例：
```
feat(auth): add JWT token refresh functionality

Add automatic token refresh when token is about to expire.
This improves user experience by avoiding unexpected logouts.

Closes #123
```

## 🧪 测试指南

### 后端测试
- 为新功能添加单元测试
- 使用表驱动测试模式
- 测试覆盖率应保持在80%以上
- 使用mock进行依赖隔离

### 前端测试
- 为组件添加单元测试
- 测试用户交互和边界情况
- 使用Vue Test Utils进行组件测试

## 📚 文档贡献

### API文档
- 使用OpenAPI/Swagger格式
- 包含请求/响应示例
- 说明错误码和处理方式

### 用户文档
- 使用清晰的语言
- 包含截图和示例
- 保持文档与代码同步

## 🔍 代码审查

### 审查清单
- [ ] 代码符合项目规范
- [ ] 包含适当的测试
- [ ] 文档已更新
- [ ] 没有破坏现有功能
- [ ] 性能影响可接受
- [ ] 安全性考虑充分

### 审查流程
1. 自动化检查通过
2. 至少一个维护者审查
3. 解决所有审查意见
4. 合并到主分支

## 🚀 发布流程

### 版本号规范
使用 [语义化版本](https://semver.org/)：
- `MAJOR.MINOR.PATCH`
- 主版本号：不兼容的API修改
- 次版本号：向下兼容的功能性新增
- 修订号：向下兼容的问题修正

### 发布步骤
1. 更新版本号
2. 更新CHANGELOG.md
3. 创建发布标签
4. 构建和发布Docker镜像
5. 部署到生产环境

## 🎯 项目路线图

查看 [项目看板](https://github.com/your-username/video-course-platform/projects) 了解：
- 当前开发重点
- 计划中的功能
- 已知问题和改进点

## 💬 社区

- [Discussions](https://github.com/your-username/video-course-platform/discussions) - 讨论和问答
- [Issues](https://github.com/your-username/video-course-platform/issues) - Bug报告和功能请求

## 📞 联系方式

如果您有任何问题，可以通过以下方式联系我们：
- 创建Issue
- 发送邮件到：maintainer@example.com

感谢您的贡献！🎉