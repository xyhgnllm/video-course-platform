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

// UserTagSimpleHandler 简化的用户标签处理器
type UserTagSimpleHandler struct {
	db *gorm.DB
}

// NewUserTagSimpleHandler 创建简化的用户标签处理器
func NewUserTagSimpleHandler(db *gorm.DB) *UserTagSimpleHandler {
	return &UserTagSimpleHandler{db: db}
}

// CreateUserTag 创建用户标签
func (h *UserTagSimpleHandler) CreateUserTag(c echo.Context) error {
	var req struct {
		Name        string `json:"name" validate:"required,max=50"`
		Description string `json:"description" validate:"omitempty,max=200"`
		Color       string `json:"color" validate:"omitempty"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	userTag := &models.UserTag{
		Name:        req.Name,
		Description: req.Description,
		Color:       req.Color,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.db.Create(userTag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user tag", err)
	}

	return utils.SuccessResponse(c, "User tag created successfully", userTag)
}

// GetUserTags 获取用户标签列表
func (h *UserTagSimpleHandler) GetUserTags(c echo.Context) error {
	var userTags []models.UserTag
	if err := h.db.Where("is_active = ?", true).Find(&userTags).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user tags", err)
	}

	return utils.SuccessResponse(c, "User tags retrieved successfully", userTags)
}

// UpdateUserTag 更新用户标签
func (h *UserTagSimpleHandler) UpdateUserTag(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tag ID", err)
	}

	var req struct {
		Name        string `json:"name" validate:"omitempty,max=50"`
		Description string `json:"description" validate:"omitempty,max=200"`
		Color       string `json:"color" validate:"omitempty"`
		IsActive    *bool  `json:"is_active"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	var userTag models.UserTag
	if err := h.db.First(&userTag, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User tag not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find user tag", err)
	}

	// 更新字段
	if req.Name != "" {
		userTag.Name = req.Name
	}
	if req.Description != "" {
		userTag.Description = req.Description
	}
	if req.Color != "" {
		userTag.Color = req.Color
	}
	if req.IsActive != nil {
		userTag.IsActive = *req.IsActive
	}

	userTag.UpdatedAt = time.Now()

	if err := h.db.Save(&userTag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user tag", err)
	}

	return utils.SuccessResponse(c, "User tag updated successfully", userTag)
}

// DeleteUserTag 删除用户标签
func (h *UserTagSimpleHandler) DeleteUserTag(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tag ID", err)
	}

	var userTag models.UserTag
	if err := h.db.First(&userTag, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User tag not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find user tag", err)
	}

	if err := h.db.Delete(&userTag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user tag", err)
	}

	return utils.SuccessResponse(c, "User tag deleted successfully", nil)
}
