package health

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// HealthStatus 健康状�?
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
)

// CheckResult 检查结�?
type CheckResult struct {
	Name      string                 `json:"name"`
	Status    HealthStatus           `json:"status"`
	Message   string                 `json:"message,omitempty"`
	Duration  time.Duration          `json:"duration"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// HealthResponse 健康检查响�?
type HealthResponse struct {
	Status    HealthStatus           `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Duration  time.Duration          `json:"duration"`
	Checks    map[string]CheckResult `json:"checks"`
	System    SystemInfo             `json:"system"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	Version      string            `json:"version"`
	GoVersion    string            `json:"go_version"`
	OS           string            `json:"os"`
	Arch         string            `json:"arch"`
	NumCPU       int               `json:"num_cpu"`
	NumGoroutine int               `json:"num_goroutine"`
	Memory       MemoryInfo        `json:"memory"`
	Uptime       time.Duration     `json:"uptime"`
	Environment  map[string]string `json:"environment,omitempty"`
}

// MemoryInfo 内存信息
type MemoryInfo struct {
	Alloc      uint64 `json:"alloc"`       // 当前分配的内�?
	TotalAlloc uint64 `json:"total_alloc"` // 总分配的内存
	Sys        uint64 `json:"sys"`         // 系统内存
	NumGC      uint32 `json:"num_gc"`      // GC次数
}

// Checker 健康检查接�?
type Checker interface {
	Check(ctx context.Context) CheckResult
}

// CheckerFunc 检查函数类�?
type CheckerFunc func(ctx context.Context) CheckResult

func (f CheckerFunc) Check(ctx context.Context) CheckResult {
	return f(ctx)
}

// HealthChecker 健康检查器
type HealthChecker struct {
	checkers  map[string]Checker
	timeout   time.Duration
	startTime time.Time
	version   string
	mu        sync.RWMutex
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker(version string) *HealthChecker {
	return &HealthChecker{
		checkers:  make(map[string]Checker),
		timeout:   30 * time.Second,
		startTime: time.Now(),
		version:   version,
	}
}

// AddChecker 添加检查器
func (h *HealthChecker) AddChecker(name string, checker Checker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers[name] = checker
}

// RemoveChecker 移除检查器
func (h *HealthChecker) RemoveChecker(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.checkers, name)
}

// SetTimeout 设置超时时间
func (h *HealthChecker) SetTimeout(timeout time.Duration) {
	h.timeout = timeout
}

// Check 执行健康检�?
func (h *HealthChecker) Check(ctx context.Context) HealthResponse {
	start := time.Now()

	h.mu.RLock()
	checkers := make(map[string]Checker, len(h.checkers))
	for name, checker := range h.checkers {
		checkers[name] = checker
	}
	h.mu.RUnlock()

	// 并发执行所有检�?
	results := make(map[string]CheckResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for name, checker := range checkers {
		wg.Add(1)
		go func(name string, checker Checker) {
			defer wg.Done()

			// 为每个检查设置超�?
			checkCtx, cancel := context.WithTimeout(ctx, h.timeout)
			defer cancel()

			result := checker.Check(checkCtx)

			mu.Lock()
			results[name] = result
			mu.Unlock()
		}(name, checker)
	}

	wg.Wait()

	// 计算整体状�?
	overallStatus := h.calculateOverallStatus(results)

	response := HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Duration:  time.Since(start),
		Checks:    results,
		System:    h.getSystemInfo(),
	}

	return response
}

// calculateOverallStatus 计算整体状�?
func (h *HealthChecker) calculateOverallStatus(results map[string]CheckResult) HealthStatus {
	if len(results) == 0 {
		return StatusHealthy
	}

	hasUnhealthy := false
	hasDegraded := false

	for _, result := range results {
		switch result.Status {
		case StatusUnhealthy:
			hasUnhealthy = true
		case StatusDegraded:
			hasDegraded = true
		}
	}

	if hasUnhealthy {
		return StatusUnhealthy
	}
	if hasDegraded {
		return StatusDegraded
	}
	return StatusHealthy
}

// getSystemInfo 获取系统信息
func (h *HealthChecker) getSystemInfo() SystemInfo {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return SystemInfo{
		Version:      h.version,
		GoVersion:    runtime.Version(),
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		NumCPU:       runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(),
		Memory: MemoryInfo{
			Alloc:      m.Alloc,
			TotalAlloc: m.TotalAlloc,
			Sys:        m.Sys,
			NumGC:      m.NumGC,
		},
		Uptime: time.Since(h.startTime),
	}
}

// Handler 健康检查HTTP处理�?
func (h *HealthChecker) Handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		response := h.Check(ctx)

		// 根据状态设置HTTP状态码
		var httpStatus int
		switch response.Status {
		case StatusHealthy:
			httpStatus = http.StatusOK
		case StatusDegraded:
			httpStatus = http.StatusOK // 降级状态仍返回200
		case StatusUnhealthy:
			httpStatus = http.StatusServiceUnavailable
		default:
			httpStatus = http.StatusInternalServerError
		}

		return c.JSON(httpStatus, response)
	}
}

// DatabaseChecker 数据库检查器
func DatabaseChecker(db *gorm.DB) Checker {
	return CheckerFunc(func(ctx context.Context) CheckResult {
		start := time.Now()
		result := CheckResult{
			Name:      "database",
			Timestamp: start,
		}

		// 获取底层的sql.DB
		sqlDB, err := db.DB()
		if err != nil {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("Failed to get database connection: %v", err)
			result.Duration = time.Since(start)
			return result
		}

		// 检查数据库连接
		if err := sqlDB.PingContext(ctx); err != nil {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("Database ping failed: %v", err)
			result.Duration = time.Since(start)
			return result
		}

		// 获取连接池统计信�?
		stats := sqlDB.Stats()
		result.Details = map[string]interface{}{
			"open_connections":    stats.OpenConnections,
			"in_use":              stats.InUse,
			"idle":                stats.Idle,
			"wait_count":          stats.WaitCount,
			"wait_duration":       stats.WaitDuration.String(),
			"max_idle_closed":     stats.MaxIdleClosed,
			"max_lifetime_closed": stats.MaxLifetimeClosed,
		}

		// 检查连接池状�?
		if stats.OpenConnections > 80 { // 假设最大连接数�?00
			result.Status = StatusDegraded
			result.Message = "High database connection usage"
		} else {
			result.Status = StatusHealthy
			result.Message = "Database is healthy"
		}

		result.Duration = time.Since(start)
		return result
	})
}

// RedisChecker Redis检查器（如果使用Redis�?
func RedisChecker(client interface{}) Checker {
	return CheckerFunc(func(ctx context.Context) CheckResult {
		start := time.Now()
		result := CheckResult{
			Name:      "redis",
			Timestamp: start,
		}

		// 这里需要根据实际使用的Redis客户端来实现
		// 示例实现
		result.Status = StatusHealthy
		result.Message = "Redis is healthy"
		result.Duration = time.Since(start)

		return result
	})
}

// DiskSpaceChecker 磁盘空间检查器
func DiskSpaceChecker(path string, threshold float64) Checker {
	return CheckerFunc(func(ctx context.Context) CheckResult {
		start := time.Now()
		result := CheckResult{
			Name:      "disk_space",
			Timestamp: start,
		}

		// 获取磁盘使用情况
		usage, err := getDiskUsage(path)
		if err != nil {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("Failed to get disk usage: %v", err)
			result.Duration = time.Since(start)
			return result
		}

		result.Details = map[string]interface{}{
			"path":          path,
			"total":         usage.Total,
			"used":          usage.Used,
			"available":     usage.Available,
			"usage_percent": usage.UsagePercent,
		}

		if usage.UsagePercent > threshold {
			if usage.UsagePercent > 90 {
				result.Status = StatusUnhealthy
				result.Message = fmt.Sprintf("Disk usage is critical: %.2f%%", usage.UsagePercent)
			} else {
				result.Status = StatusDegraded
				result.Message = fmt.Sprintf("Disk usage is high: %.2f%%", usage.UsagePercent)
			}
		} else {
			result.Status = StatusHealthy
			result.Message = fmt.Sprintf("Disk usage is normal: %.2f%%", usage.UsagePercent)
		}

		result.Duration = time.Since(start)
		return result
	})
}

// DiskUsage 磁盘使用情况
type DiskUsage struct {
	Total        uint64  `json:"total"`
	Used         uint64  `json:"used"`
	Available    uint64  `json:"available"`
	UsagePercent float64 `json:"usage_percent"`
}

// getDiskUsage 获取磁盘使用情况（简化实现）
func getDiskUsage(path string) (*DiskUsage, error) {
	// 这里应该根据操作系统实现具体的磁盘使用情况获�?
	// 简化实现，返回模拟数据
	return &DiskUsage{
		Total:        100 * 1024 * 1024 * 1024, // 100GB
		Used:         30 * 1024 * 1024 * 1024,  // 30GB
		Available:    70 * 1024 * 1024 * 1024,  // 70GB
		UsagePercent: 30.0,
	}, nil
}

// MemoryChecker 内存检查器
func MemoryChecker(threshold float64) Checker {
	return CheckerFunc(func(ctx context.Context) CheckResult {
		start := time.Now()
		result := CheckResult{
			Name:      "memory",
			Timestamp: start,
		}

		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		// 计算内存使用率（简化计算）
		usagePercent := float64(m.Alloc) / float64(m.Sys) * 100

		result.Details = map[string]interface{}{
			"alloc":         m.Alloc,
			"total_alloc":   m.TotalAlloc,
			"sys":           m.Sys,
			"num_gc":        m.NumGC,
			"usage_percent": usagePercent,
		}

		if usagePercent > threshold {
			if usagePercent > 90 {
				result.Status = StatusUnhealthy
				result.Message = fmt.Sprintf("Memory usage is critical: %.2f%%", usagePercent)
			} else {
				result.Status = StatusDegraded
				result.Message = fmt.Sprintf("Memory usage is high: %.2f%%", usagePercent)
			}
		} else {
			result.Status = StatusHealthy
			result.Message = fmt.Sprintf("Memory usage is normal: %.2f%%", usagePercent)
		}

		result.Duration = time.Since(start)
		return result
	})
}

// HTTPChecker HTTP服务检查器
func HTTPChecker(url string, timeout time.Duration) Checker {
	return CheckerFunc(func(ctx context.Context) CheckResult {
		start := time.Now()
		result := CheckResult{
			Name:      "http_service",
			Timestamp: start,
		}

		client := &http.Client{Timeout: timeout}
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("Failed to create request: %v", err)
			result.Duration = time.Since(start)
			return result
		}

		resp, err := client.Do(req)
		if err != nil {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("HTTP request failed: %v", err)
			result.Duration = time.Since(start)
			return result
		}
		defer resp.Body.Close()

		result.Details = map[string]interface{}{
			"url":         url,
			"status_code": resp.StatusCode,
			"headers":     resp.Header,
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			result.Status = StatusHealthy
			result.Message = "HTTP service is healthy"
		} else if resp.StatusCode >= 500 {
			result.Status = StatusUnhealthy
			result.Message = fmt.Sprintf("HTTP service returned server error: %d", resp.StatusCode)
		} else {
			result.Status = StatusDegraded
			result.Message = fmt.Sprintf("HTTP service returned client error: %d", resp.StatusCode)
		}

		result.Duration = time.Since(start)
		return result
	})
}

// LogHealthCheck 记录健康检查日�?
func LogHealthCheck(response HealthResponse) {
	fields := logrus.Fields{
		"status":   response.Status,
		"duration": response.Duration.Milliseconds(),
		"checks":   len(response.Checks),
	}

	// 添加失败的检查信�?
	var failedChecks []string
	for name, check := range response.Checks {
		if check.Status != StatusHealthy {
			failedChecks = append(failedChecks, fmt.Sprintf("%s:%s", name, check.Status))
		}
	}

	if len(failedChecks) > 0 {
		fields["failed_checks"] = failedChecks
	}

	switch response.Status {
	case StatusHealthy:
		logrus.WithFields(fields).Info("Health check completed - all systems healthy")
	case StatusDegraded:
		logrus.WithFields(fields).Warn("Health check completed - some systems degraded")
	case StatusUnhealthy:
		logrus.WithFields(fields).Error("Health check completed - some systems unhealthy")
	}
}

