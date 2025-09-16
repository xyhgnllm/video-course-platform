package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ConnectionStats 连接池统计信息
type ConnectionStats struct {
	MaxOpenConnections int           `json:"max_open_connections"`
	OpenConnections    int           `json:"open_connections"`
	InUse              int           `json:"in_use"`
	Idle               int           `json:"idle"`
	WaitCount          int64         `json:"wait_count"`
	WaitDuration       time.Duration `json:"wait_duration"`
	MaxIdleClosed      int64         `json:"max_idle_closed"`
	MaxLifetimeClosed  int64         `json:"max_lifetime_closed"`
}

// QueryStats 查询统计信息
type QueryStats struct {
	TotalQueries     int64         `json:"total_queries"`
	SlowQueries      int64         `json:"slow_queries"`
	AverageTime      time.Duration `json:"average_time"`
	MaxTime          time.Duration `json:"max_time"`
	ErrorCount       int64         `json:"error_count"`
	LastSlowQuery    string        `json:"last_slow_query"`
	LastSlowTime     time.Duration `json:"last_slow_time"`
	QueriesPerSecond float64       `json:"queries_per_second"`
}

// DatabaseMonitor 数据库监控器
type DatabaseMonitor struct {
	db        *gorm.DB
	sqlDB     *sql.DB
	startTime time.Time
	stats     *QueryStats
}

// NewDatabaseMonitor 创建数据库监控器
func NewDatabaseMonitor(db *gorm.DB) (*DatabaseMonitor, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	return &DatabaseMonitor{
		db:        db,
		sqlDB:     sqlDB,
		startTime: time.Now(),
		stats:     &QueryStats{},
	}, nil
}

// GetConnectionStats 获取连接池统计信息
func (m *DatabaseMonitor) GetConnectionStats() (*ConnectionStats, error) {
	stats := m.sqlDB.Stats()

	return &ConnectionStats{
		MaxOpenConnections: stats.MaxOpenConnections,
		OpenConnections:    stats.OpenConnections,
		InUse:              stats.InUse,
		Idle:               stats.Idle,
		WaitCount:          stats.WaitCount,
		WaitDuration:       stats.WaitDuration,
		MaxIdleClosed:      stats.MaxIdleClosed,
		MaxLifetimeClosed:  stats.MaxLifetimeClosed,
	}, nil
}

// GetQueryStats 获取查询统计信息
func (m *DatabaseMonitor) GetQueryStats() *QueryStats {
	return m.stats
}

// CheckHealth 检查数据库健康状态
func (m *DatabaseMonitor) CheckHealth(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return m.sqlDB.PingContext(ctx)
}

// GetSlowQueries 获取慢查询列表
func (m *DatabaseMonitor) GetSlowQueries(ctx context.Context, limit int) ([]SlowQuery, error) {
	var slowQueries []SlowQuery

	// 这里应该根据具体的数据库类型实现慢查询获取逻辑
	// PostgreSQL 示例
	query := `
		SELECT query, calls, total_time, mean_time, rows
		FROM pg_stat_statements
		WHERE mean_time > 1000  -- 超过1秒的查询
		ORDER BY mean_time DESC
		LIMIT $1
	`

	rows, err := m.sqlDB.QueryContext(ctx, query, limit)
	if err != nil {
		// 如果pg_stat_statements不可用，返回空列表
		return slowQueries, nil
	}
	defer rows.Close()

	for rows.Next() {
		var sq SlowQuery
		if err := rows.Scan(&sq.Query, &sq.Calls, &sq.TotalTime, &sq.MeanTime, &sq.Rows); err != nil {
			continue
		}
		slowQueries = append(slowQueries, sq)
	}

	return slowQueries, nil
}

// StartMonitoring 开始监控
func (m *DatabaseMonitor) StartMonitoring(ctx context.Context, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := m.collectStats(ctx); err != nil {
				// 记录错误但继续监控
				continue
			}
		}
	}
}

// collectStats 收集统计信息
func (m *DatabaseMonitor) collectStats(ctx context.Context) error {
	// 这里可以实现具体的统计信息收集逻辑
	return nil
}

// SlowQuery 慢查询信息
type SlowQuery struct {
	Query     string  `json:"query"`
	Calls     int64   `json:"calls"`
	TotalTime float64 `json:"total_time"`
	MeanTime  float64 `json:"mean_time"`
	Rows      int64   `json:"rows"`
}

// DatabaseHealth 数据库健康状态
type DatabaseHealth struct {
	Status         string           `json:"status"`
	ConnectionPool *ConnectionStats `json:"connection_pool"`
	QueryStats     *QueryStats      `json:"query_stats"`
	SlowQueries    []SlowQuery      `json:"slow_queries"`
	Uptime         time.Duration    `json:"uptime"`
	LastCheck      time.Time        `json:"last_check"`
}

// GetDatabaseHealth 获取数据库健康状态
func (m *DatabaseMonitor) GetDatabaseHealth(ctx context.Context) (*DatabaseHealth, error) {
	health := &DatabaseHealth{
		Status:    "healthy",
		Uptime:    time.Since(m.startTime),
		LastCheck: time.Now(),
	}

	// 检查连接
	if err := m.CheckHealth(ctx); err != nil {
		health.Status = "unhealthy"
		return health, err
	}

	// 获取连接池统计
	connStats, err := m.GetConnectionStats()
	if err != nil {
		health.Status = "degraded"
	} else {
		health.ConnectionPool = connStats
	}

	// 获取查询统计
	health.QueryStats = m.GetQueryStats()

	// 获取慢查询
	slowQueries, err := m.GetSlowQueries(ctx, 10)
	if err == nil {
		health.SlowQueries = slowQueries
	}

	return health, nil
}

