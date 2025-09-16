package auth

import (
	"time"
	"video-course-platform/pkg/jwt"
)

var jwtManager *jwt.JWTManager

// InitJWT 初始化JWT管理器
func InitJWT(secretKey string) {
	jwtManager = jwt.NewJWTManager(secretKey, 24*time.Hour)
}

// GenerateToken 生成JWT令牌
func GenerateToken(userID uint, role string) (string, error) {
	if jwtManager == nil {
		InitJWT("default-secret-key")
	}
	return jwtManager.GenerateToken(userID, "", role, "")
}

// GenerateTokenWithDetails 生成包含详细信息的JWT令牌
func GenerateTokenWithDetails(userID uint, username, role, rabbitCode string) (string, error) {
	if jwtManager == nil {
		InitJWT("default-secret-key")
	}
	return jwtManager.GenerateToken(userID, username, role, rabbitCode)
}

// ValidateToken 验证JWT令牌
func ValidateToken(tokenString string) (*jwt.Claims, error) {
	if jwtManager == nil {
		InitJWT("default-secret-key")
	}
	return jwtManager.ValidateToken(tokenString)
}

// RefreshToken 刷新JWT令牌
func RefreshToken(tokenString string) (string, error) {
	if jwtManager == nil {
		InitJWT("default-secret-key")
	}
	return jwtManager.RefreshToken(tokenString)
}

// ExtractTokenFromHeader 从Authorization头中提取令牌
func ExtractTokenFromHeader(authHeader string) (string, error) {
	return jwt.ExtractTokenFromHeader(authHeader)
}
