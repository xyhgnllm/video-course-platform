# 课程分类管理 API 文档

## 概述

课程分类管理API提供了对二级分类（课程分类）的完整CRUD操作，支持分层级的内容管理。课程分类属于一级分类（Category）下的二级分类，用于更细粒度的课程组织。

## 数据模型

### CourseCategory 课程分类

```json
{
  "id": 1,
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类",
  "sort_order": 1,
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

## 公开API端点

### 1. 获取课程分类列表

**GET** `/api/course-categories`

获取课程分类列表，支持分页和过滤。

**查询参数:**
- `page` (int, 可选): 页码，默认为1
- `page_size` (int, 可选): 每页大小，默认为10，最大100
- `order_by` (string, 可选): 排序字段，可选值：created_at, updated_at, name, sort_order
- `order` (string, 可选): 排序方向，ASC或DESC
- `status` (string, 可选): 状态过滤，active或inactive
- `category_id` (int, 可选): 按一级分类ID过滤

**响应示例:**
```json
{
  "data": [
    {
      "id": 1,
      "category_id": 1,
      "name": "编程基础",
      "description": "编程基础课程分类",
      "sort_order": 1,
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

### 2. 获取课程分类详情

**GET** `/api/course-categories/{id}`

获取指定课程分类的详细信息。

**路径参数:**
- `id` (int): 课程分类ID

**响应示例:**
```json
{
  "id": 1,
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类",
  "sort_order": 1,
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 3. 获取课程分类及其父分类信息

**GET** `/api/course-categories/{id}/with-category`

获取课程分类详情，包含其所属的一级分类信息。

**响应示例:**
```json
{
  "id": 1,
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类",
  "sort_order": 1,
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z",
  "category": {
    "id": 1,
    "name": "技术",
    "description": "技术相关课程",
    "sort_order": 1,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 4. 获取课程分类及其课程列表

**GET** `/api/course-categories/{id}/with-courses`

获取课程分类详情，包含该分类下的所有课程。

**响应示例:**
```json
{
  "id": 1,
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类",
  "sort_order": 1,
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z",
  "courses": [
    {
      "id": 1,
      "title": "Python入门",
      "description": "Python编程入门课程",
      "instructor": "张老师",
      "course_category_id": 1,
      "cover_image_url": "https://example.com/cover.jpg",
      "tags": ["python", "编程"],
      "is_free": true,
      "min_role": "registered",
      "status": "active",
      "lesson_count": 10,
      "total_duration": 3600,
      "view_count": 100,
      "favorite_count": 20,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### 5. 按一级分类获取课程分类

**GET** `/api/course-categories/category/{category_id}`

获取指定一级分类下的所有课程分类。

**路径参数:**
- `category_id` (int): 一级分类ID

**响应示例:**
```json
[
  {
    "id": 1,
    "category_id": 1,
    "name": "编程基础",
    "description": "编程基础课程分类",
    "sort_order": 1,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  },
  {
    "id": 2,
    "category_id": 1,
    "name": "高级编程",
    "description": "高级编程课程分类",
    "sort_order": 2,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
]
```

### 6. 获取活跃的课程分类

**GET** `/api/course-categories/category/{category_id}/active`

获取指定一级分类下的所有活跃状态的课程分类。

### 7. 搜索课程分类

**GET** `/api/course-categories/search`

根据关键词搜索课程分类。

**查询参数:**
- `query` (string, 必需): 搜索关键词
- `page` (int, 可选): 页码，默认为1
- `page_size` (int, 可选): 每页大小，默认为10
- `order_by` (string, 可选): 排序字段
- `order` (string, 可选): 排序方向
- `category_id` (int, 可选): 限制在指定一级分类下搜索

**响应格式:** 与获取课程分类列表相同的分页响应格式。

### 8. 获取课程分类统计信息

**GET** `/api/course-categories/{id}/stats`

获取课程分类的统计信息，包括课程数量、观看数等。

**响应示例:**
```json
{
  "course_category_id": 1,
  "course_category_name": "编程基础",
  "category_name": "技术",
  "course_count": 5,
  "total_views": 1000,
  "total_students": 50,
  "avg_rating": 4.5,
  "popular_course": "Python入门"
}
```

## 管理员API端点

以下端点需要管理员权限（JWT认证）。

### 1. 创建课程分类

**POST** `/api/admin/course-categories`

创建新的课程分类。

**请求体:**
```json
{
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类",
  "sort_order": 1,
  "status": "active"
}
```

**字段说明:**
- `category_id` (int, 必需): 所属一级分类ID
- `name` (string, 必需): 课程分类名称，1-100字符
- `description` (string, 可选): 描述，最大500字符
- `sort_order` (int, 可选): 排序顺序，默认为0
- `status` (string, 可选): 状态，active或inactive，默认为active

**响应:** 创建的课程分类对象

### 2. 更新课程分类

**PUT** `/api/admin/course-categories/{id}`

更新指定的课程分类。

**请求体:**
```json
{
  "name": "更新后的编程基础",
  "description": "更新后的描述",
  "sort_order": 2,
  "status": "active"
}
```

**注意:** 所有字段都是可选的，只更新提供的字段。

### 3. 删除课程分类

**DELETE** `/api/admin/course-categories/{id}`

删除指定的课程分类。

**注意:** 如果课程分类下还有课程，将无法删除。

### 4. 激活课程分类

**POST** `/api/admin/course-categories/{id}/activate`

激活指定的课程分类。

**响应:**
```json
{
  "message": "Course category activated successfully"
}
```

### 5. 停用课程分类

**POST** `/api/admin/course-categories/{id}/deactivate`

停用指定的课程分类。

**响应:**
```json
{
  "message": "Course category deactivated successfully"
}
```

## 错误响应

所有API端点在出错时都会返回统一格式的错误响应：

```json
{
  "error": "错误类型",
  "message": "详细错误信息"
}
```

**常见错误码:**
- `400 Bad Request`: 请求参数错误
- `401 Unauthorized`: 未认证（管理员端点）
- `403 Forbidden`: 权限不足
- `404 Not Found`: 资源不存在
- `409 Conflict`: 资源冲突（如名称重复）
- `500 Internal Server Error`: 服务器内部错误

## 使用示例

### 创建分层级内容结构

1. 首先创建一级分类：
```bash
POST /api/admin/categories
{
  "name": "技术",
  "description": "技术相关课程"
}
```

2. 然后创建二级课程分类：
```bash
POST /api/admin/course-categories
{
  "category_id": 1,
  "name": "编程基础",
  "description": "编程基础课程分类"
}
```

3. 最后创建课程：
```bash
POST /api/admin/courses
{
  "course_category_id": 1,
  "title": "Python入门",
  "description": "Python编程入门课程"
}
```

### 获取完整的分类层级

```bash
# 获取所有一级分类
GET /api/categories

# 获取指定一级分类下的课程分类
GET /api/course-categories/category/1

# 获取指定课程分类下的课程
GET /api/course-categories/1/with-courses
```

这样就实现了完整的三级内容层级：分类 → 课程分类 → 课程。