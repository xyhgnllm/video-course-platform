package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// LogConfig 日志配置
type LogConfig struct {
	Level      string `json:"level" yaml:"level"`
	Format     string `json:"format" yaml:"format"`
	Output     string `json:"output" yaml:"output"`
	Filename   string `json:"filename" yaml:"filename"`
	MaxSize    int    `json:"max_size" yaml:"max_size"`
	MaxAge     int    `json:"max_age" yaml:"max_age"`
	MaxBackups int    `json:"max_backups" yaml:"max_backups"`
	Compress   bool   `json:"compress" yaml:"compress"`
}

// DefaultConfig 默认日志配置
var DefaultConfig = &LogConfig{
	Level:      "info",
	Format:     "json",
	Output:     "file",
	Filename:   "logs/app.log",
	MaxSize:    100, // MB
	MaxAge:     30,  // days
	MaxBackups: 10,
	Compress:   true,
}

// Logger 日志实例
var Logger *logrus.Logger

// Init 初始化日志系�?
func Init(config *LogConfig) error {
	if config == nil {
		config = DefaultConfig
	}

	Logger = logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		return fmt.Errorf("invalid log level: %s", config.Level)
	}
	Logger.SetLevel(level)

	// 设置日志格式
	switch strings.ToLower(config.Format) {
	case "json":
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
				logrus.FieldKeyFunc:  "caller",
			},
		})
	case "text":
		Logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			FullTimestamp:   true,
		})
	default:
		return fmt.Errorf("unsupported log format: %s", config.Format)
	}

	// 设置输出
	var output io.Writer
	switch strings.ToLower(config.Output) {
	case "stdout":
		output = os.Stdout
	case "stderr":
		output = os.Stderr
	case "file":
		// 确保日志目录存在
		logDir := filepath.Dir(config.Filename)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %v", err)
		}

		// 使用lumberjack进行日志轮转
		output = &lumberjack.Logger{
			Filename:   config.Filename,
			MaxSize:    config.MaxSize,
			MaxAge:     config.MaxAge,
			MaxBackups: config.MaxBackups,
			Compress:   config.Compress,
		}
	case "both":
		// 同时输出到文件和控制�?
		logDir := filepath.Dir(config.Filename)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %v", err)
		}

		fileOutput := &lumberjack.Logger{
			Filename:   config.Filename,
			MaxSize:    config.MaxSize,
			MaxAge:     config.MaxAge,
			MaxBackups: config.MaxBackups,
			Compress:   config.Compress,
		}
		output = io.MultiWriter(os.Stdout, fileOutput)
	default:
		return fmt.Errorf("unsupported log output: %s", config.Output)
	}

	Logger.SetOutput(output)

	// 添加调用者信�?
	Logger.SetReportCaller(true)
	Logger.AddHook(&CallerHook{})

	return nil
}

// CallerHook 调用者信息钩�?
type CallerHook struct{}

