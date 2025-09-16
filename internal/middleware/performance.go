package middleware

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

// PerformanceConfig 性能中间件配�?
type PerformanceConfig struct {
	// 缓存配置
	CacheEnabled bool
	CacheTTL     time.Duration
	CacheMaxSize int

	// 压缩配置
	CompressionEnabled bool
	CompressionLevel   int
	CompressionMinSize int

	// 限流配置
	RateLimitEnabled bool
	RateLimit        rate.Limit
	RateBurst        int

	// 超时配置
	RequestTimeout time.Duration

	// 监控配置
	MetricsEnabled bool
}

// DefaultPerformanceConfig 默认配置
var DefaultPerformanceConfig = PerformanceConfig{
	CacheEnabled:       true,
	CacheTTL:           5 * time.Minute,
	CacheMaxSize:       1000,
	CompressionEnabled: true,
	CompressionLevel:   gzip.DefaultCompression,
	CompressionMinSize: 1024,
	RateLimitEnabled:   true,
	RateLimit:          rate.Limit(100), // 100 requests per second
	RateBurst:          200,
	RequestTimeout:     30 * time.Second,
	MetricsEnabled:     true,
}

// CacheItem 缓存�?
type CacheItem struct {
	Data      []byte
	Headers   map[string]string
	ExpiresAt time.Time
	HitCount  int64
}

// MemoryCache 内存缓存
type MemoryCache struct {
	items   map[string]*CacheItem
	mutex   sync.RWMutex
	maxSize int
}

// NewMemoryCache 创建内存缓存
func NewMemoryCache(maxSize int) *MemoryCache {
	cache := &MemoryCache{
		items:   make(map[string]*CacheItem),
		maxSize: maxSize,
	}

	// 启动清理协程
	go cache.cleanup()

	return cache
}

// Get 获取缓存
func (c *MemoryCache) Get(key string) (*CacheItem, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.items[key]
	if !exists || time.Now().After(item.ExpiresAt) {
		return nil, false
	}

	item.HitCount++
	return item, true
}

// Set 设置缓存
func (c *MemoryCache) Set(key string, data []byte, headers map[string]string, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// 如果缓存已满，删除最旧的�?
	if len(c.items) >= c.maxSize {
		c.evictOldest()
	}

	c.items[key] = &CacheItem{
		Data:      data,
		Headers:   headers,
		ExpiresAt: time.Now().Add(ttl),
		HitCount:  0,
	}
}

// Delete 删除缓存
func (c *MemoryCache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.items, key)
}

// evictOldest 删除最旧的缓存�?
func (c *MemoryCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for key, item := range c.items {
		if oldestKey == "" || item.ExpiresAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = item.ExpiresAt
		}
	}

	if oldestKey != "" {
		delete(c.items, oldestKey)
	}
}

// cleanup 清理过期缓存
func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mutex.Lock()
		now := time.Now()

		for key, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, key)
			}
		}

		c.mutex.Unlock()
	}
}

// Stats 获取缓存统计
func (c *MemoryCache) Stats() map[string]interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	totalHits := int64(0)
	for _, item := range c.items {
		totalHits += item.HitCount
	}

	return map[string]interface{}{
		"size":       len(c.items),
		"max_size":   c.maxSize,
		"total_hits": totalHits,
	}
}

// RateLimiter 限流�?
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mutex    sync.RWMutex
	limit    rate.Limit
	burst    int
}

// NewRateLimiter 创建限流�?
func NewRateLimiter(limit rate.Limit, burst int) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		limit:    limit,
		burst:    burst,
	}
}

// Allow 检查是否允许请�?
func (r *RateLimiter) Allow(key string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	limiter, exists := r.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(r.limit, r.burst)
		r.limiters[key] = limiter
	}

	return limiter.Allow()
}

// PerformanceMetrics 性能指标
type PerformanceMetrics struct {
	RequestCount  int64
	ResponseTime  time.Duration
	CacheHitRate  float64
	ErrorRate     float64
	ThroughputRPS float64
	mutex         sync.RWMutex
	startTime     time.Time
}

// NewPerformanceMetrics 创建性能指标
func NewPerformanceMetrics() *PerformanceMetrics {
	return &PerformanceMetrics{
		startTime: time.Now(),
	}
}

