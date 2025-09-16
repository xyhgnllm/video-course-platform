package storage

import (
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"video-course-platform/internal/config"
)

// Manager 存储管理�?
type Manager struct {
	provider StorageProvider
	config   *config.StorageConfig
}

// NewManager 创建存储管理�?
func NewManager(cfg *config.StorageConfig) (*Manager, error) {
	var provider StorageProvider
	var err error

	switch strings.ToLower(cfg.Provider) {
	case "oss":
		provider, err = NewOSSProvider(
			cfg.Endpoint,
			cfg.AccessKeyID,
			cfg.AccessKeySecret,
			cfg.Bucket,
			cfg.CDNDomain,
			cfg.UseHTTPS,
		)
	case "cos":
		// TODO: 实现腾讯云COS支持
		return nil, fmt.Errorf("腾讯云COS暂未实现")
	case "s3":
		// TODO: 实现AWS S3支持
		return nil, fmt.Errorf("AWS S3暂未实现")
	default:
		return nil, fmt.Errorf("不支持的存储提供�? %s", cfg.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("创建存储提供商失�? %w", err)
	}

	return &Manager{
		provider: provider,
		config:   cfg,
	}, nil
}

// UploadFile 上传文件
func (m *Manager) UploadFile(key string, reader io.Reader, filename string) (*UploadResult, error) {
	// 验证文件类型
	if !m.isAllowedFileType(filename) {
		return nil, fmt.Errorf("不支持的文件类型: %s", filepath.Ext(filename))
	}

	// 获取MIME类型
	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// 生成存储键名
	storageKey := m.generateStorageKey(key, filename)

	return m.provider.Upload(storageKey, reader, contentType)
}

// UploadVideo 上传视频文件
func (m *Manager) UploadVideo(key string, reader io.Reader, filename string) (*UploadResult, error) {
	// 验证是否为视频文�?
	ext := strings.ToLower(filepath.Ext(filename))
	if !isVideoFile(ext) {
		return nil, fmt.Errorf("不是有效的视频文�? %s", ext)
	}

	// 生成视频存储路径
	videoKey := fmt.Sprintf("videos/%s", key)

	return m.UploadFile(videoKey, reader, filename)
}

// UploadImage 上传图片文件
func (m *Manager) UploadImage(key string, reader io.Reader, filename string) (*UploadResult, error) {
	// 验证是否为图片文�?
	ext := strings.ToLower(filepath.Ext(filename))
	if !isImageFile(ext) {
		return nil, fmt.Errorf("不是有效的图片文�? %s", ext)
	}

	// 生成图片存储路径
	imageKey := fmt.Sprintf("images/%s", key)

	return m.UploadFile(imageKey, reader, filename)
}

// UploadDocument 上传文档文件
func (m *Manager) UploadDocument(key string, reader io.Reader, filename string) (*UploadResult, error) {
	// 验证是否为文档文�?
	ext := strings.ToLower(filepath.Ext(filename))
	if !isDocumentFile(ext) {
		return nil, fmt.Errorf("不是有效的文档文�? %s", ext)
	}

	// 生成文档存储路径
	docKey := fmt.Sprintf("documents/%s", key)

	return m.UploadFile(docKey, reader, filename)
}

// DeleteFile 删除文件
func (m *Manager) DeleteFile(key string) error {
	return m.provider.Delete(key)
}

// GetFileURL 获取文件URL
func (m *Manager) GetFileURL(key string) string {
	return m.provider.GetURL(key)
}

// GetSignedURL 获取带签名的临时URL
func (m *Manager) GetSignedURL(key string, expiration time.Duration) (string, error) {
	return m.provider.GetSignedURL(key, expiration)
}

// GetVideoPlayURL 获取视频播放URL
func (m *Manager) GetVideoPlayURL(key string, userID int64) (string, error) {
	// 为视频生成带权限验证的播放URL
	// 这里可以添加用户权限验证逻辑

	// 生成临时访问URL，有效期1小时
	return m.provider.GetSignedURL(key, time.Hour)
}

// ProcessVideo 处理视频文件（转码、生成HLS等）
func (m *Manager) ProcessVideo(key string, options *VideoProcessingOptions) error {
	// TODO: 实现视频处理逻辑
	// 1. 视频转码
	// 2. 生成不同分辨率版�?
	// 3. 生成HLS切片
	// 4. 添加水印

	return fmt.Errorf("视频处理功能暂未实现")
}

// generateStorageKey 生成存储键名
func (m *Manager) generateStorageKey(key, filename string) string {
	ext := filepath.Ext(filename)
	timestamp := time.Now().Unix()

	if key == "" {
		return fmt.Sprintf("%d%s", timestamp, ext)
	}

	return fmt.Sprintf("%s_%d%s", key, timestamp, ext)
}

// isAllowedFileType 检查是否为允许的文件类�?
func (m *Manager) isAllowedFileType(filename string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))

	for _, allowedType := range m.config.AllowedTypes {
		if ext == allowedType {
			return true
		}
	}

	return false
}

// isVideoFile 检查是否为视频文件
func isVideoFile(ext string) bool {
	videoExts := []string{".mp4", ".avi", ".mov", ".wmv", ".flv", ".webm", ".m4v"}
	for _, videoExt := range videoExts {
		if ext == videoExt {
			return true
		}
	}
	return false
}

// isImageFile 检查是否为图片文件
func isImageFile(ext string) bool {
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	for _, imageExt := range imageExts {
		if ext == imageExt {
			return true
		}
	}
	return false
}

// isDocumentFile 检查是否为文档文件
func isDocumentFile(ext string) bool {
	docExts := []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt"}
	for _, docExt := range docExts {
		if ext == docExt {
			return true
		}
	}
	return false
}