func (hook *CallerHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (hook *CallerHook) Fire(entry *logrus.Entry) error {
	if entry.Caller != nil {
		entry.Data["file"] = fmt.Sprintf("%s:%d", filepath.Base(entry.Caller.File), entry.Caller.Line)
		entry.Data["function"] = entry.Caller.Function
	}
	return nil
}

// GetLogger 获取日志实例
func GetLogger() *logrus.Logger {
	if Logger == nil {
		// 如果没有初始化，使用默认配置
		Init(DefaultConfig)
	}
	return Logger
}

// WithFields 创建带字段的日志条目
func WithFields(fields logrus.Fields) *logrus.Entry {
	return GetLogger().WithFields(fields)
}

// WithField 创建带单个字段的日志条目
func WithField(key string, value interface{}) *logrus.Entry {
	return GetLogger().WithField(key, value)
}

// WithError 创建带错误的日志条目
func WithError(err error) *logrus.Entry {
	return GetLogger().WithError(err)
}

// Debug 调试日志
func Debug(args ...interface{}) {
	GetLogger().Debug(args...)
}

// Debugf 格式化调试日�?
func Debugf(format string, args ...interface{}) {
	GetLogger().Debugf(format, args...)
}

// Info 信息日志
func Info(args ...interface{}) {
	GetLogger().Info(args...)
}

// Infof 格式化信息日�?
func Infof(format string, args ...interface{}) {
	GetLogger().Infof(format, args...)
}

// Warn 警告日志
func Warn(args ...interface{}) {
	GetLogger().Warn(args...)
}

// Warnf 格式化警告日�?
func Warnf(format string, args ...interface{}) {
	GetLogger().Warnf(format, args...)
}

// Error 错误日志
func Error(args ...interface{}) {
	GetLogger().Error(args...)
}

// Errorf 格式化错误日�?
func Errorf(format string, args ...interface{}) {
	GetLogger().Errorf(format, args...)
}

// Fatal 致命错误日志
func Fatal(args ...interface{}) {
	GetLogger().Fatal(args...)
}

// Fatalf 格式化致命错误日�?
func Fatalf(format string, args ...interface{}) {
	GetLogger().Fatalf(format, args...)
}

// Panic panic日志
func Panic(args ...interface{}) {
	GetLogger().Panic(args...)
}

// Panicf 格式化panic日志
func Panicf(format string, args ...interface{}) {
	GetLogger().Panicf(format, args...)
}

// RequestLogger 请求日志中间�?
func RequestLogger() func(next func(c echo.Context) error) func(c echo.Context) error {
	return func(next func(c echo.Context) error) func(c echo.Context) error {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)

			duration := time.Since(start)

			fields := logrus.Fields{
				"method":     c.Request().Method,
				"uri":        c.Request().RequestURI,
				"status":     c.Response().Status,
				"duration":   duration.Milliseconds(),
				"ip":         c.RealIP(),
				"user_agent": c.Request().UserAgent(),
				"bytes_in":   c.Request().ContentLength,
				"bytes_out":  c.Response().Size,
			}

			// 添加请求ID
			if requestID := c.Response().Header().Get("X-Request-ID"); requestID != "" {
				fields["request_id"] = requestID
			}

			// 添加用户信息
			if user := c.Get("user"); user != nil {
				if userMap, ok := user.(map[string]interface{}); ok {
					if userID, exists := userMap["id"]; exists {
						fields["user_id"] = userID
					}
				}
			}

			// 根据状态码记录不同级别的日�?
			if c.Response().Status >= 500 {
				WithFields(fields).Error("Server error")
			} else if c.Response().Status >= 400 {
				WithFields(fields).Warn("Client error")
			} else {
				WithFields(fields).Info("Request completed")
			}

			return err
		}
	}
}

// StructuredLog 结构化日�?
type StructuredLog struct {
	Level     string                 `json:"level"`
	Timestamp string                 `json:"timestamp"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Stack     string                 `json:"stack,omitempty"`
}

// LogEvent 日志事件
type LogEvent struct {
	Type      string                 `json:"type"`
	Category  string                 `json:"category"`
	Action    string                 `json:"action"`
	UserID    string                 `json:"user_id,omitempty"`
	IP        string                 `json:"ip,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// LogUserAction 记录用户行为日志
func LogUserAction(userID, action string, data map[string]interface{}) {
	event := LogEvent{
		Type:      "user_action",
		Category:  "behavior",
		Action:    action,
		UserID:    userID,
		Data:      data,
		Timestamp: time.Now(),
	}

	WithFields(logrus.Fields{
		"event_type": event.Type,
		"category":   event.Category,
		"action":     event.Action,
		"user_id":    event.UserID,
		"data":       event.Data,
	}).Info("User action logged")
}

// LogSystemEvent 记录系统事件日志
func LogSystemEvent(category, action string, data map[string]interface{}) {
	event := LogEvent{
		Type:      "system_event",
		Category:  category,
		Action:    action,
		Data:      data,
		Timestamp: time.Now(),
	}

	WithFields(logrus.Fields{
		"event_type": event.Type,
		"category":   event.Category,
		"action":     event.Action,
		"data":       event.Data,
	}).Info("System event logged")
}

// LogSecurityEvent 记录安全事件日志
func LogSecurityEvent(action, userID, ip, userAgent string, data map[string]interface{}) {
	event := LogEvent{
		Type:      "security_event",
		Category:  "security",
		Action:    action,
		UserID:    userID,
		IP:        ip,
		UserAgent: userAgent,
		Data:      data,
		Timestamp: time.Now(),
	}

	WithFields(logrus.Fields{
		"event_type": event.Type,
		"category":   event.Category,
		"action":     event.Action,
		"user_id":    event.UserID,
		"ip":         event.IP,
		"user_agent": event.UserAgent,
		"data":       event.Data,
	}).Warn("Security event logged")
}

// GetCaller 获取调用者信�?
func GetCaller(skip int) string {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown"
	}

	fn := runtime.FuncForPC(pc)
	return fmt.Sprintf("%s:%d %s", filepath.Base(file), line, fn.Name())
}

