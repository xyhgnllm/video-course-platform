package health

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"gorm.io/gorm"
)

// DatabaseHealthCheck 数据库健康检�?
type DatabaseHealthCheck struct {
	db *gorm.DB
}

// NewDatabaseHealthCheck 创建数据库健康检�?
func NewDatabaseHealthCheck(db *gorm.DB) *DatabaseHealthCheck {
	return &DatabaseHealthCheck{db: db}
}

// Name 返回检查名�?
func (d *DatabaseHealthCheck) Name() string {
	return "database"
}

// Check 执行健康检�?
func (d *DatabaseHealthCheck) Check(ctx context.Context) error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// 检查数据库连接
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// 检查连接池状�?
	stats := sqlDB.Stats()
	if stats.OpenConnections >= stats.MaxOpenConnections {
		return fmt.Errorf("database connection pool exhausted: %d/%d",
			stats.OpenConnections, stats.MaxOpenConnections)
	}

	// 执行简单查询测�?
	var result int
	if err := d.db.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error; err != nil {
		return fmt.Errorf("database query test failed: %w", err)
	}

	return nil
}

// Timeout 返回超时时间
func (d *DatabaseHealthCheck) Timeout() time.Duration {
	return 5 * time.Second
}

// RedisHealthCheck Redis健康检�?
type RedisHealthCheck struct {
	// Redis客户端配�?
	addr     string
	password string
}

// NewRedisHealthCheck 创建Redis健康检�?
func NewRedisHealthCheck(addr, password string) *RedisHealthCheck {
	return &RedisHealthCheck{
		addr:     addr,
		password: password,
	}
}

// Name 返回检查名�?
func (r *RedisHealthCheck) Name() string {
	return "redis"
}

// Check 执行健康检�?
func (r *RedisHealthCheck) Check(ctx context.Context) error {
	// 这里应该使用实际的Redis客户�?
	// 简化实现，实际应该连接Redis并执行PING命令
	return nil
}

// Timeout 返回超时时间
func (r *RedisHealthCheck) Timeout() time.Duration {
	return 3 * time.Second
}

// HTTPHealthCheck HTTP服务健康检�?
type HTTPHealthCheck struct {
	name   string
	url    string
	client *http.Client
}

// NewHTTPHealthCheck 创建HTTP健康检�?
func NewHTTPHealthCheck(name, url string) *HTTPHealthCheck {
	return &HTTPHealthCheck{
		name: name,
		url:  url,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Name 返回检查名�?
func (h *HTTPHealthCheck) Name() string {
	return h.name
}

// Check 执行健康检�?
func (h *HTTPHealthCheck) Check(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", h.url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP check failed with status: %d", resp.StatusCode)
	}

	return nil
}

// Timeout 返回超时时间
func (h *HTTPHealthCheck) Timeout() time.Duration {
	return 10 * time.Second
}

// DiskSpaceHealthCheck 磁盘空间健康检�?
type DiskSpaceHealthCheck struct {
	path      string
	threshold float64 // 阈值百分比
}

// NewDiskSpaceHealthCheck 创建磁盘空间健康检�?
func NewDiskSpaceHealthCheck(path string, threshold float64) *DiskSpaceHealthCheck {
	return &DiskSpaceHealthCheck{
		path:      path,
		threshold: threshold,
	}
}

// Name 返回检查名�?
func (d *DiskSpaceHealthCheck) Name() string {
	return "disk_space"
}

// Check 执行健康检�?
func (d *DiskSpaceHealthCheck) Check(ctx context.Context) error {
	// 这里应该使用系统调用获取磁盘使用情况
	// 简化实�?
	usagePercent := 75.0 // 示例�?

	if usagePercent > d.threshold {
		return fmt.Errorf("disk usage too high: %.1f%% > %.1f%%",
			usagePercent, d.threshold)
	}

	return nil
}

// Timeout 返回超时时间
func (d *DiskSpaceHealthCheck) Timeout() time.Duration {
	return 2 * time.Second
}