// RecordRequest 记录请求
func (m *PerformanceMetrics) RecordRequest(duration time.Duration, cached bool, hasError bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.RequestCount++
	m.ResponseTime = (m.ResponseTime + duration) / 2 // 简单移动平�?

	// 计算吞吐�?
	elapsed := time.Since(m.startTime).Seconds()
	if elapsed > 0 {
		m.ThroughputRPS = float64(m.RequestCount) / elapsed
	}
}

// GetStats 获取统计信息
func (m *PerformanceMetrics) GetStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return map[string]interface{}{
		"request_count":     m.RequestCount,
		"avg_response_time": m.ResponseTime.Milliseconds(),
		"cache_hit_rate":    m.CacheHitRate,
		"error_rate":        m.ErrorRate,
		"throughput_rps":    m.ThroughputRPS,
		"uptime_seconds":    time.Since(m.startTime).Seconds(),
	}
}

// PerformanceMiddleware 性能中间�?
type PerformanceMiddleware struct {
	config      PerformanceConfig
	cache       *MemoryCache
	rateLimiter *RateLimiter
	metrics     *PerformanceMetrics
}

// NewPerformanceMiddleware 创建性能中间�?
func NewPerformanceMiddleware(config PerformanceConfig) *PerformanceMiddleware {
	return &PerformanceMiddleware{
		config:      config,
		cache:       NewMemoryCache(config.CacheMaxSize),
		rateLimiter: NewRateLimiter(config.RateLimit, config.RateBurst),
		metrics:     NewPerformanceMetrics(),
	}
}

// Middleware 中间件函�?
func (p *PerformanceMiddleware) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// 设置请求超时
			if p.config.RequestTimeout > 0 {
				ctx, cancel := context.WithTimeout(c.Request().Context(), p.config.RequestTimeout)
				defer cancel()
				c.SetRequest(c.Request().WithContext(ctx))
			}

			// 限流检�?
			if p.config.RateLimitEnabled {
				clientIP := c.RealIP()
				if !p.rateLimiter.Allow(clientIP) {
					return c.JSON(http.StatusTooManyRequests, map[string]string{
						"error": "Rate limit exceeded",
					})
				}
			}

			// 缓存检查（仅对GET请求�?
			var cacheKey string
			var cached bool

			if p.config.CacheEnabled && c.Request().Method == "GET" {
				cacheKey = p.generateCacheKey(c)

				if item, exists := p.cache.Get(cacheKey); exists {
					// 缓存命中
					cached = true

					// 设置响应�?
					for key, value := range item.Headers {
						c.Response().Header().Set(key, value)
					}

					// 返回缓存数据
					return c.Blob(http.StatusOK, c.Response().Header().Get("Content-Type"), item.Data)
				}
			}

			// 响应写入器包装（用于缓存和压缩）
			var responseWriter *ResponseWriter
			if p.config.CacheEnabled || p.config.CompressionEnabled {
				responseWriter = NewResponseWriter(c.Response().Writer)
				c.Response().Writer = responseWriter
			}

			// 执行下一个处理器
			err := next(c)

			// 记录性能指标
			duration := time.Since(start)
			hasError := err != nil || c.Response().Status >= 400

			if p.config.MetricsEnabled {
				p.metrics.RecordRequest(duration, cached, hasError)
			}

			// 缓存响应（仅对成功的GET请求�?
			if p.config.CacheEnabled && !cached && err == nil &&
				c.Request().Method == "GET" && c.Response().Status == 200 &&
				responseWriter != nil {

				headers := make(map[string]string)
				for key, values := range c.Response().Header() {
					if len(values) > 0 {
						headers[key] = values[0]
					}
				}

				p.cache.Set(cacheKey, responseWriter.Body(), headers, p.config.CacheTTL)
			}

			// 压缩响应
			if p.config.CompressionEnabled && responseWriter != nil &&
				len(responseWriter.Body()) > p.config.CompressionMinSize &&
				p.shouldCompress(c) {

				compressed, err := p.compressResponse(responseWriter.Body())
				if err == nil {
					c.Response().Header().Set("Content-Encoding", "gzip")
					c.Response().Header().Set("Content-Length", strconv.Itoa(len(compressed)))
					c.Response().Write(compressed)
				} else {
					c.Response().Write(responseWriter.Body())
				}
			} else if responseWriter != nil {
				c.Response().Write(responseWriter.Body())
			}

			// 记录慢请�?
			if duration > 1*time.Second {
				logrus.WithFields(logrus.Fields{
					"method":     c.Request().Method,
					"uri":        c.Request().RequestURI,
					"duration":   duration.Milliseconds(),
					"status":     c.Response().Status,
					"cached":     cached,
					"user_agent": c.Request().UserAgent(),
					"ip":         c.RealIP(),
				}).Warn("Slow request detected")
			}

			return err
		}
	}
}

