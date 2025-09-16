package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// CacheConfig 缓存配置
type CacheConfig struct {
	// 缓存存储
	Store CacheStore
	// 默认过期时间
	DefaultExpiration time.Duration
	// 键生成函�?
	KeyGenerator func(c echo.Context) string
	// 跳过函数
	Skipper func(c echo.Context) bool
	// 缓存条件函数
	CacheCondition func(c echo.Context) bool
}

// CacheStore 缓存存储接口
type CacheStore interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, expiration time.Duration) error
	Delete(key string) error
	Exists(key string) bool
}

// MemoryCacheStore 内存缓存存储
type MemoryCacheStore struct {
	data map[string]*cacheEntry
}

type cacheEntry struct {
	value     []byte
	expiresAt time.Time
}

// NewMemoryCacheStore 创建内存缓存存储
func NewMemoryCacheStore() *MemoryCacheStore {
	return &MemoryCacheStore{
		data: make(map[string]*cacheEntry),
	}
}

func (s *MemoryCacheStore) Get(key string) ([]byte, error) {
	entry, exists := s.data[key]
	if !exists {
		return nil, fmt.Errorf("key not found")
	}

	if time.Now().After(entry.expiresAt) {
		delete(s.data, key)
		return nil, fmt.Errorf("key expired")
	}

	return entry.value, nil
}

func (s *MemoryCacheStore) Set(key string, value []byte, expiration time.Duration) error {
	s.data[key] = &cacheEntry{
		value:     value,
		expiresAt: time.Now().Add(expiration),
	}
	return nil
}

func (s *MemoryCacheStore) Delete(key string) error {
	delete(s.data, key)
	return nil
}

func (s *MemoryCacheStore) Exists(key string) bool {
	entry, exists := s.data[key]
	if !exists {
		return false
	}

	if time.Now().After(entry.expiresAt) {
		delete(s.data, key)
		return false
	}

	return true
}

// DefaultCacheConfig 默认缓存配置
func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		Store:             NewMemoryCacheStore(),
		DefaultExpiration: 5 * time.Minute,
		KeyGenerator: func(c echo.Context) string {
			return generateCacheKey(c)
		},
		Skipper: func(c echo.Context) bool {
			// 跳过非GET请求
			return c.Request().Method != http.MethodGet
		},
		CacheCondition: func(c echo.Context) bool {
			// 只缓存成功的响应
			return c.Response().Status == http.StatusOK
		},
	}
}

// Cache 缓存中间�?
func Cache(config CacheConfig) echo.MiddlewareFunc {
	if config.Store == nil {
		config.Store = DefaultCacheConfig().Store
	}
	if config.KeyGenerator == nil {
		config.KeyGenerator = DefaultCacheConfig().KeyGenerator
	}
	if config.Skipper == nil {
		config.Skipper = DefaultCacheConfig().Skipper
	}
	if config.CacheCondition == nil {
		config.CacheCondition = DefaultCacheConfig().CacheCondition
	}
	if config.DefaultExpiration == 0 {
		config.DefaultExpiration = DefaultCacheConfig().DefaultExpiration
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.Skipper(c) {
				return next(c)
			}

			key := config.KeyGenerator(c)

			// 尝试从缓存获�?
			if cached, err := config.Store.Get(key); err == nil {
				var response CachedResponse
				if err := json.Unmarshal(cached, &response); err == nil {
					// 设置响应�?
					for k, v := range response.Headers {
						c.Response().Header().Set(k, v)
					}
					c.Response().Header().Set("X-Cache", "HIT")
					return c.Blob(response.StatusCode, response.ContentType, response.Body)
				}
			}

			// 执行请求
			err := next(c)
			if err != nil {
				return err
			}

			// 检查是否应该缓�?
			if config.CacheCondition(c) {
				response := CachedResponse{
					StatusCode:  c.Response().Status,
					ContentType: c.Response().Header().Get("Content-Type"),
					Headers:     make(map[string]string),
					Body:        c.Response().Writer.(*echo.Response).Writer.(*responseWriter).body,
				}

				// 复制响应�?
				for k, v := range c.Response().Header() {
					if len(v) > 0 {
						response.Headers[k] = v[0]
					}
				}

				// 缓存响应
				if data, err := json.Marshal(response); err == nil {
					config.Store.Set(key, data, config.DefaultExpiration)
				}
			}

			c.Response().Header().Set("X-Cache", "MISS")
			return nil
		}
	}
}

