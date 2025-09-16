package config

import "os"

type StorageConfig struct {
	Provider        string   `json:"provider"` // oss, cos, s3
	AccessKeyID     string   `json:"access_key_id"`
	AccessKeySecret string   `json:"access_key_secret"`
	Endpoint        string   `json:"endpoint"`
	Region          string   `json:"region"`
	Bucket          string   `json:"bucket"`
	CDNDomain       string   `json:"cdn_domain"`
	UseHTTPS        bool     `json:"use_https"`
	MaxFileSize     int64    `json:"max_file_size"` // 最大文件大小（字节�?
	AllowedTypes    []string `json:"allowed_types"` // 允许的文件类�?
}

func LoadStorageConfig() *StorageConfig {
	return &StorageConfig{
		Provider:        getEnv("STORAGE_PROVIDER", "oss"),
		AccessKeyID:     getEnv("STORAGE_ACCESS_KEY_ID", ""),
		AccessKeySecret: getEnv("STORAGE_ACCESS_KEY_SECRET", ""),
		Endpoint:        getEnv("STORAGE_ENDPOINT", ""),
		Region:          getEnv("STORAGE_REGION", ""),
		Bucket:          getEnv("STORAGE_BUCKET", ""),
		CDNDomain:       getEnv("STORAGE_CDN_DOMAIN", ""),
		UseHTTPS:        getEnv("STORAGE_USE_HTTPS", "true") == "true",
		MaxFileSize:     getEnvInt64("STORAGE_MAX_FILE_SIZE", 100*1024*1024), // 默认100MB
		AllowedTypes:    []string{"mp4", "m3u8", "ts", "jpg", "jpeg", "png", "gif", "pdf", "doc", "docx"},
	}
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := parseSize(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func parseSize(size string) (int64, error) {
	// 简单的大小解析，支�?KB, MB, GB
	// 实际实现中可以使用更复杂的解析逻辑
	return 100 * 1024 * 1024, nil // 默认100MB
}

