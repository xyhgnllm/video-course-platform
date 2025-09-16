package handler

import (
	"net/http"
	"strconv"
	"time"

	"video-course-platform/internal/models"
	"video-course-platform/pkg/utils"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// UserSimpleHandler 简化的用户处理器
type UserSimpleHandler struct {
	db *gorm.DB
}

// NewUserSimpleHandler 创建简化的用户处理器
func NewUserSimpleHandler(db *gorm.DB) *UserSimpleHandler {
	return &UserSimpleHandler{db: db}
}

// GetProfile 获取用户资料
func (h *UserSimpleHandler) GetProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	profile := map[string]interface{}{
		"id":            user.ID,
		"username":      user.Username,
		"email":         user.Email,
		"role":          user.Role,
		"avatar_url":    user.AvatarURL,
		"status":        user.Status,
		"last_login_at": user.LastLoginAt,
		"created_at":    user.CreatedAt,
	}

	return utils.SuccessResponse(c, "Profile retrieved successfully", profile)
}

// UpdateProfile 更新用户资料
func (h *UserSimpleHandler) UpdateProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		Username  string `json:"username" validate:"omitempty,min=3,max=50"`
		AvatarURL string `json:"avatar_url" validate:"omitempty,url"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 更新字段
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}

	user.UpdatedAt = time.Now()

	if err := h.db.Save(&user).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update profile", err)
	}

	profile := map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"role":       user.Role,
		"avatar_url": user.AvatarURL,
		"status":     user.Status,
		"updated_at": user.UpdatedAt,
	}

	return utils.SuccessResponse(c, "Profile updated successfully", profile)
}

// GetUsers 获取用户列表（管理员功能）
func (h *UserSimpleHandler) GetUsers(c echo.Context) error {
	userRole := c.Get("user_role").(string)
	if userRole != "admin" {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var users []models.User
	var total int64

	query := h.db.Model(&models.User{})

	// 角色过滤
	if role := c.QueryParam("role"); role != "" {
		query = query.Where("role = ?", role)
	}

	// 状态过滤
	if status := c.QueryParam("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	query.Count(&total)

	// 获取用户列表
	if err := query.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get users", err)
	}

	// 构建响应数据
	var userList []map[string]interface{}
	for _, user := range users {
		userList = append(userList, map[string]interface{}{
			"id":            user.ID,
			"username":      user.Username,
			"email":         user.Email,
			"role":          user.Role,
			"avatar_url":    user.AvatarURL,
			"status":        user.Status,
			"last_login_at": user.LastLoginAt,
			"created_at":    user.CreatedAt,
		})
	}

	response := map[string]interface{}{
		"users": userList,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	}

	return utils.SuccessResponse(c, "Users retrieved successfully", response)
}

// UpdateUserStatus 更新用户状态（管理员功能）
func (h *UserSimpleHandler) UpdateUserStatus(c echo.Context) error {
	userRole := c.Get("user_role").(string)
	if userRole != "admin" {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
	}

	var req struct {
		Status string `json:"status" validate:"required,oneof=active inactive suspended"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	var user models.User
	if err := h.db.First(&user, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	user.Status = req.Status
	user.UpdatedAt = time.Now()

	if err := h.db.Save(&user).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user status", err)
	}

	return utils.SuccessResponse(c, "User status updated successfully", map[string]interface{}{
		"id":     user.ID,
		"status": user.Status,
	})
}
