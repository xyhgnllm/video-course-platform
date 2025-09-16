package storage

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OSSProvider 阿里云OSS存储提供�?
type OSSProvider struct {
	client    *oss.Client
	bucket    *oss.Bucket
	cdnDomain string
	useHTTPS  bool
}

// NewOSSProvider 创建OSS存储提供�?
func NewOSSProvider(endpoint, accessKeyID, accessKeySecret, bucketName, cdnDomain string, useHTTPS bool) (*OSSProvider, error) {
	client, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("创建OSS客户端失�? %w", err)
	}

	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("获取OSS存储桶失�? %w", err)
	}

	return &OSSProvider{
		client:    client,
		bucket:    bucket,
		cdnDomain: cdnDomain,
		useHTTPS:  useHTTPS,
	}, nil
}

// Upload 上传文件到OSS
func (p *OSSProvider) Upload(key string, reader io.Reader, contentType string) (*UploadResult, error) {
	options := []oss.Option{
		oss.ContentType(contentType),
		oss.CacheControl("max-age=31536000"), // 缓存1�?
	}

	// 根据文件类型设置不同的缓存策�?
	if strings.HasPrefix(contentType, "video/") {
		options = append(options, oss.CacheControl("max-age=86400")) // 视频文件缓存1�?
	} else if strings.HasPrefix(contentType, "image/") {
		options = append(options, oss.CacheControl("max-age=604800")) // 图片缓存1�?
	}

	err := p.bucket.PutObject(key, reader, options...)
	if err != nil {
		return nil, fmt.Errorf("上传文件到OSS失败: %w", err)
	}

	// 获取文件信息
	info, err := p.bucket.GetObjectMeta(key)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	result := &UploadResult{
		Key:      key,
		URL:      p.GetURL(key),
		CDNUrl:   p.getCDNURL(key),
		ETag:     info.Get("ETag"),
		MimeType: contentType,
	}

	// 尝试获取文件大小
	if sizeStr := info.Get("Content-Length"); sizeStr != "" {
		if size, err := parseSize(sizeStr); err == nil {
			result.Size = size
		}
	}

	return result, nil
}

// Delete 删除文件
func (p *OSSProvider) Delete(key string) error {
	err := p.bucket.DeleteObject(key)
	if err != nil {
		return fmt.Errorf("删除OSS文件失败: %w", err)
	}
	return nil
}

// GetURL 获取文件访问URL
func (p *OSSProvider) GetURL(key string) string {
	protocol := "http"
	if p.useHTTPS {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s.%s/%s", protocol, p.bucket.BucketName, p.client.Config.Endpoint, key)
}

// getCDNURL 获取CDN URL
func (p *OSSProvider) getCDNURL(key string) string {
	if p.cdnDomain == "" {
		return p.GetURL(key)
	}

	protocol := "http"
	if p.useHTTPS {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s/%s", protocol, p.cdnDomain, key)
}

// GetSignedURL 获取带签名的临时访问URL
func (p *OSSProvider) GetSignedURL(key string, expiration time.Duration) (string, error) {
	signedURL, err := p.bucket.SignURL(key, oss.HTTPGet, int64(expiration.Seconds()))
	if err != nil {
		return "", fmt.Errorf("生成签名URL失败: %w", err)
	}
	return signedURL, nil
}

// Exists 检查文件是否存�?
func (p *OSSProvider) Exists(key string) (bool, error) {
	exists, err := p.bucket.IsObjectExist(key)
	if err != nil {
		return false, fmt.Errorf("检查文件存在性失�? %w", err)
	}
	return exists, nil
}

// GetFileInfo 获取文件信息
func (p *OSSProvider) GetFileInfo(key string) (*FileInfo, error) {
	info, err := p.bucket.GetObjectMeta(key)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	fileInfo := &FileInfo{
		Key:         key,
		ETag:        info.Get("ETag"),
		ContentType: info.Get("Content-Type"),
	}

	// 解析文件大小
	if sizeStr := info.Get("Content-Length"); sizeStr != "" {
		if size, err := parseSize(sizeStr); err == nil {
			fileInfo.Size = size
		}
	}

	// 解析最后修改时�?
	if modifiedStr := info.Get("Last-Modified"); modifiedStr != "" {
		if modified, err := time.Parse(time.RFC1123, modifiedStr); err == nil {
			fileInfo.LastModified = modified
		}
	}

	return fileInfo, nil
}

// ListFiles 列出文件
func (p *OSSProvider) ListFiles(prefix string, limit int) ([]*FileInfo, error) {
	options := []oss.Option{
		oss.Prefix(prefix),
		oss.MaxKeys(limit),
	}

	result, err := p.bucket.ListObjects(options...)
	if err != nil {
		return nil, fmt.Errorf("列出文件失败: %w", err)
	}

	var files []*FileInfo
	for _, obj := range result.Objects {
		files = append(files, &FileInfo{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ETag:         obj.ETag,
		})
	}

	return files, nil
}

func parseSize(sizeStr string) (int64, error) {
	// 简单的大小解析实现
	// 实际实现中应该使用更完善的解析逻辑
	return 0, nil
}

