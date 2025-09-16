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

// ProgressSimpleHandler 简化的进度处理器
type ProgressSimpleHandler struct {
	db *gorm.DB
}

// NewProgressSimpleHandler 创建简化的进度处理器
func NewProgressSimpleHandler(db *gorm.DB) *ProgressSimpleHandler {
	return &ProgressSimpleHandler{db: db}
}

// UpdateProgress 更新学习进度
func (h *ProgressSimpleHandler) UpdateProgress(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		LessonID       uint `json:"lesson_id" validate:"required"`
		WatchedSeconds int  `json:"watched_seconds" validate:"min=0"`
		Completed      bool `json:"completed"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 查找或创建进度记录
	var progress models.Progress
	err := h.db.Where("user_id = ? AND lesson_id = ?", userID, req.LessonID).First(&progress).Error
	if err == gorm.ErrRecordNotFound {
		// 创建新的进度记录
		progress = models.Progress{
			UserID:         userID,
			LessonID:       req.LessonID,
			WatchedSeconds: req.WatchedSeconds,
			Completed:      req.Completed,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		if err := h.db.Create(&progress).Error; err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create progress", err)
		}
	} else if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find progress", err)
	} else {
		// 更新现有进度记录
		progress.WatchedSeconds = req.WatchedSeconds
		progress.Completed = req.Completed
		progress.UpdatedAt = time.Now()
		if err := h.db.Save(&progress).Error; err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update progress", err)
		}
	}

	return utils.SuccessResponse(c, "Progress updated successfully", progress)
}

// GetProgress 获取课程进度
func (h *ProgressSimpleHandler) GetProgress(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	courseIDStr := c.Param("course_id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	var progresses []models.Progress
	if err := h.db.Joins("JOIN lessons ON progresses.lesson_id = lessons.id").Where("progresses.user_id = ? AND lessons.course_id = ?", userID, uint(courseID)).Preload("Lesson").Find(&progresses).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get progress", err)
	}

	return utils.SuccessResponse(c, "Progress retrieved successfully", progresses)
}
