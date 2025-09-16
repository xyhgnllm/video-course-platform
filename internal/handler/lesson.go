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

// LessonHandler 课时处理器
type LessonHandler struct {
	db *gorm.DB
}

// NewLessonHandler 创建课时处理器
func NewLessonHandler(db *gorm.DB) *LessonHandler {
	return &LessonHandler{db: db}
}

// CreateLesson 创建课时
func (h *LessonHandler) CreateLesson(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	var req struct {
		CourseID    uint   `json:"course_id" validate:"required"`
		Title       string `json:"title" validate:"required,max=200"`
		Description string `json:"description"`
		VideoURL    string `json:"video_url" validate:"omitempty,url"`
		Duration    int    `json:"duration" validate:"min=0"`
		OrderIndex  int    `json:"order_index" validate:"min=0"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查课程是否存在且用户有权限
	var course models.Course
	if err := h.db.First(&course, req.CourseID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Course not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find course", err)
	}

	if userRole != "admin" && course.InstructorID != userID {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	lesson := &models.Lesson{
		CourseID:    req.CourseID,
		Title:       req.Title,
		Description: req.Description,
		VideoURL:    req.VideoURL,
		Duration:    req.Duration,
		OrderIndex:  req.OrderIndex,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.db.Create(lesson).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create lesson", err)
	}

	return utils.SuccessResponse(c, "Lesson created successfully", lesson)
}

// GetLessons 获取课程的课时列表
func (h *LessonHandler) GetLessons(c echo.Context) error {
	courseIDStr := c.Param("course_id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	var lessons []models.Lesson
	if err := h.db.Where("course_id = ?", uint(courseID)).Order("order_index ASC").Find(&lessons).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get lessons", err)
	}

	return utils.SuccessResponse(c, "Lessons retrieved successfully", lessons)
}

// GetLesson 获取单个课时详情
func (h *LessonHandler) GetLesson(c echo.Context) error {
	lessonIDStr := c.Param("id")
	lessonID, err := strconv.ParseUint(lessonIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid lesson ID", err)
	}

	var lesson models.Lesson
	if err := h.db.Preload("Course").First(&lesson, uint(lessonID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Lesson not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get lesson", err)
	}

	return utils.SuccessResponse(c, "Lesson retrieved successfully", lesson)
}

// UpdateLesson 更新课时
func (h *LessonHandler) UpdateLesson(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	lessonIDStr := c.Param("id")
	lessonID, err := strconv.ParseUint(lessonIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid lesson ID", err)
	}

	var lesson models.Lesson
	if err := h.db.Preload("Course").First(&lesson, uint(lessonID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Lesson not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find lesson", err)
	}

	// 检查权限
	if userRole != "admin" && lesson.Course.InstructorID != userID {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	var req struct {
		Title       string `json:"title" validate:"omitempty,max=200"`
		Description string `json:"description"`
		VideoURL    string `json:"video_url" validate:"omitempty,url"`
		Duration    int    `json:"duration" validate:"min=0"`
		OrderIndex  int    `json:"order_index" validate:"min=0"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 更新字段
	if req.Title != "" {
		lesson.Title = req.Title
	}
	if req.Description != "" {
		lesson.Description = req.Description
	}
	if req.VideoURL != "" {
		lesson.VideoURL = req.VideoURL
	}
	if req.Duration > 0 {
		lesson.Duration = req.Duration
	}
	if req.OrderIndex >= 0 {
		lesson.OrderIndex = req.OrderIndex
	}

	lesson.UpdatedAt = time.Now()

	if err := h.db.Save(&lesson).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update lesson", err)
	}

	return utils.SuccessResponse(c, "Lesson updated successfully", lesson)
}

// DeleteLesson 删除课时
func (h *LessonHandler) DeleteLesson(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	userRole := c.Get("user_role").(string)

	lessonIDStr := c.Param("id")
	lessonID, err := strconv.ParseUint(lessonIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid lesson ID", err)
	}

	var lesson models.Lesson
	if err := h.db.Preload("Course").First(&lesson, uint(lessonID)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Lesson not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find lesson", err)
	}

	// 检查权限
	if userRole != "admin" && lesson.Course.InstructorID != userID {
		return utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
	}

	if err := h.db.Delete(&lesson).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete lesson", err)
	}

	return utils.SuccessResponse(c, "Lesson deleted successfully", nil)
}
