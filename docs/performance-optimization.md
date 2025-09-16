# 性能优化指南

## 概述

本文档提供了视频课程平台的性能优化策略和最佳实践，涵盖数据库优化、API性能提升、前端优化和系统监控等方面。

## 数据库优化

### 1. 索引优化

#### 必要索引
```sql
-- 用户表
CREATE INDEX CONCURRENTLY idx_users_email ON users(email);
CREATE INDEX CONCURRENTLY idx_users_role ON users(role);
CREATE INDEX CONCURRENTLY idx_users_active ON users(is_active) WHERE is_active = true;

-- 课程表
CREATE INDEX CONCURRENTLY idx_courses_category_status ON courses(category_id, status);
CREATE INDEX CONCURRENTLY idx_courses_rating ON courses(rating DESC);
CREATE INDEX CONCURRENTLY idx_courses_price ON courses(price);

-- 报名表
CREATE INDEX CONCURRENTLY idx_enrollments_user_course ON enrollments(user_id, course_id);
CREATE INDEX CONCURRENTLY idx_enrollments_created_at ON enrollments(created_at);

-- 学习进度表
CREATE INDEX CONCURRENTLY idx_progress_user_lesson ON user_progress(user_id, lesson_id);
CREATE INDEX CONCURRENTLY idx_progress_updated_at ON user_progress(updated_at);
```

#### 复合索引策略
- 将最常用的查询条件放在索引的前面
- 考虑查询的选择性，选择性高的字段放在前面
- 避免创建过多的索引，影响写入性能

### 2. 查询优化

#### 慢查询识别
```sql
-- 启用慢查询日志
SET log_min_duration_statement = 1000; -- 记录超过1秒的查询

-- 查看慢查询统计
SELECT query, calls, total_time, mean_time, rows
FROM pg_stat_statements
WHERE mean_time > 100
ORDER BY mean_time DESC;
```

#### 查询优化技巧
- 使用EXPLAIN ANALYZE分析查询计划
- 避免SELECT *，只查询需要的字段
- 使用适当的JOIN类型
- 合理使用子查询和CTE
- 利用分页减少数据传输

### 3. 连接池优化

```go
// 数据库连接池配置
db.SetMaxOpenConns(100)        // 最大连接数
db.SetMaxIdleConns(10)         // 最大空闲连接数
db.SetConnMaxLifetime(time.Hour) // 连接最大生存时间
```

### 4. 分区表策略

对于大数据量的表，考虑使用分区：

```sql
-- 按时间分区用户活动表
CREATE TABLE user_activities (
    id SERIAL,
    user_id INTEGER,
    action VARCHAR(50),
    created_at TIMESTAMP
) PARTITION BY RANGE (created_at);

-- 创建月度分区
CREATE TABLE user_activities_2024_01 PARTITION OF user_activities
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

## API性能优化

### 1. 缓存策略

#### Redis缓存
```go
// 课程列表缓存
func GetCourseList(page, limit int) ([]Course, error) {
    cacheKey := fmt.Sprintf("courses:page:%d:limit:%d", page, limit)
    
    // 尝试从缓存获取
    if cached, err := redis.Get(cacheKey); err == nil {
        var courses []Course
        json.Unmarshal([]byte(cached), &courses)
        return courses, nil
    }
    
    // 从数据库查询
    courses, err := db.GetCourses(page, limit)
    if err != nil {
        return nil, err
    }
    
    // 缓存结果
    data, _ := json.Marshal(courses)
    redis.Set(cacheKey, data, 5*time.Minute)
    
    return courses, nil
}
```

#### 内存缓存
```go
// 使用sync.Map实现内存缓存
var memCache sync.Map

func GetFromMemCache(key string) (interface{}, bool) {
    return memCache.Load(key)
}

func SetMemCache(key string, value interface{}) {
    memCache.Store(key, value)
}
```

### 2. 响应压缩

```go
// Gzip压缩中间件
func GzipMiddleware() echo.MiddlewareFunc {
    return middleware.GzipWithConfig(middleware.GzipConfig{
        Level: 5, // 压缩级别
        Skipper: func(c echo.Context) bool {
            // 跳过小文件
            return c.Response().Size < 1024
        },
    })
}
```

### 3. 请求限流

```go
// 基于IP的限流
func RateLimitMiddleware() echo.MiddlewareFunc {
    limiter := rate.NewLimiter(rate.Limit(100), 200) // 100 req/s, burst 200
    
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            if !limiter.Allow() {
                return c.JSON(429, map[string]string{
                    "error": "Rate limit exceeded",
                })
            }
            return next(c)
        }
    }
}
```

### 4. 数据库连接优化

```go
// 使用连接池
type DatabasePool struct {
    db *sql.DB
}

