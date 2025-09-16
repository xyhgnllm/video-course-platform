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

// NoteHandler 笔记处理器
type NoteHandler struct {
	db *gorm.DB
}

// NewNoteHandler 创建笔记处理器
func NewNoteHandler(db *gorm.DB) *NoteHandler {
	return &NoteHandler{db: db}
}

// CreateNote 创建笔记
func (h *NoteHandler) CreateNote(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		LessonID  uint   `json:"lesson_id" validate:"required"`
		Content   string `json:"content" validate:"required,max=5000"`
		Timestamp int    `json:"timestamp" validate:"min=0"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查课时是否存在
	var lesson models.Lesson
	if err := h.db.First(&lesson, req.LessonID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Lesson not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find lesson", err)
	}

	// 检查用户是否注册了该课程
	var enrollment models.Enrollment
	if err := h.db.Where("user_id = ? AND course_id = ?", userID, lesson.CourseID).First(&enrollment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusForbidden, "Not enrolled in this course", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to check enrollment", err)
	}

	note := &models.Note{
		UserID:    userID,
		LessonID:  req.LessonID,
		Content:   req.Content,
		Timestamp: req.Timestamp,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.db.Create(note).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create note", err)
	}

	return utils.SuccessResponse(c, "Note created successfully", note)
}

// GetNotes 获取课时笔记列表
func (h *NoteHandler) GetNotes(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	lessonIDStr := c.Param("lesson_id")
	lessonID, err := strconv.ParseUint(lessonIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid lesson ID", err)
	}

	var notes []models.Note
	if err := h.db.Where("user_id = ? AND lesson_id = ?", userID, uint(lessonID)).Order("timestamp ASC").Find(&notes).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get notes", err)
	}

	return utils.SuccessResponse(c, "Notes retrieved successfully", notes)
}

// UpdateNote 更新笔记
func (h *NoteHandler) UpdateNote(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	noteIDStr := c.Param("id")
	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid note ID", err)
	}

	var note models.Note
	if err := h.db.Where("id = ? AND user_id = ?", uint(noteID), userID).First(&note).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Note not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find note", err)
	}

	var req struct {
		Content   string `json:"content" validate:"required,max=5000"`
		Timestamp int    `json:"timestamp" validate:"min=0"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	note.Content = req.Content
	note.Timestamp = req.Timestamp
	note.UpdatedAt = time.Now()

	if err := h.db.Save(&note).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update note", err)
	}

	return utils.SuccessResponse(c, "Note updated successfully", note)
}

// DeleteNote 删除笔记
func (h *NoteHandler) DeleteNote(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	noteIDStr := c.Param("id")
	noteID, err := strconv.ParseUint(noteIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid note ID", err)
	}

	var note models.Note
	if err := h.db.Where("id = ? AND user_id = ?", uint(noteID), userID).First(&note).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Note not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find note", err)
	}

	if err := h.db.Delete(&note).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete note", err)
	}

	return utils.SuccessResponse(c, "Note deleted successfully", nil)
}
