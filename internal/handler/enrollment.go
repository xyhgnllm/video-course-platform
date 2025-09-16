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

// EnrollmentHandler 注册处理器
type EnrollmentHandler struct {
	db *gorm.DB
}

// NewEnrollmentHandler 创建注册处理器
func NewEnrollmentHandler(db *gorm.DB) *EnrollmentHandler {
	return &EnrollmentHandler{db: db}
}

// EnrollCourse 注册课程
func (h *EnrollmentHandler) EnrollCourse(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		CourseID uint `json:"course_id" validate:"required"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查课程是否存在
	var course models.Course
	if err := h.db.First(&course, req.CourseID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Course not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to find course", err)
	}

	// 检查是否已经注册
	var existingEnrollment models.Enrollment
	if err := h.db.Where("user_id = ? AND course_id = ?", userID, req.CourseID).First(&existingEnrollment).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Already enrolled in this course", nil)
	}

	enrollment := &models.Enrollment{
		UserID:     userID,
		CourseID:   req.CourseID,
		EnrolledAt: time.Now(),
		Status:     "active",
	}

	if err := h.db.Create(enrollment).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to enroll in course", err)
	}

	return utils.SuccessResponse(c, "Successfully enrolled in course", enrollment)
}

// GetEnrollments 获取用户的注册列表
func (h *EnrollmentHandler) GetEnrollments(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var enrollments []models.Enrollment
	if err := h.db.Where("user_id = ?", userID).Preload("Course").Find(&enrollments).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get enrollments", err)
	}

	return utils.SuccessResponse(c, "Enrollments retrieved successfully", enrollments)
}

// GetEnrollment 获取单个注册详情
func (h *EnrollmentHandler) GetEnrollment(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	enrollmentIDStr := c.Param("id")
	enrollmentID, err := strconv.ParseUint(enrollmentIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid enrollment ID", err)
	}

	var enrollment models.Enrollment
	if err := h.db.Where("id = ? AND user_id = ?", uint(enrollmentID), userID).Preload("Course").First(&enrollment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Enrollment not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get enrollment", err)
	}

	return utils.SuccessResponse(c, "Enrollment retrieved successfully", enrollment)
}
