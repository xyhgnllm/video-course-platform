package middleware

import (
	"net/http"
	"strconv"

	"video-course-platform/pkg/permission"
	"video-course-platform/pkg/utils"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// PermissionMiddleware 权限中间件
type PermissionMiddleware struct {
	checker *permission.PermissionChecker
}

// NewPermissionMiddleware 创建权限中间件
func NewPermissionMiddleware(db *gorm.DB) *PermissionMiddleware {
	return &PermissionMiddleware{
		checker: permission.NewPermissionChecker(db),
	}
}

// RequireRole 要求特定角色的中间件
func (pm *PermissionMiddleware) RequireRole(roles ...permission.UserRole) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole := c.Get("user_role")
			if userRole == nil {
				return utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
			}

			role := permission.UserRole(userRole.(string))

			// 检查用户是否具有所需角色之一
			hasPermission := false
			for _, requiredRole := range roles {
				if pm.checker.HasRole(role, requiredRole) {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				return utils.ErrorResponse(c, http.StatusForbidden, "Insufficient permissions", nil)
			}

			return next(c)
		}
	}
}

// RequireCourseAccess 要求课程访问权限的中间件
func (pm *PermissionMiddleware) RequireCourseAccess() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 从路径参数获取课程ID
			courseIDStr := c.Param("course_id")
			if courseIDStr == "" {
				courseIDStr = c.Param("id")
			}

			if courseIDStr == "" {
				return utils.ErrorResponse(c, http.StatusBadRequest, "Course ID is required", nil)
			}

			courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
			if err != nil {
				return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
			}

			// 获取用户ID（可能为空，表示游客）
			var userID uint = 0
			if userIDValue := c.Get("user_id"); userIDValue != nil {
				userID = userIDValue.(uint)
			}

			// 检查课程访问权限
			canAccess, err := pm.checker.CanAccessCourse(userID, uint(courseID))
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Permission check failed", err)
			}

			if !canAccess {
				return utils.ErrorResponse(c, http.StatusForbidden, "Access denied to this course", nil)
			}

			// 将课程ID存储到context中供后续使用
			c.Set("course_id", uint(courseID))

			return next(c)
		}
	}
}

// RequireLessonAccess 要求课时访问权限的中间件
func (pm *PermissionMiddleware) RequireLessonAccess() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 从路径参数获取课时ID
			lessonIDStr := c.Param("lesson_id")
			if lessonIDStr == "" {
				lessonIDStr = c.Param("id")
			}

			if lessonIDStr == "" {
				return utils.ErrorResponse(c, http.StatusBadRequest, "Lesson ID is required", nil)
			}

			lessonID, err := strconv.ParseUint(lessonIDStr, 10, 32)
			if err != nil {
				return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid lesson ID", err)
			}

			// 获取用户ID（可能为空，表示游客）
			var userID uint = 0
			if userIDValue := c.Get("user_id"); userIDValue != nil {
				userID = userIDValue.(uint)
			}

			// 检查课时访问权限
			canAccess, watchDuration, err := pm.checker.CanAccessLesson(userID, uint(lessonID))
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Permission check failed", err)
			}

			if !canAccess {
				return utils.ErrorResponse(c, http.StatusForbidden, "Access denied to this lesson", nil)
			}

			// 将课时ID和观看时长限制存储到context中
			c.Set("lesson_id", uint(lessonID))
			c.Set("watch_duration", watchDuration) // -1表示无限制，其他值表示秒数

			return next(c)
		}
	}
}

// RequireAIAccess 要求AI助手访问权限的中间件
func (pm *PermissionMiddleware) RequireAIAccess() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID := c.Get("user_id")
			if userID == nil {
				return utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
			}

			// 检查AI助手访问权限
			canUse, err := pm.checker.CanUseAIAssistant(userID.(uint))
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Permission check failed", err)
			}

			if !canUse {
				return utils.ErrorResponse(c, http.StatusForbidden, "AI assistant access requires VIP membership or higher", nil)
			}

			return next(c)
		}
	}
}

// RequireContentManagement 要求内容管理权限的中间件
func (pm *PermissionMiddleware) RequireContentManagement() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID := c.Get("user_id")
			if userID == nil {
				return utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
			}

			// 检查内容管理权限
			canManage, err := pm.checker.CanManageContent(userID.(uint))
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Permission check failed", err)
			}

			if !canManage {
				return utils.ErrorResponse(c, http.StatusForbidden, "Content management requires instructor privileges or higher", nil)
			}

			return next(c)
		}
	}
}

// RequireAdminAccess 要求管理员权限的中间件
func (pm *PermissionMiddleware) RequireAdminAccess() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID := c.Get("user_id")
			if userID == nil {
				return utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
			}

			// 检查管理员权限
			canAccess, err := pm.checker.CanAccessAdmin(userID.(uint))
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Permission check failed", err)
			}

			if !canAccess {
				return utils.ErrorResponse(c, http.StatusForbidden, "Admin access required", nil)
			}

			return next(c)
		}
	}
}

// OptionalAuth 可选认证中间件（支持游客访问）
func OptionalAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 尝试获取JWT token，但不强制要求
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				// 如果有token，尝试验证
				_, err := extractTokenFromHeader(authHeader)
				if err == nil {
					// 这里需要调用JWT验证逻辑
					// 暂时跳过，实际使用时需要集成JWT验证
				}
			}

			// 无论是否有token都继续执行
			return next(c)
		}
	}
}

// extractTokenFromHeader 从Authorization头中提取token
func extractTokenFromHeader(authHeader string) (string, error) {
	const bearerPrefix = "Bearer "
	if len(authHeader) < len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		return "", echo.NewHTTPError(http.StatusBadRequest, "Invalid authorization header format")
	}
	return authHeader[len(bearerPrefix):], nil
}
