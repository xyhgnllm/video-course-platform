package handler

import (
	"video-course-platform/internal/config"

	"gorm.io/gorm"
)

// Handler 主处理器结构
type Handler struct {
	DB     *gorm.DB
	Config *config.Config

	// 各个子处理器
	Auth       *AuthHandler
	User       *UserSimpleHandler
	Course     *CourseHandler
	Lesson     *LessonHandler
	Enrollment *EnrollmentHandler
	Progress   *ProgressSimpleHandler
	Review     *ReviewHandler
	Note       *NoteHandler
	Payment    *PaymentHandler
	UserTag    *UserTagSimpleHandler
	UserTagEnh *UserTagEnhancedHandler
	UserGroup  *UserGroupHandler
	AI         *AIHandler
}

// NewHandler 创建新的处理器实例
func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	return &Handler{
		DB:     db,
		Config: cfg,

		// 初始化各个子处理器
		Auth:       NewAuthHandler(db),
		User:       NewUserSimpleHandler(db),
		Course:     NewCourseHandler(db),
		Lesson:     NewLessonHandler(db),
		Enrollment: NewEnrollmentHandler(db),
		Progress:   NewProgressSimpleHandler(db),
		Review:     NewReviewHandler(db),
		Note:       NewNoteHandler(db),
		Payment:    NewPaymentHandler(db),
		UserTag:    NewUserTagSimpleHandler(db),
		UserTagEnh: NewUserTagEnhancedHandler(db),
		UserGroup:  NewUserGroupHandler(db),
		AI:         NewAIHandler(db),
	}
}