// generateCacheKey 生成缓存�?
func (p *PerformanceMiddleware) generateCacheKey(c echo.Context) string {
	return fmt.Sprintf("%s:%s:%s",
		c.Request().Method,
		c.Request().URL.Path,
		c.Request().URL.RawQuery)
}

// shouldCompress 检查是否应该压�?
func (p *PerformanceMiddleware) shouldCompress(c echo.Context) bool {
	// 检查Accept-Encoding�?
	acceptEncoding := c.Request().Header.Get("Accept-Encoding")
	if !strings.Contains(acceptEncoding, "gzip") {
		return false
	}

	// 检查Content-Type
	contentType := c.Response().Header().Get("Content-Type")
	compressibleTypes := []string{
		"text/",
		"application/json",
		"application/javascript",
		"application/xml",
		"image/svg+xml",
	}

	for _, t := range compressibleTypes {
		if strings.HasPrefix(contentType, t) {
			return true
		}
	}

	return false
}

// compressResponse 压缩响应
func (p *PerformanceMiddleware) compressResponse(data []byte) ([]byte, error) {
	var buf strings.Builder
	writer, err := gzip.NewWriterLevel(&buf, p.config.CompressionLevel)
	if err != nil {
		return nil, err
	}

	_, err = writer.Write(data)
	if err != nil {
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	return []byte(buf.String()), nil
}

// GetMetrics 获取性能指标
func (p *PerformanceMiddleware) GetMetrics() map[string]interface{} {
	metrics := p.metrics.GetStats()
	cacheStats := p.cache.Stats()

	return map[string]interface{}{
		"performance": metrics,
		"cache":       cacheStats,
	}
}

// ClearCache 清空缓存
func (p *PerformanceMiddleware) ClearCache() {
	p.cache = NewMemoryCache(p.config.CacheMaxSize)
}

// ResponseWriter 响应写入器包�?
type ResponseWriter struct {
	writer http.ResponseWriter
	body   []byte
}

// NewResponseWriter 创建响应写入�?
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{writer: w}
}

// Write 写入数据
func (w *ResponseWriter) Write(data []byte) (int, error) {
	w.body = append(w.body, data...)
	return len(data), nil
}

// Header 获取头部
func (w *ResponseWriter) Header() http.Header {
	return w.writer.Header()
}

// WriteHeader 写入状态码
func (w *ResponseWriter) WriteHeader(statusCode int) {
	w.writer.WriteHeader(statusCode)
}

// Body 获取响应�?
func (w *ResponseWriter) Body() []byte {
	return w.body
}

// Flush 刷新
func (w *ResponseWriter) Flush() {
	if flusher, ok := w.writer.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack 劫持连接
func (w *ResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := w.writer.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("hijacking not supported")
}

// DatabaseOptimizer 数据库优化器
type DatabaseOptimizer struct {
	db interface{} // 数据库连�?
}

// OptimizeQueries 优化查询
func (d *DatabaseOptimizer) OptimizeQueries() error {
	// 这里可以实现查询优化逻辑
	// 例如：分析慢查询、建议索引等
	return nil
}

// ConnectionPoolOptimizer 连接池优化器
type ConnectionPoolOptimizer struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
}

// NewConnectionPoolOptimizer 创建连接池优化器
func NewConnectionPoolOptimizer() *ConnectionPoolOptimizer {
	return &ConnectionPoolOptimizer{
		maxOpenConns:    100,
		maxIdleConns:    10,
		connMaxLifetime: time.Hour,
	}
}

// Optimize 优化连接�?
func (c *ConnectionPoolOptimizer) Optimize(db interface{}) error {
	// 这里可以实现连接池优化逻辑
	return nil
}

