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

// PaymentHandler 支付处理器
type PaymentHandler struct {
	db *gorm.DB
}

// NewPaymentHandler 创建支付处理器
func NewPaymentHandler(db *gorm.DB) *PaymentHandler {
	return &PaymentHandler{db: db}
}

// CreatePayment 创建支付记录
func (h *PaymentHandler) CreatePayment(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		CourseID      uint    `json:"course_id" validate:"required"`
		Amount        float64 `json:"amount" validate:"required,min=0"`
		PaymentMethod string  `json:"payment_method" validate:"required"`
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

	// 检查金额是否正确
	if req.Amount != course.Price {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment amount", nil)
	}

	// 检查是否已经购买
	var existingPayment models.Payment
	if err := h.db.Where("user_id = ? AND course_id = ? AND status = ?", userID, req.CourseID, "completed").First(&existingPayment).Error; err == nil {
		return utils.ErrorResponse(c, http.StatusConflict, "Course already purchased", nil)
	}

	payment := &models.Payment{
		UserID:        userID,
		CourseID:      req.CourseID,
		Amount:        req.Amount,
		PaymentMethod: req.PaymentMethod,
		Status:        "pending",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := h.db.Create(payment).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create payment", err)
	}

	// 这里应该调用实际的支付服务（如Stripe）
	// 为了演示，我们直接标记为完成
	payment.Status = "completed"
	h.db.Save(payment)

	// 创建注册记录
	enrollment := &models.Enrollment{
		UserID:     userID,
		CourseID:   req.CourseID,
		EnrolledAt: time.Now(),
		Status:     "active",
	}
	h.db.Create(enrollment)

	return utils.SuccessResponse(c, "Payment completed successfully", payment)
}

// GetPayments 获取用户支付记录
func (h *PaymentHandler) GetPayments(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var payments []models.Payment
	if err := h.db.Where("user_id = ?", userID).Preload("Course").Order("created_at DESC").Find(&payments).Error; err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get payments", err)
	}

	return utils.SuccessResponse(c, "Payments retrieved successfully", payments)
}

// GetPayment 获取单个支付记录
func (h *PaymentHandler) GetPayment(c echo.Context) error {
	userID := c.Get("user_id").(uint)
	paymentIDStr := c.Param("id")
	paymentID, err := strconv.ParseUint(paymentIDStr, 10, 32)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
	}

	var payment models.Payment
	if err := h.db.Where("id = ? AND user_id = ?", uint(paymentID), userID).Preload("Course").First(&payment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.ErrorResponse(c, http.StatusNotFound, "Payment not found", err)
		}
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get payment", err)
	}

	return utils.SuccessResponse(c, "Payment retrieved successfully", payment)
}
