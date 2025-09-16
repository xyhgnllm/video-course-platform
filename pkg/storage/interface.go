package storage

import (
	"io"
	"time"
)

// StorageProvider 存储提供商接�?
type StorageProvider interface {
	// Upload 上传文件
	Upload(key string, reader io.Reader, contentType string) (*UploadResult, error)

	// Delete 删除文件
	Delete(key string) error

	// GetURL 获取文件访问URL
	GetURL(key string) string

	// GetSignedURL 获取带签名的临时访问URL
	GetSignedURL(key string, expiration time.Duration) (string, error)

	// Exists 检查文件是否存�?
	Exists(key string) (bool, error)

	// GetFileInfo 获取文件信息
	GetFileInfo(key string) (*FileInfo, error)

	// ListFiles 列出文件
	ListFiles(prefix string, limit int) ([]*FileInfo, error)
}

// UploadResult 上传结果
type UploadResult struct {
	Key      string `json:"key"`       // 文件键名
	URL      string `json:"url"`       // 访问URL
	CDNUrl   string `json:"cdn_url"`   // CDN URL
	Size     int64  `json:"size"`      // 文件大小
	ETag     string `json:"etag"`      // 文件ETag
	MimeType string `json:"mime_type"` // MIME类型
}

// FileInfo 文件信息
type FileInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ETag         string    `json:"etag"`
	ContentType  string    `json:"content_type"`
}

// UploadOptions 上传选项
type UploadOptions struct {
	ContentType     string            `json:"content_type"`
	CacheControl    string            `json:"cache_control"`
	ContentEncoding string            `json:"content_encoding"`
	Metadata        map[string]string `json:"metadata"`
	ACL             string            `json:"acl"` // 访问控制
}

// VideoProcessingOptions 视频处理选项
type VideoProcessingOptions struct {
	Quality     string   `json:"quality"`     // 视频质量
	Resolutions []string `json:"resolutions"` // 分辨率列�?
	Format      string   `json:"format"`      // 输出格式
	EnableHLS   bool     `json:"enable_hls"`  // 是否启用HLS
	Watermark   string   `json:"watermark"`   // 水印
}