func (p *DatabasePool) GetConnection() *sql.DB {
    return p.db
}

// 批量操作
func BatchInsertUsers(users []User) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    stmt, err := tx.Prepare("INSERT INTO users (name, email) VALUES ($1, $2)")
    if err != nil {
        return err
    }
    defer stmt.Close()
    
    for _, user := range users {
        _, err = stmt.Exec(user.Name, user.Email)
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}
```

## 前端性能优化

### 1. 代码分割

```javascript
// 路由级别的代码分割
const CourseList = () => import('./views/CourseList.vue')
const CourseDetail = () => import('./views/CourseDetail.vue')

const routes = [
  { path: '/courses', component: CourseList },
  { path: '/courses/:id', component: CourseDetail }
]
```

### 2. 图片优化

```javascript
// 懒加载图片
const LazyImage = {
  mounted(el, binding) {
    const observer = new IntersectionObserver((entries) => {
      entries.forEach(entry => {
        if (entry.isIntersecting) {
          entry.target.src = binding.value
          observer.unobserve(entry.target)
        }
      })
    })
    observer.observe(el)
  }
}

// 使用WebP格式
function getOptimizedImageUrl(url, width = 800) {
  const supportsWebP = document.createElement('canvas')
    .toDataURL('image/webp').indexOf('webp') > -1
  
  const format = supportsWebP ? 'webp' : 'jpg'
  return `${url}?w=${width}&f=${format}&q=80`
}
```

### 3. 缓存策略

```javascript
// Service Worker缓存
self.addEventListener('fetch', event => {
  if (event.request.url.includes('/api/courses')) {
    event.respondWith(
      caches.open('api-cache').then(cache => {
        return cache.match(event.request).then(response => {
          if (response) {
            // 返回缓存，同时更新缓存
            fetch(event.request).then(fetchResponse => {
              cache.put(event.request, fetchResponse.clone())
            })
            return response
          }
          return fetch(event.request).then(fetchResponse => {
            cache.put(event.request, fetchResponse.clone())
            return fetchResponse
          })
        })
      })
    )
  }
})
```

### 4. 虚拟滚动

```vue
<template>
  <div class="virtual-list" @scroll="handleScroll">
    <div :style="{ height: totalHeight + 'px' }">
      <div 
        v-for="item in visibleItems" 
        :key="item.id"
        :style="{ 
          position: 'absolute',
          top: item.top + 'px',
          height: itemHeight + 'px'
        }"
      >
        {{ item.data }}
      </div>
    </div>
  </div>
</template>

<script>
export default {
  data() {
    return {
      items: [], // 所有数据
      itemHeight: 50,
      containerHeight: 400,
      scrollTop: 0
    }
  },
  computed: {
    visibleItems() {
      const start = Math.floor(this.scrollTop / this.itemHeight)
      const end = start + Math.ceil(this.containerHeight / this.itemHeight)
      
      return this.items.slice(start, end).map((item, index) => ({
        ...item,
        top: (start + index) * this.itemHeight
      }))
    },
    totalHeight() {
      return this.items.length * this.itemHeight
    }
  },
  methods: {
    handleScroll(e) {
      this.scrollTop = e.target.scrollTop
    }
  }
}
</script>
```

## 视频性能优化

### 1. 视频编码优化

```bash
# 使用FFmpeg优化视频
ffmpeg -i input.mp4 \
  -c:v libx264 \
  -preset medium \
  -crf 23 \
  -c:a aac \
  -b:a 128k \
  -movflags +faststart \
  output.mp4

# 生成多码率版本
ffmpeg -i input.mp4 \
  -filter_complex "[0:v]split=3[v1][v2][v3]; [v1]scale=1920:1080[v1out]; [v2]scale=1280:720[v2out]; [v3]scale=854:480[v3out]" \
  -map "[v1out]" -c:v libx264 -b:v 5000k -map 0:a -c:a aac -b:a 192k output_1080p.mp4 \
  -map "[v2out]" -c:v libx264 -b:v 2500k -map 0:a -c:a aac -b:a 128k output_720p.mp4 \
  -map "[v3out]" -c:v libx264 -b:v 1000k -map 0:a -c:a aac -b:a 96k output_480p.mp4
