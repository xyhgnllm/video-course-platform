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

// UserTagEnhancedHandler 增强的用户标签处理器
type UserTagEnhancedHandler struct {
	db *gorm.DB
}

// NewUserTagEnhancedHandler 创建增强的用户标签处理器
func NewUserTagEnhancedHandler(db *gorm.DB) *UserTagEnhancedHandler {
	return &UserTagEnhancedHandler{db: db}
}

// CreateUserTag 创建用户标签
func (h *UserTagEnhancedHandler) CreateUserTag(c echo.Context) error {
	var req struct {
		Name        string `json:"name" validate:"required,min=2,max=50"`
		Description string `json:"description" validate:"omitempty,max=200"`
		Color       string `json:"color" validate:"omitempty,len=7"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查标签名称是否已存在
	var existingTag models.UserTag
	if err := h.db.Where("name = ?", req.Name).First(&existingTag).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Tag name already exists", nil)
	}

	// 设置默认颜色
	if req.Color == "" {
		req.Color = "#007bff"
	}

	tag := &models.UserTag{
		Name:        req.Name,
		Description: req.Description,
		Color:       req.Color,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.db.Create(tag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create tag", err)
	}

	return utils.CreatedResponse(c, "Tag created successfully", tag)
}

// GetAllUserTags 获取所有用户标签
func (h *UserTagEnhancedHandler) GetAllUserTags(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var tags []models.UserTag
	var total int64

	query := h.db.Model(&models.UserTag{})

	// 状态过滤
	if status := c.QueryParam("status"); status != "" {
		isActive := status == "active"
		query = query.Where("is_active = ?", isActive)
	}

	// 获取总数
	query.Count(&total)

	// 获取标签列表
	if err := query.Offset(offset).Limit(limit).Find(&tags).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get tags", err)
	}

	response := map[string]interface{}{
		"tags": tags,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	}

	return utils.SuccessResponse(c, "Tags retrieved successfully", response)
}

// GetUserTags 获取用户标签列表
func (h *UserTagEnhancedHandler) GetUserTags(c echo.Context) error {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
	}

	var user models.User
	if err := h.db.Preload("Tags").First(&user, uint(userID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	return utils.SuccessResponse(c, "User tags retrieved successfully", user.Tags)
}

// AddTagToUser 为用户添加标签
func (h *UserTagEnhancedHandler) AddTagToUser(c echo.Context) error {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
	}

	var req struct {
		TagIDs []uint `json:"tag_ids" validate:"required,min=1"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查用户是否存在
	var user models.User
	if err := h.db.First(&user, uint(userID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "User not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 批量添加标签到用户
	var relations []models.UserTagRelation
	for _, tagID := range req.TagIDs {
		// 检查关联是否已存在
		var existingRelation models.UserTagRelation
		if err := h.db.Where("user_id = ? AND tag_id = ?", userID, tagID).First(&existingRelation).Error; err == gorm.ErrRecordNotFound {
			relations = append(relations, models.UserTagRelation{
				UserID:    uint(userID),
				TagID:     tagID,
				CreatedAt: time.Now(),
			})
		}
	}

	if len(relations) > 0 {
		if err := h.db.Create(&relations).Error; err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add tags to user", err)
		}
	}

	return utils.SuccessResponse(c, "Tags added to user successfully", map[string]interface{}{
		"added_count": len(relations),
	})
}

// RemoveTagFromUser 从用户移除标签
func (h *UserTagEnhancedHandler) RemoveTagFromUser(c echo.Context) error {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
	}

	tagIDStr := c.Param("tag_id")
	tagID, err := strconv.ParseUint(tagIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tag ID", err)
	}

	// 删除关联关系
	result := h.db.Where("user_id = ? AND tag_id = ?", userID, tagID).Delete(&models.UserTagRelation{})
	if result.Error != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove tag from user", result.Error)
	}

	if result.RowsAffected == 0 {
		return utils.ErrorResponse(c, http.StatusNotFound, "Tag not found for user", nil)
	}

	return utils.SuccessResponse(c, "Tag removed from user successfully", nil)
}

// UpdateUserTag 更新用户标签
func (h *UserTagEnhancedHandler) UpdateUserTag(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tag ID", err)
	}

	var req struct {
		Name        string `json:"name" validate:"omitempty,min=2,max=50"`
		Description string `json:"description" validate:"omitempty,max=200"`
		Color       string `json:"color" validate:"omitempty,len=7"`
		IsActive    *bool  `json:"is_active"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	var tag models.UserTag
	if err := h.db.First(&tag, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Tag not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 检查名称是否已被其他标签使用
	if req.Name != "" && req.Name != tag.Name {
		var existingTag models.UserTag
		if err := h.db.Where("name = ? AND id != ?", req.Name, id).First(&existingTag).Error; err == nil {
			return utils.ErrorResponse(c, http.StatusConflict, "Tag name already exists", nil)
		}
		tag.Name = req.Name
	}

	// 更新字段
	if req.Description != "" {
		tag.Description = req.Description
	}
	if req.Color != "" {
		tag.Color = req.Color
	}
	if req.IsActive != nil {
		tag.IsActive = *req.IsActive
	}

	tag.UpdatedAt = time.Now()

	if err := h.db.Save(&tag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update tag", err)
	}

	return utils.SuccessResponse(c, "Tag updated successfully", tag)
}

// DeleteUserTag 删除用户标签
func (h *UserTagEnhancedHandler) DeleteUserTag(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tag ID", err)
	}

	var tag models.UserTag
	if err := h.db.First(&tag, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Tag not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 删除标签关联关系
	if err := h.db.Where("tag_id = ?", id).Delete(&models.UserTagRelation{}).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete tag relations", err)
	}

	// 删除标签
	if err := h.db.Delete(&tag).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete tag", err)
	}

	return utils.SuccessResponse(c, "Tag deleted successfully", nil)
}
