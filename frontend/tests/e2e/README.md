# 端到端测试文档

## 概述

本项目使用 Playwright 进行端到端测试，覆盖用户注册、登录、课程观看等完整业务流程，以及移动端适配和权限控制等功能。

## 测试结构

```
frontend/tests/e2e/
├── tests/                 # 测试用例
│   ├── auth.spec.js       # 认证功能测试
│   ├── course.spec.js     # 课程功能测试
│   ├── mobile.spec.js     # 移动端适配测试
│   └── integration.spec.js # 集成测试
├── pages/                 # 页面对象模型
│   ├── LoginPage.js       # 登录页面对象
│   └── CoursePage.js      # 课程页面对象
├── utils/                 # 测试工具
│   └── test-helpers.js    # 测试辅助函数
├── global-setup.js        # 全局设置
├── global-teardown.js     # 全局清理
└── playwright.config.js   # Playwright配置
```

## 安装和设置

### 1. 安装依赖

```bash
cd frontend/tests/e2e
npm install
```

### 2. 安装浏览器

```bash
npx playwright install
```

### 3. 安装系统依赖（Linux）

```bash
npx playwright install-deps
```

## 运行测试

### 基本命令

```bash
# 运行所有测试
npm test

# 运行特定测试文件
npm run test:auth
npm run test:course
npm run test:integration

# 运行移动端测试
npm run test:mobile

# 以有头模式运行（显示浏览器）
npm run test:headed

# 调试模式
npm run test:debug

# 交互式UI模式
npm run test:ui
```

### 高级选项

```bash
# 运行特定浏览器的测试
npx playwright test --project=chromium
npx playwright test --project=firefox
npx playwright test --project=webkit

# 运行特定测试
npx playwright test --grep="用户登录"

# 并行运行
npx playwright test --workers=4

# 生成测试报告
npm run test:report
```

## 测试用例说明

### 认证功能测试 (auth.spec.js)

- ✅ 用户登录成功流程
- ✅ 用户登录失败处理
- ✅ 表单验证测试
- ✅ 密码可见性切换
- ✅ 记住我功能
- ✅ 移动端登录界面
- ✅ 登录性能测试
- ✅ 社交登录测试
- ✅ 无障碍性测试
- ✅ 错误处理测试
- ✅ 登录重定向功能
- ✅ 多标签页登录状态同步
- ✅ 登录会话过期处理

### 课程功能测试 (course.spec.js)

- ✅ 游客浏览课程信息
- ✅ 注册用户报名课程
- ✅ 已报名用户观看课程视频
- ✅ 课程视频播放功能
- ✅ 课程章节切换功能
- ✅ 课程收藏功能
- ✅ 课程分享功能
- ✅ 课程评价功能
- ✅ AI助手功能测试
- ✅ 移动端课程观看体验
- ✅ 课程搜索功能
- ✅ 课程筛选功能
- ✅ VIP用户权限测试
- ✅ 课程视频加载性能测试
- ✅ 网络条件下的视频播放
- ✅ 课程页面性能测试
- ✅ 课程学习进度保存
- ✅ 课程离线下载功能

### 移动端适配测试 (mobile.spec.js)

- ✅ 移动端导航菜单测试
- ✅ 移动端底部导航测试
- ✅ 移动端搜索功能测试
- ✅ 移动端视频播放器测试
- ✅ 移动端表单输入测试
- ✅ 移动端手势操作测试
- ✅ 移动端横屏模式测试
- ✅ 移动端性能测试
- ✅ 移动端触摸友好性测试
- ✅ 移动端字体和间距测试
- ✅ 移动端图片适配测试
- ✅ 移动端无障碍性测试
- ✅ 移动端网络状态处理
- ✅ 移动端与桌面端切换测试
- ✅ 移动端PWA功能测试

### 集成测试 (integration.spec.js)

- ✅ 完整用户学习流程测试
- ✅ 权限控制集成测试
- ✅ API集成测试
- ✅ 数据一致性测试
- ✅ 错误处理集成测试
- ✅ 性能集成测试
- ✅ 多浏览器兼容性测试
- ✅ 安全性集成测试
- ✅ 国际化集成测试

## 页面对象模型

### LoginPage

登录页面的页面对象，提供以下方法：

- `goto()` - 导航到登录页
- `login(email, password)` - 执行登录操作
- `checkPageElements()` - 检查页面元素
- `checkFormValidation()` - 检查表单验证
- `testPasswordVisibility()` - 测试密码可见性切换
- `checkMobileLayout()` - 检查移动端布局

