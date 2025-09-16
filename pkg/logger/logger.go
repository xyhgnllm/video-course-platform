package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// String 返回日志级别字符�?
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger 日志记录器接�?
type Logger interface {
	Debug(msg string, fields map[string]interface{})
	Info(msg string, fields map[string]interface{})
	Warn(msg string, fields map[string]interface{})
	Error(msg string, fields map[string]interface{})
	Fatal(msg string, fields map[string]interface{})

	WithContext(ctx context.Context) Logger
	WithFields(fields map[string]interface{}) Logger
	WithRequestID(requestID string) Logger
	WithUserID(userID int64) Logger
}

// Config 日志配置
type Config struct {
	Level      LogLevel `json:"level"`
	Format     string   `json:"format"`      // json, text
	Output     string   `json:"output"`      // stdout, stderr, file
	Filename   string   `json:"filename"`    // 日志文件�?
	MaxSize    int      `json:"max_size"`    // 最大文件大�?MB)
	MaxBackups int      `json:"max_backups"` // 最大备份数
	MaxAge     int      `json:"max_age"`     // 最大保存天�?
	Compress   bool     `json:"compress"`    // 是否压缩
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		Level:      InfoLevel,
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 10,
		MaxAge:     30,
		Compress:   true,
	}
}

// Entry 日志条目
type Entry struct {
	Level     LogLevel               `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Caller    string                 `json:"caller,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
	UserID    int64                  `json:"user_id,omitempty"`
}

// StandardLogger 标准日志记录�?
type StandardLogger struct {
	config    *Config
	writer    io.Writer
	mu        sync.RWMutex
	fields    map[string]interface{}
	requestID string
	userID    int64
}

// NewLogger 创建新的日志记录�?
func NewLogger(config *Config) (Logger, error) {
	if config == nil {
		config = DefaultConfig()
	}

	logger := &StandardLogger{
		config: config,
		fields: make(map[string]interface{}),
	}

	// 设置输出
	if err := logger.setupOutput(); err != nil {
		return nil, fmt.Errorf("setup output failed: %w", err)
	}

	return logger, nil
}

// setupOutput 设置输出
func (l *StandardLogger) setupOutput() error {
	switch l.config.Output {
	case "stdout":
		l.writer = os.Stdout
	case "stderr":
		l.writer = os.Stderr
	case "file":
		if l.config.Filename == "" {
			return fmt.Errorf("filename is required for file output")
		}

		// 确保日志目录存在
		dir := filepath.Dir(l.config.Filename)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create log directory failed: %w", err)
		}

		file, err := os.OpenFile(l.config.Filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("open log file failed: %w", err)
		}
		l.writer = file
	default:
		l.writer = os.Stdout
	}

	return nil
}

// Debug 记录调试日志
func (l *StandardLogger) Debug(msg string, fields map[string]interface{}) {
	if l.config.Level <= DebugLevel {
		l.log(DebugLevel, msg, fields)
	}
}

// Info 记录信息日志
func (l *StandardLogger) Info(msg string, fields map[string]interface{}) {
	if l.config.Level <= InfoLevel {
		l.log(InfoLevel, msg, fields)
	}
}

// Warn 记录警告日志
func (l *StandardLogger) Warn(msg string, fields map[string]interface{}) {
	if l.config.Level <= WarnLevel {
		l.log(WarnLevel, msg, fields)
	}
}

// Error 记录错误日志
func (l *StandardLogger) Error(msg string, fields map[string]interface{}) {
	if l.config.Level <= ErrorLevel {
		l.log(ErrorLevel, msg, fields)
	}
}

// Fatal 记录致命错误日志
func (l *StandardLogger) Fatal(msg string, fields map[string]interface{}) {
	l.log(FatalLevel, msg, fields)
	os.Exit(1)
}

// log 记录日志
func (l *StandardLogger) log(level LogLevel, msg string, fields map[string]interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	entry := &Entry{
		Level:     level,
		Message:   msg,
		Fields:    l.mergeFields(fields),
		Timestamp: time.Now(),
		Caller:    l.getCaller(),
		RequestID: l.requestID,
		UserID:    l.userID,
	}

	var output string
	if l.config.Format == "json" {
		output = l.formatJSON(entry)
	} else {
		output = l.formatText(entry)
	}

	fmt.Fprintln(l.writer, output)
}

// mergeFields 合并字段
func (l *StandardLogger) mergeFields(fields map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})

	// 添加默认字段
	for k, v := range l.fields {
		merged[k] = v
	}

	// 添加传入字段
	for k, v := range fields {
		merged[k] = v
	}

	return merged
}

// getCaller 获取调用者信�?
func (l *StandardLogger) getCaller() string {
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown"
	}
	return fmt.Sprintf("%s:%d", filepath.Base(file), line)
}

// formatJSON 格式化为JSON
func (l *StandardLogger) formatJSON(entry *Entry) string {
	// 简化的JSON格式化，实际应该使用json�?
	var parts []string

	parts = append(parts, fmt.Sprintf(`"timestamp":"%s"`, entry.Timestamp.Format(time.RFC3339)))
	parts = append(parts, fmt.Sprintf(`"level":"%s"`, entry.Level.String()))
	parts = append(parts, fmt.Sprintf(`"message":"%s"`, entry.Message))

	if entry.Caller != "" {
		parts = append(parts, fmt.Sprintf(`"caller":"%s"`, entry.Caller))
	}

	if entry.RequestID != "" {
		parts = append(parts, fmt.Sprintf(`"request_id":"%s"`, entry.RequestID))
	}

	if entry.UserID > 0 {
		parts = append(parts, fmt.Sprintf(`"user_id":%d`, entry.UserID))
	}

	// 添加字段
	for k, v := range entry.Fields {
		parts = append(parts, fmt.Sprintf(`"%s":"%v"`, k, v))
	}

	return "{" + strings.Join(parts, ",") + "}"
}

