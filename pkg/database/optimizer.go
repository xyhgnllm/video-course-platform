package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// QueryOptimizer 查询优化�?
type QueryOptimizer struct {
	db     *gorm.DB
	config *OptimizerConfig
}

// OptimizerConfig 优化器配�?
type OptimizerConfig struct {
	// 慢查询阈�?
	SlowQueryThreshold time.Duration
	// 是否启用查询缓存
	EnableQueryCache bool
	// 缓存过期时间
	CacheExpiration time.Duration
	// 是否启用预加载优�?
	EnablePreloadOptimization bool
	// 是否启用批量查询优化
	EnableBatchOptimization bool
}

// DefaultOptimizerConfig 默认优化器配�?
func DefaultOptimizerConfig() *OptimizerConfig {
	return &OptimizerConfig{
		SlowQueryThreshold:        100 * time.Millisecond,
		EnableQueryCache:          true,
		CacheExpiration:           5 * time.Minute,
		EnablePreloadOptimization: true,
		EnableBatchOptimization:   true,
	}
}

// NewQueryOptimizer 创建查询优化�?
func NewQueryOptimizer(db *gorm.DB, config *OptimizerConfig) *QueryOptimizer {
	if config == nil {
		config = DefaultOptimizerConfig()
	}

	optimizer := &QueryOptimizer{
		db:     db,
		config: config,
	}

	// 配置慢查询日�?
	optimizer.setupSlowQueryLogging()

	return optimizer
}

// setupSlowQueryLogging 设置慢查询日�?
func (o *QueryOptimizer) setupSlowQueryLogging() {
	o.db.Logger = logger.New(
		log.New(log.Writer(), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             o.config.SlowQueryThreshold,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
}

// OptimizeQuery 优化查询
func (o *QueryOptimizer) OptimizeQuery(tx *gorm.DB) *gorm.DB {
	// 添加查询优化插件
	return tx.Session(&gorm.Session{
		PrepareStmt: true, // 启用预编译语�?
	})
}

// BatchQuery 批量查询优化
func (o *QueryOptimizer) BatchQuery(queries []func(*gorm.DB) error) error {
	if !o.config.EnableBatchOptimization {
		// 如果未启用批量优化，逐个执行
		for _, query := range queries {
			if err := query(o.db); err != nil {
				return err
			}
		}
		return nil
	}

	// 在事务中执行批量查询
	return o.db.Transaction(func(tx *gorm.DB) error {
		for _, query := range queries {
			if err := query(tx); err != nil {
				return err
			}
		}
		return nil
	})
}

// PreloadOptimization 预加载优�?
func (o *QueryOptimizer) PreloadOptimization(tx *gorm.DB, associations []string) *gorm.DB {
	if !o.config.EnablePreloadOptimization {
		return tx
	}

	// 智能预加载：根据关联关系优化查询
	for _, assoc := range associations {
		tx = tx.Preload(assoc)
	}

	return tx
}

// IndexAnalyzer 索引分析�?
type IndexAnalyzer struct {
	db *gorm.DB
}

// NewIndexAnalyzer 创建索引分析�?
func NewIndexAnalyzer(db *gorm.DB) *IndexAnalyzer {
	return &IndexAnalyzer{db: db}
}

// AnalyzeSlowQueries 分析慢查�?
func (a *IndexAnalyzer) AnalyzeSlowQueries() ([]SlowQuery, error) {
	var slowQueries []SlowQuery

	// 查询慢查询日志（MySQL示例�?
	rows, err := a.db.Raw(`
		SELECT sql_text, exec_count, avg_timer_wait/1000000000 as avg_time_ms
		FROM performance_schema.events_statements_summary_by_digest 
		WHERE avg_timer_wait > 100000000 
		ORDER BY avg_timer_wait DESC 
		LIMIT 20
	`).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var sq SlowQuery
		if err := rows.Scan(&sq.Query, &sq.Calls, &sq.MeanTime); err != nil {
			continue
		}
		slowQueries = append(slowQueries, sq)
	}

	return slowQueries, nil
}

// SuggestIndexes 建议索引
func (a *IndexAnalyzer) SuggestIndexes(tableName string) ([]IndexSuggestion, error) {
	var suggestions []IndexSuggestion

	// 分析表的查询模式
	rows, err := a.db.Raw(`
		SELECT COLUMN_NAME, CARDINALITY 
		FROM INFORMATION_SCHEMA.STATISTICS 
		WHERE TABLE_NAME = ? AND TABLE_SCHEMA = DATABASE()
	`, tableName).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var columnName string
		var cardinality int64
		if err := rows.Scan(&columnName, &cardinality); err != nil {
			continue
		}

		// 基于基数建议索引
		if cardinality > 1000 {
			suggestions = append(suggestions, IndexSuggestion{
				TableName:  tableName,
				ColumnName: columnName,
				IndexType:  "BTREE",
				Reason:     fmt.Sprintf("高基数列 (cardinality: %d)", cardinality),
			})
		}
	}

	return suggestions, nil
}