### CoursePage

课程页面的页面对象，提供以下方法：

- `goto(courseId)` - 导航到课程页面
- `checkCourseInfo()` - 检查课程信息显示
- `enrollCourse()` - 报名课程
- `playVideo()` - 播放视频
- `testVideoControls()` - 测试视频控制功能
- `testAIAssistant(question)` - 测试AI助手功能
- `testMobileLayout()` - 测试移动端布局

## 测试工具函数

### 常用工具

- `waitAndClick(page, selector)` - 等待元素可见并点击
- `waitAndFill(page, selector, value)` - 等待元素可见并填写
- `waitForPageLoad(page)` - 等待页面加载完成
- `waitForApiResponse(page, urlPattern)` - 等待API响应
- `setMobileViewport(page)` - 设置移动端视口
- `takeScreenshot(page, name)` - 截图并保存
- `checkConsoleErrors(page)` - 检查控制台错误

### 测试数据管理

- `createTestUser(page, userData)` - 创建测试用户
- `createTestCourse(page, courseData)` - 创建测试课程
- `cleanupTestData(page, dataType, id)` - 清理测试数据

### 性能测试

- `measurePagePerformance(page, url)` - 测量页面性能
- `setNetworkConditions(page, condition)` - 设置网络条件

## 配置说明

### playwright.config.js

主要配置项：

- `testDir` - 测试目录
- `fullyParallel` - 并行运行测试
- `retries` - 重试次数
- `use.baseURL` - 基础URL
- `use.trace` - 跟踪配置
- `use.screenshot` - 截图配置
- `use.video` - 视频录制配置
- `projects` - 浏览器项目配置
- `webServer` - 本地开发服务器配置

### 环境变量

- `BASE_URL` - 前端应用URL（默认：http://localhost:5173）
- `API_URL` - 后端API URL（默认：http://localhost:8080）
- `CI` - CI环境标识

## CI/CD集成

### GitHub Actions

项目配置了完整的CI/CD流程：

1. **环境准备**
   - 设置Go和Node.js环境
   - 启动PostgreSQL和Redis服务
   - 安装依赖和Playwright浏览器

2. **应用启动**
   - 构建前端应用
   - 运行数据库迁移
   - 启动后端和前端服务器

3. **测试执行**
   - 多浏览器并行测试
   - 移动端专项测试
   - 性能和安全扫描

4. **结果报告**
   - 上传测试报告和视频
   - PR评论测试结果
   - Lighthouse性能报告

### 本地CI模拟

```bash
# 启动所有服务
docker-compose up -d

# 运行完整测试套件
npm run test:ci

# 生成测试报告
npm run test:report
```

## 最佳实践

### 1. 测试编写

- 使用页面对象模型封装页面操作
- 每个测试保持独立，不依赖其他测试
- 使用有意义的测试名称和描述
- 添加适当的等待和断言
- 清理测试数据

### 2. 选择器策略

优先级顺序：
1. `data-testid` 属性
2. 语义化选择器（role, label等）
3. CSS类名（稳定的）
4. 文本内容
5. CSS选择器（最后选择）

### 3. 错误处理

- 使用try-catch处理可能的错误
- 提供有意义的错误信息
- 在失败时截图和录制视频
- 记录详细的调试信息

### 4. 性能优化

- 合理使用并行执行
- 避免不必要的等待
- 复用浏览器上下文
- 优化测试数据准备

## 故障排除

### 常见问题

1. **测试超时**
   - 检查网络连接
   - 增加超时时间
   - 检查应用是否正常启动

2. **元素找不到**
   - 检查选择器是否正确
   - 确认页面是否完全加载
   - 检查元素是否在视口内

3. **测试不稳定**
   - 添加适当的等待
   - 检查异步操作
   - 使用更稳定的选择器

4. **浏览器启动失败**
   - 重新安装浏览器：`npx playwright install`
   - 检查系统依赖：`npx playwright install-deps`
   - 检查权限和防火墙设置

### 调试技巧

```bash
# 调试特定测试
npx playwright test --debug --grep="用户登录"

# 生成跟踪文件
npx playwright test --trace=on

# 查看跟踪
npx playwright show-trace trace.zip

# 暂停测试
await page.pause();
```

## 贡献指南

1. 添加新测试时，请遵循现有的命名约定
2. 更新页面对象模型以反映UI变化
3. 添加适当的文档和注释
4. 确保测试在所有浏览器上通过
5. 提交前运行完整测试套件

## 联系方式

如有问题或建议，请联系测试团队或提交Issue。