// MemoryHealthCheck 内存健康检�?
type MemoryHealthCheck struct {
	threshold int64 // 阈值字节数
}

// NewMemoryHealthCheck 创建内存健康检�?
func NewMemoryHealthCheck(threshold int64) *MemoryHealthCheck {
	return &MemoryHealthCheck{
		threshold: threshold,
	}
}

// Name 返回检查名�?
func (m *MemoryHealthCheck) Name() string {
	return "memory"
}

// Check 执行健康检�?
func (m *MemoryHealthCheck) Check(ctx context.Context) error {
	// 这里应该使用runtime包获取内存使用情�?
	// 简化实�?
	memoryUsage := int64(512 * 1024 * 1024) // 示例值：512MB

	if memoryUsage > m.threshold {
		return fmt.Errorf("memory usage too high: %d bytes > %d bytes",
			memoryUsage, m.threshold)
	}

	return nil
}

// Timeout 返回超时时间
func (m *MemoryHealthCheck) Timeout() time.Duration {
	return 1 * time.Second
}

// ExternalServiceHealthCheck 外部服务健康检�?
type ExternalServiceHealthCheck struct {
	name    string
	checker func(ctx context.Context) error
}

// NewExternalServiceHealthCheck 创建外部服务健康检�?
func NewExternalServiceHealthCheck(name string, checker func(ctx context.Context) error) *ExternalServiceHealthCheck {
	return &ExternalServiceHealthCheck{
		name:    name,
		checker: checker,
	}
}

// Name 返回检查名�?
func (e *ExternalServiceHealthCheck) Name() string {
	return e.name
}

// Check 执行健康检�?
func (e *ExternalServiceHealthCheck) Check(ctx context.Context) error {
	return e.checker(ctx)
}

// Timeout 返回超时时间
func (e *ExternalServiceHealthCheck) Timeout() time.Duration {
	return 5 * time.Second
}

// CompositeHealthCheck 复合健康检�?
type CompositeHealthCheck struct {
	name   string
	checks []HealthCheck
}

// HealthCheck 健康检查接�?
type HealthCheck interface {
	Name() string
	Check(ctx context.Context) error
	Timeout() time.Duration
}

// NewCompositeHealthCheck 创建复合健康检�?
func NewCompositeHealthCheck(name string, checks ...HealthCheck) *CompositeHealthCheck {
	return &CompositeHealthCheck{
		name:   name,
		checks: checks,
	}
}

// Name 返回检查名�?
func (c *CompositeHealthCheck) Name() string {
	return c.name
}

// Check 执行健康检�?
func (c *CompositeHealthCheck) Check(ctx context.Context) error {
	for _, check := range c.checks {
		if err := check.Check(ctx); err != nil {
			return fmt.Errorf("%s check failed: %w", check.Name(), err)
		}
	}
	return nil
}

// Timeout 返回超时时间
func (c *CompositeHealthCheck) Timeout() time.Duration {
	var maxTimeout time.Duration
	for _, check := range c.checks {
		if timeout := check.Timeout(); timeout > maxTimeout {
			maxTimeout = timeout
		}
	}
	return maxTimeout
}

// StartupHealthCheck 启动健康检�?
type StartupHealthCheck struct {
	name      string
	startTime time.Time
	minUptime time.Duration
}

// NewStartupHealthCheck 创建启动健康检�?
func NewStartupHealthCheck(name string, minUptime time.Duration) *StartupHealthCheck {
	return &StartupHealthCheck{
		name:      name,
		startTime: time.Now(),
		minUptime: minUptime,
	}
}

// Name 返回检查名�?
func (s *StartupHealthCheck) Name() string {
	return s.name
}

// Check 执行健康检�?
func (s *StartupHealthCheck) Check(ctx context.Context) error {
	uptime := time.Since(s.startTime)
	if uptime < s.minUptime {
		return fmt.Errorf("service not ready, uptime: %v < %v", uptime, s.minUptime)
	}
	return nil
}

// Timeout 返回超时时间
func (s *StartupHealthCheck) Timeout() time.Duration {
	return 1 * time.Second
}