// IndexSuggestion 索引建议
type IndexSuggestion struct {
	TableName  string `json:"table_name"`
	ColumnName string `json:"column_name"`
	IndexType  string `json:"index_type"`
	Reason     string `json:"reason"`
}

// ConnectionPool 连接池优�?
type ConnectionPool struct {
	db *gorm.DB
}

// NewConnectionPool 创建连接�?
func NewConnectionPool(db *gorm.DB) *ConnectionPool {
	return &ConnectionPool{db: db}
}

// OptimizePool 优化连接�?
func (p *ConnectionPool) OptimizePool(config PoolConfig) error {
	sqlDB, err := p.db.DB()
	if err != nil {
		return err
	}

	// 设置连接池参�?
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	return nil
}

// PoolConfig 连接池配�?
type PoolConfig struct {
	MaxIdleConns    int           // 最大空闲连接数
	MaxOpenConns    int           // 最大打开连接�?
	ConnMaxLifetime time.Duration // 连接最大生存时�?
	ConnMaxIdleTime time.Duration // 连接最大空闲时�?
}

// DefaultPoolConfig 默认连接池配�?
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 10 * time.Minute,
	}
}

// QueryCache 查询缓存
type QueryCache struct {
	cache map[string]*CacheEntry
}

// CacheEntry 缓存条目
type CacheEntry struct {
	Data      interface{}
	ExpiresAt time.Time
}

// NewQueryCache 创建查询缓存
func NewQueryCache() *QueryCache {
	return &QueryCache{
		cache: make(map[string]*CacheEntry),
	}
}

// Get 获取缓存
func (c *QueryCache) Get(key string) (interface{}, bool) {
	entry, exists := c.cache[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(entry.ExpiresAt) {
		delete(c.cache, key)
		return nil, false
	}

	return entry.Data, true
}

// Set 设置缓存
func (c *QueryCache) Set(key string, data interface{}, expiration time.Duration) {
	c.cache[key] = &CacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Add(expiration),
	}
}

// Clear 清空缓存
func (c *QueryCache) Clear() {
	c.cache = make(map[string]*CacheEntry)
}

// PerformanceMonitor 性能监控�?
type PerformanceMonitor struct {
	db      *gorm.DB
	metrics *Metrics
}

// Metrics 性能指标
type Metrics struct {
	QueryCount     int64         `json:"query_count"`
	AvgQueryTime   time.Duration `json:"avg_query_time"`
	SlowQueryCount int64         `json:"slow_query_count"`
	ErrorCount     int64         `json:"error_count"`
}

// NewPerformanceMonitor 创建性能监控�?
func NewPerformanceMonitor(db *gorm.DB) *PerformanceMonitor {
	return &PerformanceMonitor{
		db:      db,
		metrics: &Metrics{},
	}
}

// StartMonitoring 开始监�?
func (m *PerformanceMonitor) StartMonitoring(ctx context.Context) {
	// 注册GORM回调来收集指�?
	m.db.Callback().Query().Before("gorm:query").Register("monitor:before", m.beforeQuery)
	m.db.Callback().Query().After("gorm:query").Register("monitor:after", m.afterQuery)
}

func (m *PerformanceMonitor) beforeQuery(db *gorm.DB) {
	db.Set("monitor:start_time", time.Now())
}

func (m *PerformanceMonitor) afterQuery(db *gorm.DB) {
	if startTime, ok := db.Get("monitor:start_time"); ok {
		if start, ok := startTime.(time.Time); ok {
			duration := time.Since(start)

			m.metrics.QueryCount++

			// 更新平均查询时间
			if m.metrics.QueryCount == 1 {
				m.metrics.AvgQueryTime = duration
			} else {
				m.metrics.AvgQueryTime = (m.metrics.AvgQueryTime*time.Duration(m.metrics.QueryCount-1) + duration) / time.Duration(m.metrics.QueryCount)
			}

			// 检查慢查询
			if duration > 100*time.Millisecond {
				m.metrics.SlowQueryCount++
			}

			// 检查错�?
			if db.Error != nil {
				m.metrics.ErrorCount++
			}
		}
	}
}

// GetMetrics 获取性能指标
func (m *PerformanceMonitor) GetMetrics() *Metrics {
	return m.metrics
}

// ResetMetrics 重置指标
func (m *PerformanceMonitor) ResetMetrics() {
	m.metrics = &Metrics{}
}