```

### 2. HLS流媒体

```javascript
// HLS.js配置
const hls = new Hls({
  maxBufferLength: 30,        // 最大缓冲长度
  maxMaxBufferLength: 600,    // 最大缓冲长度上限
  maxBufferSize: 60 * 1000 * 1000, // 最大缓冲大小
  maxBufferHole: 0.5,         // 最大缓冲空洞
  lowLatencyMode: true,       // 低延迟模式
  backBufferLength: 90        // 后缓冲长度
})

// 自适应码率
hls.on(Hls.Events.MANIFEST_PARSED, () => {
  const levels = hls.levels
  console.log('Available quality levels:', levels.map(l => l.height))
})
```

### 3. CDN配置

```nginx
# Nginx CDN配置
location ~* \.(mp4|webm|ogg|mp3|wav)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
    add_header Access-Control-Allow-Origin "*";
    
    # 启用范围请求支持
    add_header Accept-Ranges bytes;
    
    # 预加载优化
    location ~* \.mp4$ {
        mp4;
        mp4_buffer_size 1m;
        mp4_max_buffer_size 5m;
    }
}
```

## 系统监控和优化

### 1. 性能指标监控

```go
// 自定义指标收集
var (
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint", "status"},
    )
    
    activeUsers = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "active_users_count",
            Help: "Number of active users",
        },
    )
)

// 中间件记录指标
func MetricsMiddleware() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            start := time.Now()
            
            err := next(c)
            
            duration := time.Since(start).Seconds()
            status := strconv.Itoa(c.Response().Status)
            
            requestDuration.WithLabelValues(
                c.Request().Method,
                c.Path(),
                status,
            ).Observe(duration)
            
            return err
        }
    }
}
```

### 2. 告警配置

```yaml
# Prometheus告警规则
groups:
  - name: performance_alerts
    rules:
      - alert: HighResponseTime
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High response time detected"
          description: "95th percentile response time is {{ $value }}s"
      
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value | humanizePercentage }}"
```

### 3. 自动扩缩容

```yaml
# Kubernetes HPA配置
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: video-course-backend-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: video-course-backend
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## 性能测试

### 1. 负载测试脚本

使用K6进行负载测试：

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 100 },
    { duration: '5m', target: 100 },
    { duration: '2m', target: 200 },
    { duration: '5m', target: 200 },
    { duration: '2m', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<2000'],
    http_req_failed: ['rate<0.05'],
  },
};

export default function () {
  const response = http.get('http://localhost:8080/api/courses');
  check(response, {
    'status is 200': (r) => r.status === 200,
    'response time < 2000ms': (r) => r.timings.duration < 2000,
  });
  sleep(1);
}
```

### 2. 性能基准测试

```bash
# 使用wrk进行基准测试
wrk -t12 -c400 -d30s --script=load-test.lua http://localhost:8080/api/courses

# Apache Bench测试
ab -n 10000 -c 100 http://localhost:8080/api/courses
```

## 优化检查清单

### 数据库优化
- [ ] 创建必要的索引
- [ ] 优化慢查询
- [ ] 配置连接池
- [ ] 启用查询缓存
- [ ] 定期维护统计信息

### API优化
- [ ] 实现响应缓存
- [ ] 启用Gzip压缩
- [ ] 配置请求限流
- [ ] 优化数据库查询
- [ ] 实现分页

### 前端优化
- [ ] 代码分割和懒加载
- [ ] 图片优化和懒加载
- [ ] 启用浏览器缓存
- [ ] 压缩静态资源
- [ ] 使用CDN

### 视频优化
- [ ] 视频编码优化
- [ ] 实现自适应码率
- [ ] 配置CDN分发
- [ ] 启用预加载
- [ ] 实现断点续传

### 监控优化
- [ ] 配置性能监控
- [ ] 设置告警规则
- [ ] 实现日志分析
- [ ] 配置自动扩缩容
- [ ] 定期性能测试

## 性能目标

### 响应时间目标
- API响应时间：95%请求 < 1秒
- 页面加载时间：首屏 < 2秒
- 视频启播时间：< 3秒

### 吞吐量目标
- 并发用户数：1000+
- 请求处理能力：1000 RPS
- 视频并发播放：500+

### 可用性目标
- 系统可用性：99.9%
- 错误率：< 0.1%
- 恢复时间：< 5分钟

通过遵循这些优化策略和最佳实践，可以显著提升视频课程平台的性能和用户体验。