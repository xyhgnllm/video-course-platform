# 视频课程平台设计文档

## 概述

基于需求文档，设计一个支持多用户角色的视频课程学习平台。系统采用前后端分离架构，支持小规模用户（日活<10人，月活<100人）的高质量学习体验。

## 系统架构

### 整体架构图

```
┌─────────────────┐    ┌─────────────────┐
│   前端用户界面   │    │   后台管理界面   │
│   Vue 3 + Vite  │    │ Vue 3 + Element │
└─────────────────┘    └─────────────────┘
         │                       │
         └───────────┬───────────┘
                     │
         ┌─────────────────┐
         │   API Gateway   │
         │  Go + Echo 框架  │
         └─────────────────┘
                     │
    ┌────────────────┼────────────────┐
    │                │                │
┌─────────┐  ┌─────────────┐  ┌─────────────┐
│ 数据库   │  │  对象存储    │  │  外部服务    │
│PostgreSQL│  │ OSS + CDN  │  │ OpenRouter  │
└─────────┘  └─────────────┘  └─────────────┘
```

### 技术栈详细说明

**前端技术栈:**
- Vue 3 + Composition API
- Vite 构建工具
- Video.js 视频播放器
- Pinia 状态管理
- Vue Router 路由管理
- Axios HTTP 客户端
- Tailwind CSS 或其他 UI 框架

**后端技术栈:**
- Go 1.21+
- Echo v4 Web 框架
- GORM ORM 框架
- JWT 身份验证
- Redis 缓存（可选）
- PostgreSQL 数据库

**基础设施:**
- Docker + Docker Compose
- 对象存储（阿里云 OSS/腾讯云 COS）
- CDN 加速服务
- HLS 视频流处理

## 数据模型设计

### 核心实体关系图

```mermaid
erDiagram
    User ||--o{ UserGroup : belongs_to
    User ||--o{ UserTag : has
    User ||--o{ Favorite : creates
    User ||--o{ Comment : writes
    User ||--o{ LearningProgress : tracks
    User ||--o{ StudyPlan : manages
    
    Category ||--o{ CourseCategory : contains
    CourseCategory ||--o{ Course : contains
    Course ||--o{ Lesson : contains
    Course ||--o{ Favorite : receives
    Course ||--o{ Comment : receives
    Course ||--o{ StudyPlan : includes
    
    Lesson ||--o{ LearningProgress : tracks
    
    Course ||--o{ CoursePermission : has
    Category ||--o{ CategoryPermission : has
    
    UserGroup ||--o{ GroupPermission : has
    UserTag ||--o{ TagPermission : has
```

### 数据表结构

#### 用户相关表

```sql
-- 用户表
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    phone VARCHAR(20) UNIQUE NOT NULL,
    rabbit_code VARCHAR(50) UNIQUE NOT NULL,
    username VARCHAR(100),
    avatar_url VARCHAR(500),
    role VARCHAR(20) DEFAULT 'registered', -- guest, registered, vip, private_tutor
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户组表
CREATE TABLE user_groups (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    default_permissions JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户组关联表
CREATE TABLE user_group_relations (
    user_id BIGINT REFERENCES users(id),
    group_id BIGINT REFERENCES user_groups(id),
    PRIMARY KEY (user_id, group_id)
);

-- 用户标签表
CREATE TABLE user_tags (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    description TEXT,
    color VARCHAR(10)
);

-- 用户标签关联表
CREATE TABLE user_tag_relations (
    user_id BIGINT REFERENCES users(id),
    tag_id BIGINT REFERENCES user_tags(id),
    PRIMARY KEY (user_id, tag_id)
);
```

#### 内容相关表

