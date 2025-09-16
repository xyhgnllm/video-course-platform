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

// ReviewHandler 评价处理器
type ReviewHandler struct {
	db *gorm.DB
}

// NewReviewHandler 创建评价处理器
func NewReviewHandler(db *gorm.DB) *ReviewHandler {
	return &ReviewHandler{db: db}
}

// CreateReview 创建评价
func (h *ReviewHandler) CreateReview(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		CourseID uint   `json:"course_id" validate:"required"`
		Rating   int    `json:"rating" validate:"required,min=1,max=5"`
		Comment  string `json:"comment" validate:"max=1000"`
	}

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
	}

	if err := utils.ValidateStruct(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// 检查用户是否注册了该课程
	var enrollment models.Enrollment
	if err := h.db.Where("user_id = ? AND course_id = ?", userID, req.CourseID).First(&enrollment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusForbidden, "Must be enrolled to review", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to check enrollment", err)
	}

	// 检查是否已经评价过
	var existingReview models.Review
	if err := h.db.Where("user_id = ? AND course_id = ?", userID, req.CourseID).First(&existingReview).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Already reviewed this course", nil)
	}

	review := &models.Review{
		UserID:    userID,
		CourseID:  req.CourseID,
		Rating:    req.Rating,
		Comment:   req.Comment,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.db.Create(review).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create review", err)
	}

	return utils.SuccessResponse(c, "Review created successfully", review)
}

// GetReviews 获取课程评价列表
func (h *ReviewHandler) GetReviews(c echo.Context) error {
	courseIDStr := c.Param("course_id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid course ID", err)
	}

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 50 {
		limit = 10
	}
	offset := (page - 1) * limit

	var reviews []models.Review
	var total int64

	query := h.db.Model(&models.Review{}).Where("course_id = ?", uint(courseID))

	// 获取总数
	query.Count(&total)

	// 获取评价列表
	if err := query.Preload("User").Offset(offset).Limit(limit).Order("created_at DESC").Find(&reviews).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get reviews", err)
	}

	response := map[string]interface{}{
		"reviews": reviews,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	}

	return utils.SuccessResponse(c, "Reviews retrieved successfully", response)
}
