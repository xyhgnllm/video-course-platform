# 视频课程平台管理系统

基于 Vue 3 + Element Plus 的后台管理系统。

## 功能特性

- 🎯 现代化的管理界面设计
- 📊 数据可视化仪表盘
- 👥 用户管理（用户、分组、标签）
- 📚 内容管理（分类、课程、课时）
- 🔐 权限管理系统
- 📋 系统日志和设置
- 📱 响应式设计，支持移动端

## 技术栈

- **框架**: Vue 3 + Composition API
- **UI库**: Element Plus
- **路由**: Vue Router 4
- **状态管理**: Pinia
- **图表**: ECharts + Vue-ECharts
- **构建工具**: Vite
- **HTTP客户端**: Axios
- **样式**: CSS3 + Element Plus主题

## 开发环境要求

- Node.js >= 16.0.0
- npm >= 7.0.0

## 快速开始

### 安装依赖

\`\`\`bash
npm install
\`\`\`

### 启动开发服务器

\`\`\`bash
npm run dev
\`\`\`

访问 http://localhost:3001

### 构建生产版本

\`\`\`bash
npm run build
\`\`\`

### 预览生产版本

\`\`\`bash
npm run preview
\`\`\`

## 项目结构

\`\`\`
admin/
├── public/                 # 静态资源
├── src/
│   ├── api/               # API接口
│   ├── components/        # 公共组件
│   ├── layout/           # 布局组件
│   ├── router/           # 路由配置
│   ├── stores/           # 状态管理
│   ├── styles/           # 全局样式
│   ├── utils/            # 工具函数
│   ├── views/            # 页面组件
│   ├── App.vue           # 根组件
│   └── main.js           # 入口文件
├── .env                  # 环境变量
├── index.html            # HTML模板
├── package.json          # 项目配置
└── vite.config.js        # Vite配置
\`\`\`

## 页面结构

- **仪表盘** - 系统概览和统计数据
- **用户管理**
  - 用户列表 - 用户的增删改查
  - 用户分组 - 用户分组管理
  - 用户标签 - 用户标签管理
- **内容管理**
  - 分类管理 - 课程分类管理
  - 课程管理 - 课程的增删改查
  - 课时管理 - 课时的增删改查
- **权限管理**
  - 权限配置 - 权限规则配置
- **系统管理**
  - 系统日志 - 操作日志查看
  - 系统设置 - 系统参数配置

## 开发规范

### 代码风格

- 使用 ESLint + Prettier 进行代码格式化
- 组件名使用 PascalCase
- 文件名使用 kebab-case
- 变量名使用 camelCase

### 组件开发

- 优先使用 Composition API
- 合理使用 Vue 3 的新特性
- 组件要有清晰的 props 定义
- 重要的业务逻辑要有注释

### API 调用

- 统一使用 axios 进行 HTTP 请求
- API 接口按模块分类
- 错误处理要统一和友好
- 请求和响应要有 loading 状态

## 部署说明

### 开发环境

确保后端 API 服务运行在 http://localhost:8080

### 生产环境

1. 修改 `.env` 文件中的 API 地址
2. 运行 `npm run build` 构建项目
3. 将 `dist` 目录部署到 Web 服务器

## 贡献指南

1. Fork 项目
2. 创建功能分支
3. 提交代码
4. 创建 Pull Request

## 许可证

MIT License