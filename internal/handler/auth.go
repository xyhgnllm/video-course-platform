package handler

import (
	"net/http"
	"time"

	"video-course-platform/internal/models"
	"video-course-platform/pkg/auth"
	"video-course-platform/pkg/utils"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	db *gorm.DB
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

// Register 用户注册
func (h *AuthHandler) Register(c echo.Context) error {
	var req struct {
		Phone      string `json:"phone" validate:"required,min=11,max=11"`
		RabbitCode string `json:"rabbit_code" validate:"required,min=3,max=50"`
		Password   string `json:"password" validate:"required,min=6"`
		Username   string `json:"username" validate:"omitempty,min=2,max=50"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查红兔码是否已被其他手机号绑定
	var existingUser models.User
	if err := h.db.Where("rabbit_code = ?", req.RabbitCode).First(&existingUser).Error; err == nil {
		if existingUser.Phone != req.Phone {
			return utils.ErrorResponse(c, http.StatusConflict, "Rabbit code is already bound to another phone number", nil)
		}
		return utils.ErrorResponse(c, http.StatusConflict, "User already exists", nil)
	}

	// 检查手机号是否已注册
	if err := h.db.Where("phone = ?", req.Phone).First(&existingUser).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Phone number already registered", nil)
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
	}

	// 创建用户
	user := &models.User{
		Phone:        req.Phone,
		RabbitCode:   req.RabbitCode,
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		Role:         "registered", // 默认为注册用户
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.db.Create(user).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err)
	}

	// 生成JWT令牌
	token, err := auth.GenerateTokenWithDetails(user.ID, user.Username, user.Role, user.RabbitCode)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err)
	}

	response := map[string]interface{}{
		"user": map[string]interface{}{
			"id":          user.ID,
			"phone":       user.Phone,
			"rabbit_code": user.RabbitCode,
			"username":    user.Username,
			"role":        user.Role,
		},
		"token": token,
	}

	return utils.SuccessResponse(c, "User registered successfully", response)
}

// Login 用户登录
func (h *AuthHandler) Login(c echo.Context) error {
	var req struct {
		Login    string `json:"login" validate:"required"` // 支持手机号或红兔码登录
		Password string `json:"password" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 查找用户（支持手机号或红兔码登录）
	var user models.User
	if err := h.db.Where("phone = ? OR rabbit_code = ?", req.Login, req.Login).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 检查用户是否激活
	if !user.IsActive() {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Account is deactivated", nil)
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", nil)
	}

	// 更新最后登录时间
	user.UpdateLastLogin()
	h.db.Save(&user)

	// 生成JWT令牌
	token, err := auth.GenerateTokenWithDetails(user.ID, user.Username, user.Role, user.RabbitCode)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err)
	}

	response := map[string]interface{}{
		"user": map[string]interface{}{
			"id":          user.ID,
			"phone":       user.Phone,
			"rabbit_code": user.RabbitCode,
			"username":    user.Username,
			"role":        user.Role,
		},
		"token": token,
	}

	return utils.SuccessResponse(c, "Login successful", response)
}

// RefreshToken 刷新令牌
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	username := c.Get("username").(string)
	userRole := c.Get("user_role").(string)
	rabbitCode := c.Get("rabbit_code").(string)

	// 生成新的JWT令牌
	token, err := auth.GenerateTokenWithDetails(userID, username, userRole, rabbitCode)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err)
	}

	response := map[string]interface{}{
		"token": token,
	}

	return utils.SuccessResponse(c, "Token refreshed successfully", response)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c echo.Context) error {
	// 在实际应用中，这里可以将令牌加入黑名单
	// 目前只是返回成功响应
	return utils.SuccessResponse(c, "Logout successful", nil)
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		OldPassword string `json:"old_password" validate:"required"`
		NewPassword string `json:"new_password" validate:"required,min=6"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 查找用户
	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid old password", nil)
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
	}

	// 更新密码
	user.PasswordHash = string(hashedPassword)
	user.UpdatedAt = time.Now()
	if err := h.db.Save(&user).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update password", err)
	}

	return utils.SuccessResponse(c, "Password changed successfully", nil)
}

// GetProfile 获取用户资料
func (h *AuthHandler) GetProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	response := map[string]interface{}{
		"id":          user.ID,
		"phone":       user.Phone,
		"rabbit_code": user.RabbitCode,
		"username":    user.Username,
		"email":       user.Email,
		"avatar_url":  user.AvatarURL,
		"role":        user.Role,
		"status":      user.Status,
		"created_at":  user.CreatedAt,
	}

	return utils.SuccessResponse(c, "Profile retrieved successfully", response)
}

// UpdateProfile 更新用户资料
func (h *AuthHandler) UpdateProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		Username  string `json:"username" validate:"omitempty,min=2,max=50"`
		Email     string `json:"email" validate:"omitempty,email"`
		AvatarURL string `json:"avatar_url" validate:"omitempty,url"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 查找用户
	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 检查邮箱是否已被其他用户使用
	if req.Email != "" && req.Email != user.Email {
		var existingUser models.User
		if err := h.db.Where("email = ? AND id != ?", req.Email, userID).First(&existingUser).Error; err == nil {
			return utils.ErrorResponse(c, http.StatusConflict, "Email already exists", nil)
		}
	}

	// 更新字段
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}

	user.UpdatedAt = time.Now()

	if err := h.db.Save(&user).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update profile", err)
	}

	response := map[string]interface{}{
		"id":          user.ID,
		"phone":       user.Phone,
		"rabbit_code": user.RabbitCode,
		"username":    user.Username,
		"email":       user.Email,
		"avatar_url":  user.AvatarURL,
		"role":        user.Role,
		"status":      user.Status,
	}

	return utils.SuccessResponse(c, "Profile updated successfully", response)
}
