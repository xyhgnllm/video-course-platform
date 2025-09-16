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

// CourseHandler 课程处理器
type CourseHandler struct {
	db *gorm.DB
}

// NewCourseHandler 创建课程处理器
func NewCourseHandler(db *gorm.DB) *CourseHandler {
	return &CourseHandler{db: db}
}

// CreateCourse 创建课程
func (h *CourseHandler) CreateCourse(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	// 检查权限
	if userRole != "instructor" && userRole != "admin" {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	var req struct {
		Title       string  `json:"title" validate:"required,max=200"`
		Description string  `json:"description" validate:"required"`
		Price       float64 `json:"price" validate:"min=0"`
		Category    string  `json:"category" validate:"required"`
		Level       string  `json:"level" validate:"required,oneof=beginner intermediate advanced"`
		Thumbnail   string  `json:"thumbnail" validate:"omitempty,url"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	course := &models.Course{
		Title:        req.Title,
		Description:  req.Description,
		Price:        req.Price,
		Category:     req.Category,
		Level:        req.Level,
		Thumbnail:    req.Thumbnail,
		InstructorID: userID,
		Status:       "draft",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.db.Create(course).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create course", err)
	}

	return utils.SuccessResponse(c, "Course created successfully", course)
}

// GetCourses 获取课程列表
func (h *CourseHandler) GetCourses(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var courses []models.Course
	var total int64

	query := h.db.Model(&models.Course{}).Where("status = ?", "published")

	// 分类过滤
	if category := c.QueryParam("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	// 级别过滤
	if level := c.QueryParam("level"); level != "" {
		query = query.Where("level = ?", level)
	}

	// 搜索
	if search := c.QueryParam("search"); search != "" {
		query = query.Where("title ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 获取总数
	query.Count(&total)

	// 获取课程列表
	if err := query.Preload("Instructor").Offset(offset).Limit(limit).Find(&courses).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get courses", err)
	}

	response := map[string]interface{}{
		"courses": courses,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	}

	return utils.SuccessResponse(c, "Courses retrieved successfully", response)
}

// GetCourse 获取单个课程详情
func (h *CourseHandler) GetCourse(c echo.Context) error {
	courseIDStr := c.Param("id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	var course models.Course
	if err := h.db.Preload("Instructor").Preload("Lessons").First(&course, uint(courseID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Course not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get course", err)
	}

	return utils.SuccessResponse(c, "Course retrieved successfully", course)
}

// UpdateCourse 更新课程
func (h *CourseHandler) UpdateCourse(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	courseIDStr := c.Param("id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	var course models.Course
	if err := h.db.First(&course, uint(courseID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Course not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find course", err)
	}

	// 检查权限
	if userRole != "admin" && course.InstructorID != userID {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	var req struct {
		Title       string  `json:"title" validate:"omitempty,max=200"`
		Description string  `json:"description"`
		Price       float64 `json:"price" validate:"min=0"`
		Category    string  `json:"category"`
		Level       string  `json:"level" validate:"omitempty,oneof=beginner intermediate advanced"`
		Thumbnail   string  `json:"thumbnail" validate:"omitempty,url"`
		Status      string  `json:"status" validate:"omitempty,oneof=draft published archived"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 更新字段
	if req.Title != "" {
		course.Title = req.Title
	}
	if req.Description != "" {
		course.Description = req.Description
	}
	if req.Price >= 0 {
		course.Price = req.Price
	}
	if req.Category != "" {
		course.Category = req.Category
	}
	if req.Level != "" {
		course.Level = req.Level
	}
	if req.Thumbnail != "" {
		course.Thumbnail = req.Thumbnail
	}
	if req.Status != "" {
		course.Status = req.Status
	}

	course.UpdatedAt = time.Now()

	if err := h.db.Save(&course).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update course", err)
	}

	return utils.SuccessResponse(c, "Course updated successfully", course)
}

// DeleteCourse 删除课程
func (h *CourseHandler) DeleteCourse(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	courseIDStr := c.Param("id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	var course models.Course
	if err := h.db.First(&course, uint(courseID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Course not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find course", err)
	}

	// 检查权限
	if userRole != "admin" && course.InstructorID != userID {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	if err := h.db.Delete(&course).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete course", err)
	}

	return utils.SuccessResponse(c, "Course deleted successfully", nil)
}
