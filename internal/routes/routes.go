package routes

import (
	"video-course-platform/internal/handler"
	"video-course-platform/internal/middleware"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

// SetupRoutes 设置路由
func SetupRoutes(e *echo.Echo, h *handler.Handler, db *gorm.DB) {
	// 基础中间件
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(middleware.CORS())

	// 创建权限中间件
	permMiddleware := middleware.NewPermissionMiddleware(db)

	// API路由组
	api := e.Group("/api/v1")

	// 认证路由
	auth := api.Group("/auth")
	auth.POST("/register", h.Auth.Register)
	auth.POST("/login", h.Auth.Login)
	auth.POST("/refresh", h.Auth.RefreshToken, middleware.JWTAuth())
	auth.POST("/logout", h.Auth.Logout, middleware.JWTAuth())
	auth.PUT("/change-password", h.Auth.ChangePassword, middleware.JWTAuth())

	// 用户路由
	users := api.Group("/users", middleware.JWTAuth())
	users.GET("/profile", h.Auth.GetProfile)
	users.PUT("/profile", h.Auth.UpdateProfile)
	users.GET("", h.User.GetUsers, permMiddleware.RequireAdminAccess())                    // 管理员功能
	users.PUT("/:id/status", h.User.UpdateUserStatus, permMiddleware.RequireAdminAccess()) // 管理员功能

	// 课程路由
	courses := api.Group("/courses")
	courses.GET("", h.Course.GetCourses, middleware.OptionalJWTAuth()) // 支持游客浏览
	courses.GET("/:id", h.Course.GetCourse, middleware.OptionalJWTAuth(), permMiddleware.RequireCourseAccess())

	// 需要认证的课程路由
	coursesAuth := courses.Group("", middleware.JWTAuth())
	coursesAuth.POST("", h.Course.CreateCourse, permMiddleware.RequireContentManagement())
	coursesAuth.PUT("/:id", h.Course.UpdateCourse, permMiddleware.RequireContentManagement())
	coursesAuth.DELETE("/:id", h.Course.DeleteCourse, permMiddleware.RequireContentManagement())

	// 课时路由
	lessons := api.Group("/lessons")
	lessons.GET("/course/:course_id", h.Lesson.GetLessons, middleware.OptionalJWTAuth(), permMiddleware.RequireCourseAccess())
	lessons.GET("/:id", h.Lesson.GetLesson, middleware.OptionalJWTAuth(), permMiddleware.RequireLessonAccess())

	// 需要认证的课时路由
	lessonsAuth := lessons.Group("", middleware.JWTAuth())
	lessonsAuth.POST("", h.Lesson.CreateLesson, permMiddleware.RequireContentManagement())
	lessonsAuth.PUT("/:id", h.Lesson.UpdateLesson, permMiddleware.RequireContentManagement())
	lessonsAuth.DELETE("/:id", h.Lesson.DeleteLesson, permMiddleware.RequireContentManagement())

	// 注册路由
	enrollments := api.Group("/enrollments", middleware.JWTAuth())
	enrollments.POST("", h.Enrollment.EnrollCourse)
	enrollments.GET("", h.Enrollment.GetEnrollments)
	enrollments.GET("/:id", h.Enrollment.GetEnrollment)

	// 进度路由
	progress := api.Group("/progress", middleware.JWTAuth())
	progress.PUT("", h.Progress.UpdateProgress)
	progress.GET("/course/:course_id", h.Progress.GetProgress)

	// 评价路由
	reviews := api.Group("/reviews")
	reviews.GET("/course/:course_id", h.Review.GetReviews)

	reviewsAuth := reviews.Group("", middleware.JWTAuth())
	reviewsAuth.POST("", h.Review.CreateReview)

	// 笔记路由
	notes := api.Group("/notes", middleware.JWTAuth())
	notes.POST("", h.Note.CreateNote)
	notes.GET("/lesson/:lesson_id", h.Note.GetNotes)
	notes.PUT("/:id", h.Note.UpdateNote)
	notes.DELETE("/:id", h.Note.DeleteNote)

	// 支付路由
	payments := api.Group("/payments", middleware.JWTAuth())
	payments.POST("", h.Payment.CreatePayment)
	payments.GET("", h.Payment.GetPayments)
	payments.GET("/:id", h.Payment.GetPayment)

	// 用户标签路由
	userTags := api.Group("/user-tags", middleware.JWTAuth())
	userTags.POST("", h.UserTagEnh.CreateUserTag, permMiddleware.RequireAdminAccess())
	userTags.GET("", h.UserTagEnh.GetAllUserTags, permMiddleware.RequireAdminAccess())
	userTags.GET("/user/:user_id", h.UserTagEnh.GetUserTags, permMiddleware.RequireAdminAccess())
	userTags.POST("/user/:user_id", h.UserTagEnh.AddTagToUser, permMiddleware.RequireAdminAccess())
	userTags.DELETE("/user/:user_id/tag/:tag_id", h.UserTagEnh.RemoveTagFromUser, permMiddleware.RequireAdminAccess())
	userTags.PUT("/:id", h.UserTagEnh.UpdateUserTag, permMiddleware.RequireAdminAccess())
	userTags.DELETE("/:id", h.UserTagEnh.DeleteUserTag, permMiddleware.RequireAdminAccess())

	// 用户分组路由
	userGroups := api.Group("/user-groups", middleware.JWTAuth())
	userGroups.POST("", h.UserGroup.CreateUserGroup, permMiddleware.RequireAdminAccess())
	userGroups.GET("", h.UserGroup.GetUserGroups, permMiddleware.RequireAdminAccess())
	userGroups.GET("/:id", h.UserGroup.GetUserGroup, permMiddleware.RequireAdminAccess())
	userGroups.PUT("/:id", h.UserGroup.UpdateUserGroup, permMiddleware.RequireAdminAccess())
	userGroups.DELETE("/:id", h.UserGroup.DeleteUserGroup, permMiddleware.RequireAdminAccess())
	userGroups.POST("/:id/users", h.UserGroup.AddUserToGroup, permMiddleware.RequireAdminAccess())
	userGroups.DELETE("/:id/users/:user_id", h.UserGroup.RemoveUserFromGroup, permMiddleware.RequireAdminAccess())

	// AI功能路由
	ai := api.Group("/ai", middleware.JWTAuth())
	ai.POST("/quiz", h.AI.GenerateQuiz, permMiddleware.RequireAIAccess())
	ai.POST("/summary", h.AI.GenerateSummary, permMiddleware.RequireAIAccess())
	ai.POST("/question", h.AI.AnswerQuestion, permMiddleware.RequireAIAccess())
}