// CachedResponse 缓存的响�?
type CachedResponse struct {
	StatusCode  int               `json:"status_code"`
	ContentType string            `json:"content_type"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body"`
}

// generateCacheKey 生成缓存�?
func generateCacheKey(c echo.Context) string {
	req := c.Request()

	// 构建键字符串
	keyParts := []string{
		req.Method,
		req.URL.Path,
		req.URL.RawQuery,
	}

	// 添加相关的请求头
	if accept := req.Header.Get("Accept"); accept != "" {
		keyParts = append(keyParts, "Accept:"+accept)
	}
	if acceptLang := req.Header.Get("Accept-Language"); acceptLang != "" {
		keyParts = append(keyParts, "Accept-Language:"+acceptLang)
	}

	keyString := strings.Join(keyParts, "|")

	// 生成MD5哈希
	hash := md5.Sum([]byte(keyString))
	return hex.EncodeToString(hash[:])
}

// responseWriter 响应写入器包�?
type responseWriter struct {
	http.ResponseWriter
	body []byte
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body = append(w.body, b...)
	return w.ResponseWriter.Write(b)
}

// ETag ETag缓存中间�?
func ETag() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 执行请求
			err := next(c)
			if err != nil {
				return err
			}

			// 只处理成功的GET请求
			if c.Request().Method != http.MethodGet || c.Response().Status != http.StatusOK {
				return nil
			}

			// 生成ETag
			body := c.Response().Writer.(*echo.Response).Writer.(*responseWriter).body
			if len(body) > 0 {
				hash := md5.Sum(body)
				etag := `"` + hex.EncodeToString(hash[:]) + `"`

				c.Response().Header().Set("ETag", etag)

				// 检查If-None-Match�?
				if match := c.Request().Header.Get("If-None-Match"); match != "" {
					if match == etag {
						return c.NoContent(http.StatusNotModified)
					}
				}
			}

			return nil
		}
	}
}

// LastModified Last-Modified缓存中间�?
func LastModified(getLastModified func(c echo.Context) time.Time) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Method != http.MethodGet {
				return next(c)
			}

			lastModified := getLastModified(c)
			if !lastModified.IsZero() {
				c.Response().Header().Set("Last-Modified", lastModified.UTC().Format(http.TimeFormat))

				// 检查If-Modified-Since�?
				if modifiedSince := c.Request().Header.Get("If-Modified-Since"); modifiedSince != "" {
					if t, err := time.Parse(http.TimeFormat, modifiedSince); err == nil {
						if lastModified.Before(t.Add(time.Second)) {
							return c.NoContent(http.StatusNotModified)
						}
					}
				}
			}

			return next(c)
		}
	}
}

// CacheControl 缓存控制中间�?
func CacheControl(maxAge time.Duration, public bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)
			if err != nil {
				return err
			}

			if c.Response().Status == http.StatusOK {
				cacheControl := fmt.Sprintf("max-age=%d", int(maxAge.Seconds()))
				if public {
					cacheControl = "public, " + cacheControl
				} else {
					cacheControl = "private, " + cacheControl
				}
				c.Response().Header().Set("Cache-Control", cacheControl)
			}

			return nil
		}
	}
}

// NoCache 禁用缓存中间�?
func NoCache() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Response().Header().Set("Pragma", "no-cache")
			c.Response().Header().Set("Expires", "0")
			return next(c)
		}
	}
}

