package middleware

import (
	"net/http"

	"video-course-platform/pkg/auth"

	"github.com/labstack/echo/v4"
)

// JWTAuth JWT认证中间件
func JWTAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 获取Authorization头
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Authorization header is required",
				})
			}

			// 提取token
			tokenString, err := auth.ExtractTokenFromHeader(authHeader)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid authorization header format",
				})
			}

			// 验证token
			claims, err := auth.ValidateToken(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid or expired token",
				})
			}

			// 将用户信息存储到context中
			c.Set("user_id", claims.UserID)
			c.Set("user_role", claims.Role)
			c.Set("username", claims.Username)

			return next(c)
		}
	}
}

// OptionalJWTAuth 可选的JWT认证中间件
func OptionalJWTAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 获取Authorization头
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				// 提取token
				tokenString, err := auth.ExtractTokenFromHeader(authHeader)
				if err == nil {
					// 验证token
					claims, err := auth.ValidateToken(tokenString)
					if err == nil {
						// 将用户信息存储到context中
						c.Set("user_id", claims.UserID)
						c.Set("user_role", claims.Role)
						c.Set("username", claims.Username)
					}
				}
			}

			return next(c)
		}
	}
}

// RequireRole 要求特定角色的中间件
func RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole := c.Get("user_role")
			if userRole == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Authentication required",
				})
			}

			role := userRole.(string)
			for _, requiredRole := range roles {
				if role == requiredRole {
					return next(c)
				}
			}

			return c.JSON(http.StatusForbidden, map[string]string{
				"error": "Insufficient permissions",
			})
		}
	}
}