// formatText 格式化为文本
func (l *StandardLogger) formatText(entry *Entry) string {
	var parts []string

	parts = append(parts, entry.Timestamp.Format("2006-01-02 15:04:05"))
	parts = append(parts, fmt.Sprintf("[%s]", entry.Level.String()))

	if entry.RequestID != "" {
		parts = append(parts, fmt.Sprintf("[%s]", entry.RequestID))
	}

	if entry.UserID > 0 {
		parts = append(parts, fmt.Sprintf("[user:%d]", entry.UserID))
	}

	parts = append(parts, entry.Message)

	if entry.Caller != "" {
		parts = append(parts, fmt.Sprintf("(%s)", entry.Caller))
	}

	// 添加字段
	if len(entry.Fields) > 0 {
		var fieldParts []string
		for k, v := range entry.Fields {
			fieldParts = append(fieldParts, fmt.Sprintf("%s=%v", k, v))
		}
		parts = append(parts, fmt.Sprintf("{%s}", strings.Join(fieldParts, " ")))
	}

	return strings.Join(parts, " ")
}

// WithContext 添加上下�?
func (l *StandardLogger) WithContext(ctx context.Context) Logger {
	newLogger := l.clone()

	// 从上下文中提取信�?
	if requestID := ctx.Value("request_id"); requestID != nil {
		if id, ok := requestID.(string); ok {
			newLogger.requestID = id
		}
	}

	if userID := ctx.Value("user_id"); userID != nil {
		if id, ok := userID.(int64); ok {
			newLogger.userID = id
		}
	}

	return newLogger
}

// WithFields 添加字段
func (l *StandardLogger) WithFields(fields map[string]interface{}) Logger {
	newLogger := l.clone()
	for k, v := range fields {
		newLogger.fields[k] = v
	}
	return newLogger
}

// WithRequestID 添加请求ID
func (l *StandardLogger) WithRequestID(requestID string) Logger {
	newLogger := l.clone()
	newLogger.requestID = requestID
	return newLogger
}

// WithUserID 添加用户ID
func (l *StandardLogger) WithUserID(userID int64) Logger {
	newLogger := l.clone()
	newLogger.userID = userID
	return newLogger
}

// clone 克隆日志记录�?
func (l *StandardLogger) clone() *StandardLogger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	newFields := make(map[string]interface{})
	for k, v := range l.fields {
		newFields[k] = v
	}

	return &StandardLogger{
		config:    l.config,
		writer:    l.writer,
		fields:    newFields,
		requestID: l.requestID,
		userID:    l.userID,
	}
}

// 全局默认日志记录�?
var defaultLogger Logger

// init 初始化默认日志记录器
func init() {
	var err error
	defaultLogger, err = NewLogger(DefaultConfig())
	if err != nil {
		log.Fatal("Failed to initialize default logger:", err)
	}
}

// DefaultLogger 获取默认日志记录�?
func DefaultLogger() Logger {
	return defaultLogger
}

// SetDefaultLogger 设置默认日志记录�?
func SetDefaultLogger(logger Logger) {
	defaultLogger = logger
}

// 便捷函数
func Debug(msg string, fields map[string]interface{}) {
	defaultLogger.Debug(msg, fields)
}

func Info(msg string, fields map[string]interface{}) {
	defaultLogger.Info(msg, fields)
}

func Warn(msg string, fields map[string]interface{}) {
	defaultLogger.Warn(msg, fields)
}

func Error(msg string, fields map[string]interface{}) {
	defaultLogger.Error(msg, fields)
}

func Fatal(msg string, fields map[string]interface{}) {
	defaultLogger.Fatal(msg, fields)
}

// LogRotator 日志轮转�?
type LogRotator struct {
	filename   string
	maxSize    int64
	maxBackups int
	maxAge     int
	compress   bool
	mu         sync.Mutex
}

// NewLogRotator 创建日志轮转�?
func NewLogRotator(filename string, maxSize, maxBackups, maxAge int, compress bool) *LogRotator {
	return &LogRotator{
		filename:   filename,
		maxSize:    int64(maxSize) * 1024 * 1024, // 转换为字�?
		maxBackups: maxBackups,
		maxAge:     maxAge,
		compress:   compress,
	}
}

// Write 实现io.Writer接口
func (r *LogRotator) Write(p []byte) (n int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 检查是否需要轮�?
	if r.shouldRotate() {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}

	// 写入文件
	file, err := os.OpenFile(r.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	return file.Write(p)
}

// shouldRotate 检查是否需要轮�?
func (r *LogRotator) shouldRotate() bool {
	info, err := os.Stat(r.filename)
	if err != nil {
		return false
	}
	return info.Size() >= r.maxSize
}

// rotate 执行日志轮转
func (r *LogRotator) rotate() error {
	// 简化的轮转实现
	// 实际应该实现完整的轮转逻辑，包括压缩、清理旧文件�?
	backupName := fmt.Sprintf("%s.%d", r.filename, time.Now().Unix())
	return os.Rename(r.filename, backupName)
}

