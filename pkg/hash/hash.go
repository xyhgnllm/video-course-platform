package hash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// HashConfig Argon2配置
type HashConfig struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// DefaultHashConfig 默认哈希配置
var DefaultHashConfig = &HashConfig{
	Memory:      64 * 1024, // 64 MB
	Iterations:  3,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

// PasswordHasher 密码哈希�?
type PasswordHasher struct {
	config *HashConfig
}

// NewPasswordHasher 创建密码哈希�?
func NewPasswordHasher(config *HashConfig) *PasswordHasher {
	if config == nil {
		config = DefaultHashConfig
	}
	return &PasswordHasher{config: config}
}

// HashPassword 哈希密码
func (h *PasswordHasher) HashPassword(password string) (string, error) {
	// 生成随机�?
	salt, err := h.generateRandomBytes(h.config.SaltLength)
	if err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// 使用Argon2id哈希密码
	hash := argon2.IDKey([]byte(password), salt, h.config.Iterations, h.config.Memory, h.config.Parallelism, h.config.KeyLength)

	// 编码为base64字符�?
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// 格式: $argon2id$v=19$m=65536,t=3,p=2$salt$hash
	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.config.Memory, h.config.Iterations, h.config.Parallelism, b64Salt, b64Hash)

	return encodedHash, nil
}

// VerifyPassword 验证密码
func (h *PasswordHasher) VerifyPassword(password, encodedHash string) (bool, error) {
	// 解析编码的哈�?
	config, salt, hash, err := h.decodeHash(encodedHash)
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	// 使用相同参数哈希提供的密�?
	otherHash := argon2.IDKey([]byte(password), salt, config.Iterations, config.Memory, config.Parallelism, config.KeyLength)

	// 使用constant-time比较防止时序攻击
	return subtle.ConstantTimeCompare(hash, otherHash) == 1, nil
}

// generateRandomBytes 生成随机字节
func (h *PasswordHasher) generateRandomBytes(n uint32) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// decodeHash 解码哈希字符�?
func (h *PasswordHasher) decodeHash(encodedHash string) (*HashConfig, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return nil, nil, nil, errors.New("invalid hash format")
	}

	if parts[1] != "argon2id" {
		return nil, nil, nil, errors.New("unsupported hash algorithm")
	}

	var version int
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid version: %w", err)
	}

	if version != argon2.Version {
		return nil, nil, nil, errors.New("incompatible version")
	}

	config := &HashConfig{}
	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &config.Memory, &config.Iterations, &config.Parallelism)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid parameters: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid salt: %w", err)
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid hash: %w", err)
	}

	config.SaltLength = uint32(len(salt))
	config.KeyLength = uint32(len(hash))

	return config, salt, hash, nil
}

// DefaultHasher 默认哈希器实�?
var DefaultHasher = NewPasswordHasher(nil)

// HashPassword 使用默认配置哈希密码
func HashPassword(password string) (string, error) {
	return DefaultHasher.HashPassword(password)
}

// VerifyPassword 使用默认配置验证密码
func VerifyPassword(password, hash string) (bool, error) {
	return DefaultHasher.VerifyPassword(password, hash)
}

