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

// UserGroupHandler 用户分组处理器
type UserGroupHandler struct {
	db *gorm.DB
}

// NewUserGroupHandler 创建用户分组处理器
func NewUserGroupHandler(db *gorm.DB) *UserGroupHandler {
	return &UserGroupHandler{db: db}
}

// CreateUserGroup 创建用户分组
func (h *UserGroupHandler) CreateUserGroup(c echo.Context) error {
	var req struct {
		Name        string `json:"name" validate:"required,min=2,max=100"`
		Description string `json:"description" validate:"omitempty,max=500"`
		DefaultRole string `json:"default_role" validate:"omitempty,oneof=guest registered vip private_tutor instructor admin"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查分组名称是否已存在
	var existingGroup models.UserGroup
	if err := h.db.Where("name = ?", req.Name).First(&existingGroup).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Group name already exists", nil)
	}

	// 设置默认角色
	if req.DefaultRole == "" {
		req.DefaultRole = "registered"
	}

	group := &models.UserGroup{
		Name:        req.Name,
		Description: req.Description,
		DefaultRole: req.DefaultRole,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.db.Create(group).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create group", err)
	}

	return utils.CreatedResponse(c, "Group created successfully", group)
}

// GetUserGroups 获取用户分组列表
func (h *UserGroupHandler) GetUserGroups(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var groups []models.UserGroup
	var total int64

	query := h.db.Model(&models.UserGroup{})

	// 状态过滤
	if status := c.QueryParam("status"); status != "" {
		isActive := status == "active"
		query = query.Where("is_active = ?", isActive)
	}

	// 获取总数
	query.Count(&total)

	// 获取分组列表，包含用户数量
	if err := query.Preload("Users").Offset(offset).Limit(limit).Find(&groups).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get groups", err)
	}

	// 构建响应数据
	var groupList []map[string]interface{}
	for _, group := range groups {
		groupList = append(groupList, map[string]interface{}{
			"id":           group.ID,
			"name":         group.Name,
			"description":  group.Description,
			"default_role": group.DefaultRole,
			"is_active":    group.IsActive,
			"user_count":   len(group.Users),
			"created_at":   group.CreatedAt,
		})
	}

	response := map[string]interface{}{
		"groups": groupList,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	}

	return utils.SuccessResponse(c, "Groups retrieved successfully", response)
}

// GetUserGroup 获取用户分组详情
func (h *UserGroupHandler) GetUserGroup(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid group ID", err)
	}

	var group models.UserGroup
	if err := h.db.Preload("Users").First(&group, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Group not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 构建用户列表
	var users []map[string]interface{}
	for _, user := range group.Users {
		users = append(users, map[string]interface{}{
			"id":          user.ID,
			"username":    user.Username,
			"phone":       user.Phone,
			"rabbit_code": user.RabbitCode,
			"role":        user.Role,
			"status":      user.Status,
		})
	}

	response := map[string]interface{}{
		"id":           group.ID,
		"name":         group.Name,
		"description":  group.Description,
		"default_role": group.DefaultRole,
		"is_active":    group.IsActive,
		"users":        users,
		"user_count":   len(users),
		"created_at":   group.CreatedAt,
		"updated_at":   group.UpdatedAt,
	}

	return utils.SuccessResponse(c, "Group retrieved successfully", response)
}

// UpdateUserGroup 更新用户分组
func (h *UserGroupHandler) UpdateUserGroup(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid group ID", err)
	}

	var req struct {
		Name        string `json:"name" validate:"omitempty,min=2,max=100"`
		Description string `json:"description" validate:"omitempty,max=500"`
		DefaultRole string `json:"default_role" validate:"omitempty,oneof=guest registered vip private_tutor instructor admin"`
		IsActive    *bool  `json:"is_active"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	var group models.UserGroup
	if err := h.db.First(&group, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Group not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 检查名称是否已被其他分组使用
	if req.Name != "" && req.Name != group.Name {
		var existingGroup models.UserGroup
		if err := h.db.Where("name = ? AND id != ?", req.Name, id).First(&existingGroup).Error; err == nil {
			return utils.ErrorResponse(c, http.StatusConflict, "Group name already exists", nil)
		}
		group.Name = req.Name
	}

	// 更新字段
	if req.Description != "" {
		group.Description = req.Description
	}
	if req.DefaultRole != "" {
		group.DefaultRole = req.DefaultRole
	}
	if req.IsActive != nil {
		group.IsActive = *req.IsActive
	}

	group.UpdatedAt = time.Now()

	if err := h.db.Save(&group).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update group", err)
	}

	return utils.SuccessResponse(c, "Group updated successfully", group)
}

// DeleteUserGroup 删除用户分组
func (h *UserGroupHandler) DeleteUserGroup(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid group ID", err)
	}

	var group models.UserGroup
	if err := h.db.First(&group, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Group not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 删除分组关联关系
	if err := h.db.Where("group_id = ?", id).Delete(&models.UserGroupRelation{}).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete group relations", err)
	}

	// 删除分组
	if err := h.db.Delete(&group).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete group", err)
	}

	return utils.SuccessResponse(c, "Group deleted successfully", nil)
}

// AddUserToGroup 将用户添加到分组
func (h *UserGroupHandler) AddUserToGroup(c echo.Context) error {
	groupIDStr := c.Param("id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid group ID", err)
	}

	var req struct {
		UserIDs []uint `json:"user_ids" validate:"required,min=1"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查分组是否存在
	var group models.UserGroup
	if err := h.db.First(&group, uint(groupID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Group not found", nil)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Database error", err)
	}

	// 批量添加用户到分组
	var relations []models.UserGroupRelation
	for _, userID := range req.UserIDs {
		// 检查关联是否已存在
		var existingRelation models.UserGroupRelation
		if err := h.db.Where("user_id = ? AND group_id = ?", userID, groupID).First(&existingRelation).Error; err == gorm.ErrRecordNotFound {
			relations = append(relations, models.UserGroupRelation{
				UserID:    userID,
				GroupID:   uint(groupID),
				JoinedAt:  time.Now(),
				CreatedAt: time.Now(),
			})
		}
	}

	if len(relations) > 0 {
		if err := h.db.Create(&relations).Error; err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add users to group", err)
		}
	}

	return utils.SuccessResponse(c, "Users added to group successfully", map[string]interface{}{
		"added_count": len(relations),
	})
}

// RemoveUserFromGroup 从分组中移除用户
func (h *UserGroupHandler) RemoveUserFromGroup(c echo.Context) error {
	groupIDStr := c.Param("id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid group ID", err)
	}

	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
	}

	// 删除关联关系
	result := h.db.Where("user_id = ? AND group_id = ?", userID, groupID).Delete(&models.UserGroupRelation{})
	if result.Error != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove user from group", result.Error)
	}

	if result.RowsAffected == 0 {
		return utils.ErrorResponse(c, http.StatusNotFound, "User not found in group", nil)
	}

	return utils.SuccessResponse(c, "User removed from group successfully", nil)
}