```sql
-- 分类表
CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    sort_order INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 课程分类表
CREATE TABLE course_categories (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT REFERENCES categories(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    sort_order INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 课程表
CREATE TABLE courses (
    id BIGSERIAL PRIMARY KEY,
    course_category_id BIGINT REFERENCES course_categories(id),
    title VARCHAR(200) NOT NULL,
    description TEXT,
    instructor VARCHAR(100),
    cover_url VARCHAR(500),
    tags TEXT[], -- PostgreSQL 数组类型
    total_duration INTEGER DEFAULT 0, -- 总时长（秒）
    lesson_count INTEGER DEFAULT 0,
    is_free BOOLEAN DEFAULT false,
    min_role VARCHAR(20) DEFAULT 'registered', -- 最低权限要求
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 课时表
CREATE TABLE lessons (
    id BIGSERIAL PRIMARY KEY,
    course_id BIGINT REFERENCES courses(id),
    title VARCHAR(200) NOT NULL,
    video_url VARCHAR(500),
    duration INTEGER DEFAULT 0, -- 时长（秒）
    sort_order INTEGER DEFAULT 0,
    materials JSONB, -- 课件资源
    preview_duration INTEGER DEFAULT 0, -- 试看时长（秒）
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### 权限控制表

```sql
-- 课程权限表
CREATE TABLE course_permissions (
    id BIGSERIAL PRIMARY KEY,
    course_id BIGINT REFERENCES courses(id),
    permission_type VARCHAR(50), -- role, group, tag, time_limited
    permission_value VARCHAR(100), -- 对应的值
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 分类权限表
CREATE TABLE category_permissions (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT REFERENCES categories(id),
    permission_type VARCHAR(50),
    permission_value VARCHAR(100),
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### 用户行为表

```sql
-- 收藏表
CREATE TABLE favorites (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    course_id BIGINT REFERENCES courses(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, course_id)
);

-- 学习计划表
CREATE TABLE study_plans (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    course_id BIGINT REFERENCES courses(id),
    status VARCHAR(20) DEFAULT 'planned', -- planned, in_progress, completed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, course_id)
);

-- 学习进度表
CREATE TABLE learning_progress (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    lesson_id BIGINT REFERENCES lessons(id),
    course_id BIGINT REFERENCES courses(id),
    progress_seconds INTEGER DEFAULT 0,
    is_completed BOOLEAN DEFAULT false,
    last_watched_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, lesson_id)
);

-- 评论表
CREATE TABLE comments (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    course_id BIGINT REFERENCES courses(id),
    content TEXT NOT NULL,
    parent_id BIGINT REFERENCES comments(id), -- 支持回复
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 站内消息表
CREATE TABLE notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    title VARCHAR(200) NOT NULL,
    content TEXT,
    type VARCHAR(50), -- permission_change, system_notice
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 组件架构设计

### 后端服务架构

```
cmd/
├── server/
│   └── main.go                 # 应用入口
├── admin/
│   └── main.go                 # 后台管理入口
internal/
├── config/                     # 配置管理
├── handler/                    # HTTP 处理器
│   ├── auth/                   # 认证相关
│   ├── course/                 # 课程相关
│   ├── user/                   # 用户相关
│   └── admin/                  # 后台管理
├── service/                    # 业务逻辑层
├── repository/                 # 数据访问层
├── middleware/                 # 中间件
├── model/                      # 数据模型
└── pkg/                        # 工具包
    ├── auth/                   # JWT 认证
    ├── permission/             # 权限控制
    ├── video/                  # 视频处理
    └── notification/           # 通知服务
```

### 前端组件架构

```
src/
├── components/                 # 通用组件
│   ├── VideoPlayer/           # 视频播放器
│   ├── AIAssistant/           # AI 助手
│   ├── CourseCard/            # 课程卡片
│   └── PermissionGuard/       # 权限守卫
├── views/                     # 页面组件
│   ├── Home/                  # 首页
│   ├── Category/              # 分类页
│   ├── Course/                # 课程相关
│   ├── User/                  # 用户中心
│   └── Auth/                  # 认证页面
├── stores/                    # Pinia 状态管理
├── router/                    # 路由配置
├── api/                       # API 接口
├── utils/                     # 工具函数
└── composables/               # 组合式函数
```

## 核心功能设计

### 1. 权限控制系统

#### 权限检查流程

```mermaid
flowchart TD
    A[用户访问内容] --> B{检查用户角色}
    B --> C{检查课程权限配置}
    C --> D{检查时间限制}
    D --> E{检查用户标签}
    E --> F{检查用户组权限}
    F --> G{权限合并计算}
    G --> H{允许访问?}
    H -->|是| I[返回内容]
    H -->|否| J[返回权限不足]
```

#### 权限计算算法

```go
type PermissionChecker struct {
    userRepo       repository.UserRepository
    permissionRepo repository.PermissionRepository
}

func (p *PermissionChecker) CheckCourseAccess(userID, courseID int64) (bool, error) {
    // 1. 获取用户信息
    user, err := p.userRepo.GetByID(userID)
    if err != nil {
        return false, err
    }
    
    // 2. 获取课程权限配置
    permissions, err := p.permissionRepo.GetCoursePermissions(courseID)
    if err != nil {
        return false, err
    }
    
    // 3. 权限检查优先级：课程级别 > 分类级别 > 用户角色
    for _, perm := range permissions {
        if p.checkPermission(user, perm) {
            return true, nil
        }
    }
    
    return false, nil
}
```

### 2. 视频播放系统

#### HLS 视频处理流程

```mermaid
sequenceDiagram
    participant U as 用户
    participant F as 前端
    participant B as 后端
    participant S as 存储服务
    participant C as CDN
    
    U->>F: 点击播放视频
    F->>B: 请求视频播放权限
    B->>B: 权限验证
    B->>F: 返回播放 Token
    F->>C: 请求 HLS 播放列表
    C->>S: 获取视频分片
    S->>C: 返回视频分片
    C->>F: 返回 HLS 流
    F->>U: 开始播放视频
```

#### Video.js 播放器配置

```javascript
// VideoPlayer.vue
import videojs from 'video.js'
import 'video.js/dist/video-js.css'

export default {
  name: 'VideoPlayer',
  props: {
    src: String,
    poster: String,
    previewDuration: Number, // 试看时长
    userRole: String
  },
  mounted() {
    this.initPlayer()
  },
  methods: {
    initPlayer() {
      this.player = videojs(this.$refs.videoPlayer, {
        controls: true,
        fluid: true,
        responsive: true,
        playbackRates: [0.5, 1, 1.25, 1.5, 2],
        plugins: {
          // 权限控制插件
          permissionControl: {
            previewDuration: this.previewDuration,
            userRole: this.userRole
          }
        }
      })
      
      // 监听播放进度
      this.player.on('timeupdate', this.handleTimeUpdate)
    },
    
    handleTimeUpdate() {
      const currentTime = this.player.currentTime()
      
      // 试看限制
      if (this.userRole === 'guest' && currentTime >= this.previewDuration) {
        this.player.pause()
        this.showUpgradeModal()
      }
      
      // 记录学习进度
      this.updateProgress(currentTime)
    }
  }
}
```

### 3. AI 助手集成

#### OpenRouter API 集成

```go
type AIAssistant struct {
    apiKey string
    client *http.Client
}

func (ai *AIAssistant) GetResponse(question string, context string) (*AIResponse, error) {
    payload := map[string]interface{}{
        "model": "anthropic/claude-3-haiku",
        "messages": []map[string]string{
            {
                "role": "system",
                "content": "你是一个专业的课程学习助手，请基于课程内容回答用户问题。",
            },
            {
                "role": "user", 
                "content": fmt.Sprintf("课程内容：%s\n\n用户问题：%s", context, question),
            },
        },
    }
    
    // 调用 OpenRouter API
    resp, err := ai.callAPI(payload)
    if err != nil {
        return nil, err
    }
    
    return &AIResponse{
        Content: resp.Choices[0].Message.Content,
        Model:   resp.Model,
    }, nil
}
```

#### 前端 AI 助手组件

```vue
<!-- AIAssistant.vue -->
<template>
  <div class="ai-assistant" :class="{ 'expanded': isExpanded }">
    <div class="ai-header" @click="toggleExpand">
      <span>AI 学习助手</span>
      <button class="toggle-btn">{{ isExpanded ? '收起' : '展开' }}</button>
    </div>
    
    <div v-if="isExpanded" class="ai-content">
      <div class="messages" ref="messagesContainer">
        <div 
          v-for="message in messages" 
          :key="message.id"
          :class="['message', message.role]"
        >
          {{ message.content }}
        </div>
      </div>
      
      <div class="input-area">
        <input 
          v-model="currentQuestion"
          @keyup.enter="sendQuestion"
          placeholder="请输入您的问题..."
        />
        <button @click="sendQuestion" :disabled="loading">
          {{ loading ? '思考中...' : '发送' }}
        </button>
      </div>
    </div>
  </div>
</template>
```

## 错误处理策略

### 统一错误处理

```go
type APIError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func ErrorHandler() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            err := next(c)
            if err != nil {
                var apiErr *APIError
                
                switch e := err.(type) {
                case *echo.HTTPError:
                    apiErr = &APIError{
                        Code:    e.Code,
                        Message: fmt.Sprintf("%v", e.Message),
                    }
                case *ValidationError:
                    apiErr = &APIError{
                        Code:    400,
                        Message: "参数验证失败",
                        Details: e.Error(),
                    }
                case *PermissionError:
                    apiErr = &APIError{
                        Code:    403,
                        Message: "权限不足",
                        Details: e.Error(),
                    }
                default:
                    apiErr = &APIError{
                        Code:    500,
                        Message: "服务器内部错误",
                    }
                }
                
                return c.JSON(apiErr.Code, apiErr)
            }
            return nil
        }
    }
}
```

## 测试策略

### 单元测试

```go
func TestPermissionChecker_CheckCourseAccess(t *testing.T) {
    tests := []struct {
        name     string
        userRole string
        courseMinRole string
        expected bool
    }{
        {"VIP访问普通课程", "vip", "registered", true},
        {"游客访问VIP课程", "guest", "vip", false},
        {"私教访问所有课程", "private_tutor", "vip", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 测试逻辑
        })
    }
}
```

### 集成测试

```go
func TestCourseAPI_Integration(t *testing.T) {
    // 设置测试数据库
    db := setupTestDB()
    defer db.Close()
    
    // 创建测试服务器
    e := echo.New()
    setupRoutes(e, db)
    
    // 测试课程列表接口
    req := httptest.NewRequest(http.MethodGet, "/api/courses", nil)
    rec := httptest.NewRecorder()
    e.ServeHTTP(rec, req)
    
    assert.Equal(t, http.StatusOK, rec.Code)
}
```

这个设计文档涵盖了系统架构、数据模型、核心功能实现和测试策略。接下来我需要你确认这个设计是否符合你的期望。